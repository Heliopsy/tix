# Scripting

tix is meant to be driven from a shell. Every command has a machine-readable form, a documented exit code, and no
interactive prompt.

## Output formats

`-o` selects the renderer, and `TIX_OUTPUT_FORMAT` or `output.format` sets the default.

| Format | Shape | Use |
| --- | --- | --- |
| `table` | aligned columns with a box border (default) | reading |
| `json` | one pretty-printed document | `jq`, a single record, a small list |
| `ndjson` | one compact object per line | streaming, large lists, `while read` |
| `yaml` | a YAML document | editing by hand, diffing |

```console
$ tix task ls -o ndjson
{"id":"01M30...","ref":"default-1","title":"seed","status":"todo","priority":3, ...}
{"id":"01M30...","ref":"default-2","title":"acme work","status":"todo","priority":3, ...}
```

An unsupported format is rejected before anything is opened, with exit 2.

A table, an event line and an error message are for a terminal, and the text in them was written by other
people. A control character in that text is shown as an escape, such as `\x1b`, and a newline as a space, so
a task title cannot move your cursor, retitle your window or start a row of its own. The terminal interface,
local, remote or over SSH, draws the same escapes and keeps newlines in comments and descriptions. The other
formats carry the text exactly as it is stored.

## Colour

`json`, `yaml` and `ndjson` never carry colour. Whatever the colour mode, a machine-readable format is written
without a single escape code, so a parser never has to strip one:

```console
$ tix project ls --color -o json | grep -c $'\e['
0
```

Only `table` is coloured, and only when standard output is a terminal. A pipe, a redirect to a file or a
subshell capture is detected and drops the colour, which is why `out=$(tix task ls)` holds plain text with no
flag needed. `--no-color` or `TIX_OUTPUT_COLOR=never` turns it off everywhere; `--color` or
`TIX_OUTPUT_COLOR=always` keeps it on through a pipe, for feeding a pager. `NO_COLOR` and `TIX_NO_COLOR` are
honoured while the mode is `auto`. See [configuration.md](configuration.md).

## Watching the event stream

`tix watch` follows domain events as they are committed, until it is interrupted. Once the stream is up it prints a
one-line banner naming what it is connected to, any active filter, and how to stop:

```console
$ tix watch
watching local /tmp/scratch/tix.db (from --db); ctrl-c to stop
000043  10:15:03  alice  created         HOMELAB-9   Move backups off the old NAS
000044  10:15:12  alice  claimed         HOMELAB-9   lease 30m
000045  10:15:40  alice  transitioned    HOMELAB-9   todo → doing
000046  10:16:02  bob    claimed         HOMELAB-4   for agent-pax, lease 1h
000047  10:16:20  alice  updated         HOMELAB-9   the title and priority
000048  10:46:02  bob    lease expired   HOMELAB-4   held by agent-pax, reverted to todo
000049  10:47:11  alice  released        HOMELAB-9   → done
```

Each line leads with the event's sequence number, and that number is the resume cursor: whatever handled line
`000047` can pass `--since 47` after a restart and pick up from there. The rest of the line says what
changed: a transition names both states, an edit names the attributes it
touched, a claim names the lease length and, when the lease was taken on somebody else's behalf, its holder,
and a lease expiry names the holder it was taken from and the state the task fell back to.

The banner always goes to standard error, never standard output, and `--quiet` suppresses it the same way it
suppresses every other diagnostic. A working stream, a hung one, a wrong filter and a failed connection no
longer all look like the same silence, and stdout stays exactly as parseable as before.

The `updated` line's detail is only ever as specific as the event's own payload: a restore, a lease renewal, a
tag or dependency removal and a comment deletion each say what happened, because their payload carries a flag
for it, and a plain field edit now does too: the `task.updated` payload carries a `fields` array naming every
attribute the edit touched, so the line reads `updated  homelab-9  the title, priority and due date` for a
multi-field `task edit`.

That default line-per-event format is what `table` renders for this command: a table cannot size its columns
until the stream ends, which a live tail never does, so `watch` draws one readable line per event instead. Pass
`-o ndjson` for a machine to parse, matching every other listing; the startup banner still lands on standard
error only, so a pipeline never sees it:

```console
$ tix watch -o ndjson --since 42 | jq .
{"seq":43,"type":"task.claimed","project_id":"...","subject_type":"task","subject_id":"...","actor_id":"...",
 "payload":{"ref":"homelab-9","actor_handle":"alice","claimed_by":"...","lease_expires_at":"..."},
 "occurred_at":"..."}
```

The structured formats carry the whole event (sequence number, identifier, tenant, type, actor, subject type
and identifier, timestamp and the full payload), so a watching process never has to go back and query for
what the event already knows. The human line is the summary; `ndjson` is the record.

`--project`, `--type` and `--actor` narrow the stream, each repeatable; `--type` takes a trailing `*` for a
prefix match such as `task.*`. `--limit` stops after a fixed number of events instead of running until
interrupted.

```sh
tix watch --actor agent-pax --type task.*
```

### The delivery guarantee

Delivery is at-least-once with a cursor, not exactly-once:

- Every event is a durable row with a sequence number that is monotonic within a tenant. That number is the
  only thing a consumer has to remember.
- With no `--since`, the stream starts at the *next* event. Anything committed before the command started is
  skipped, deliberately: a tail is a tail.
- With `--since N`, the durable log is replayed from just after `N` before live delivery begins. Every event
  committed while nothing was watching arrives, in order. That is the gap-free property, and it holds whether
  `tix watch` is talking to a database file directly or to a server over the WebSocket. Both paths were tested
  against the same property; a divergence between them would be a bug, not a documented difference.
- Resuming from a cursor at or before an event you already handled delivers that event **again**. Handling has
  to be idempotent. There is no acknowledgement protocol and no exactly-once mode.
- A cursor the retention sweep has already passed is **refused** with an error naming the oldest retained
  sequence, rather than silently handing back the oldest survivor as though nothing were missing. Both paths
  refuse it.
- Against a server, a consumer too slow to keep up is disconnected with `slow consumer: ... resume from your
  last seq` rather than being quietly starved. Record the cursor, reconnect, resume.

A minimal resumable loop:

```sh
cursor=$(cat .tix-cursor 2>/dev/null || echo 0)
while :; do
  tix watch --since "$cursor" -o ndjson \
    | while IFS= read -r line; do
        handle "$line"                                   # must be idempotent
        printf '%s' "$(jq -r .seq <<<"$line")" > .tix-cursor
      done
  cursor=$(cat .tix-cursor)
done
```

### Polling instead of streaming

Where a WebSocket will not stay up, `tix events` asks once over a plain request, with the same filters, the
same cursor and the same refusals. `-o json` prints the events and `next_seq`, the cursor for the next call;
`--wait 25s` holds the request until something commits:

```sh
cursor=$(cat .tix-cursor 2>/dev/null || echo 0)
while :; do
  page=$(tix events --since "$cursor" --wait 25s -o json)
  jq -c '.events[]' <<<"$page" | while IFS= read -r line; do handle "$line"; done
  cursor=$(jq -r .next_seq <<<"$page")
  printf '%s' "$cursor" > .tix-cursor
done
```

Resume from `next_seq`, not from the last `seq` you handled: it moves past events your filter left out, so
the next call does not read them again. Either cursor is safe to hand to `tix watch --since`.
[api.md](api.md#following-events-over-http) has the route.

## NDJSON everywhere

The same line-per-record shape shows up in four places, and they compose:

```sh
tix task ls -o ndjson                       # listings
tix export > snapshot.ndjson                # tenant snapshots
tix bundle export > kit.bundle              # workflows, fields, tags, project templates
curl -H 'Accept: application/x-ndjson' ...  # HTTP listings
```

Snapshots and bundles are written as the data is walked, so a dump of any size streams in constant memory and
pipes straight into its counterpart:

```sh
tix export | tix import --mode merge
tix bundle export | tix bundle import --on-collision rename
```

## Piping

```sh
# Close every task that mentions a term
tix task ls -o ndjson --query "flaky" \
  | jq -r .ref \
  | xargs -r -n1 -I{} tix task mv {} done --comment "superseded"

# Count open tasks per project
tix task ls --all -o ndjson -s todo | jq -r .project_id | sort | uniq -c

# What has run out of time, oldest deadline first
tix task ls --all -o ndjson --overdue --sort due_at | jq -r '[.ref, .due_at, .title] | @tsv'

# Retag everything a filter selects in one request; each task still gets its own audit entry
tix task ls --all -o ndjson --filter 'tag:old' | jq -r .ref | tix task bulk tag-add - --tag archive

# A spreadsheet of the open work, formula-looking cells prefixed with '
tix task ls --all -o csv -s todo > todo.csv

# Feed a body in from another process
git log -1 --format=%B | tix comment add infra-42 -
```

`--all` follows cursors until every page is read. Without it, a listing returns one page of `cli.page_size`
rows, 25 by default.

`--body -` and a bare `-` where a body is expected read standard input, which is what makes `tix comment add`
and `tix task add --body -` composable with anything that writes to a pipe.

## Exit codes

| Exit | Meaning |
| --- | --- |
| 0 | success |
| 1 | error |
| 2 | usage, invalid input, dependency cycle |
| 3 | not found, empty queue, a filter term naming nothing |
| 4 | conflict, held lease, version clash |
| 5 | permission denied |
| 6 | precondition failed, illegal transition, claiming a snoozed task |
| 7 | a system tix imports from could not be read |

`tix template save` and `tix template edit` exit 4 when another template already holds the name in any case,
and `tix template use` exits 2 when a tenant-wide template names no project in a tenant with several.
`tix tui` additionally uses 130 for an interrupt, and `tix claim exec` passes the child's exit status through.
See [agents.md](agents.md).

```sh
if ! claim=$(tix claim next -o json -q); then
  case $? in
    3) exit 0 ;;                       # nothing to do
    *) echo "claim failed" >&2; exit 1 ;;
  esac
fi
```

That reading of 3 holds for a claim with no filter. Once a filter is passed, 3 also covers a term naming
something this tenant does not have, which is `not_found` on stderr rather than `no_task_available`, and which
retrying will not fix. Read the code when the command carries `-p`, `-s` or an actor term. See
[filtering.md](filtering.md#a-term-that-names-nothing).

`tix calendar` uses the same codes: 3 when you have no feed to show, rotate, filter or revoke, 4 when
`create` finds one already live, 2 when the filter does not parse or the caller holds no membership in the
tenant, and 3 when the filter names a project or status that does not exist. `create` and `rotate` print the
feed address on standard output exactly once; the note that it is shown once goes to standard error, so
`tix calendar create -o json | jq -r .url` captures just the address. See [calendar.md](calendar.md).

`tix inbox read ID` and `tix inbox unread ID` exit 3 for an identifier that is not one of your own items,
whoever's it is, and `tix inbox prefs --mute` exits 2 for a kind other than `mention`, `assigned`, `status`
or `comment`. `tix inbox channel add` exits 4 for a name you already use and 6 past the most channels one
person may keep, and `tix inbox channel test` exits 6 for a channel turned off. `tix inbox count -o json`
prints `{"unread": N}`, which is the cheap question for a prompt or a status bar.

Diagnostics go to standard error, data to standard output, always. That is why `tix export > file` and
`tix bundle export | tix bundle import` cannot be polluted by a progress line.

A listing that fails writes no document at all. It used to close the stream on the way out, so a failed
`tix task ls -o json` put `[]` on standard output beside its error on standard error, and a pipeline reading
only stdout, which is the usual shape of one, read a valid empty array and concluded there were no tasks. A
listing that fails before it writes leaves stdout empty; one that fails part way through cannot unsend what it
already wrote, so a bracketed document is left unterminated on purpose and a consumer parsing it gets a syntax
error rather than a short listing it would believe. NDJSON and YAML are record-oriented and have no terminator
to withhold: every line already written is true on its own, and the exit status carries the rest.

## Dry runs

Most mutations take `--dry-run` and report a plan instead of writing:

```console
$ tix task rm default-1 --cascade --dry-run -o json
[
  {
    "action": "task.delete",
    "target": "default-1",
    "status": "planned",
    "detail": {"cascade": true, "hard": false},
    "dry_run": true
  }
]
```

`tix bundle import --preview` is the equivalent for bundles, and `tix sync run --dry-run` reports every creation,
update and skip with the reason for each skip.

## Batch commands and partial failure

`tix task mv`, `tix task rm` and `tix task restore` take several references. They report per reference:

```console
$ tix task rm default-1 -o json
[{"ref":"default-1","status":"failed","code":"precondition_failed",
  "error":"task \"default-1\" has 1 subtask(s); delete them first, or delete it together with its subtasks (cascade)"}]
```

The process exit code reflects the failure, and the per-record `status` and `code` say which reference failed and
why. Check both: a non-zero exit does not mean nothing happened.

`tix project rm KEY` refuses with exit 6 while the project holds tasks, unless `--move-tasks-to OTHER` moves
them (renumbered there, status mapped onto its workflow) or `--delete-tasks` deletes them permanently with it.
`--dry-run` prints the count and the status mapping without writing, one `from -> to` row per status in a table
and a `statuses` array with `"dry_run": true` in JSON. With `--delete-tasks` the JSON counts what goes:
`"deleted"` after the real run, and `"would_delete"` on a dry run, where `"deleted"` stays 0.

`tix claim task REF` exits 6 on a snoozed task, naming the wake time; `tix task snooze REF UNTIL` exits 2 for a
time it cannot read or one that has passed. A snoozed task is left out of `tix task ls` until it wakes;
`--snoozed` lists only snoozed tasks and `--include-snoozed` lists them beside the rest.

`--cascade` on `tix task rm` also deletes the task's subtasks. `--hard` deletes permanently instead of soft
deleting, and so does every delete on a tenant whose trash is off ([tenancy.md](tenancy.md#the-trash)); a
soft delete is reversible with `tix task restore` and visible with `tix task ls --trashed` (only the
deleted ones) or `--include-deleted` (alongside the rest). `tix task trash -o json` says which applies.

`tix task purge` deletes tasks that are already in the trash for good, each with its trashed subtasks, and
reports per reference like `tix task rm`. A live task is refused with exit 6 (`"reason": "not_trashed"`
over the API): delete it first. With the trash off it is refused with exit 6 too, so what the trash held
stays until it is back on.

## Asking what is running

`tix status -o json` is the machine-readable answer to "what does this installation hold, and how many
servers are up". Its shape is a contract:

```console
$ tix status -o json
{
  "installation": {
    "version": "0.9.0",
    "schema_version": 9,
    "store": "postgres://tix@db.example.com/tix",
    "engine": "postgres",
    "observed_at": "2026-09-28T10:00:00Z"
  },
  "servers": [
    {
      "id": "01M34EAF2S6B0AGD9JRW3C2A4N",
      "address": "10.0.0.4:8080",
      "version": "0.9.0",
      "surfaces": ["api", "ws", "web", "ssh"],
      "started_at": "2026-09-22T08:00:00Z",
      "last_seen_at": "2026-09-28T09:59:57Z",
      "heartbeat_interval": "30s",
      "uptime": "6d1h59m57s",
      "attached": true,
      "connections": 14
    }
  ],
  "work": {
    "tenants": 1, "projects": 12, "tasks": 8412, "claimed": 6,
    "leases_expired_unswept": 2, "webhooks_pending": 0, "webhooks_failed": 1
  }
}
```

Four things about that document are worth relying on:

- **Use `attached` instead of computing it.** It is the reader's own judgement about whether the
  server is still heartbeating, so you do not have to know the threshold or re-derive it. `last_seen_at` and
  `heartbeat_interval` are there if you want a finer one. The threshold is three of that interval, the
  cadence this particular server beats at and not a product-wide constant. Two consumers deriving
  `attached` differently is how two dashboards come to disagree about how many servers are up.
- **`connections` is absent, never zero, when it is unknown.** A connection lives in one process's memory,
  so only the server holding it can count it. A count appears against the server that produced the report
  and against no other; reading against a database directly, no server carries one. A zero would be a claim
  about somebody else's sockets.
- **`servers` is `[]`, never `null`.** Iterate it without checking.
- **`work` is your tenant**, except `tenants`, which is the number of tenants you could already list.
  `numbering_behind`, present only when it is not empty, lists each project whose task number counter reads
  below the highest number its tasks hold, with `project`, `counter` and `highest`. `tix doctor` warns about
  the same projects.

The exit code is zero whenever the report was produced. A server that stopped heartbeating is information,
not a failure: use `tix doctor` when you want a check that fails.

```sh
# how many servers are up
tix status -o json | jq '[.servers[] | select(.attached)] | length'

# name the ones that stopped answering
tix status -o json | jq -r '.servers[] | select(.attached | not) | "\(.id) \(.address) last seen \(.last_seen_at)"'
```

## Optimistic locking

`tix task edit --version N` refuses the edit with exit 4 if the task has changed since version N was read. Read
the version from the task's `version` field. Without `--version`, last write wins.

`tix task check REF N` and `tix task uncheck REF N` tick and clear checklist item N of a description and
take the same `--version`: a stale one is exit 4, and an item number the description does not have is exit
2 with the total in the message. Ticking a ticked item succeeds and writes nothing, so a retry is safe.

```sh
v=$(tix task show infra-8 -o json | jq .version)
tix task check infra-8 2 --version "$v" -q
tix task ls --filter 'checklist:open' -o json | jq -r '.[] | "\(.ref) \(.checklist.done)/\(.checklist.total)"'
```

## Quiet and verbose

`-q` suppresses diagnostics on standard error while leaving the data alone. `-v` prints how the target was
resolved:

```console
$ tix task ls -v
target: local /home/you/.local/share/tix/tix.db (from config)
```

## Talking to a server instead of a database

Every command works against either:

```sh
tix task ls --db sqlite://./tasks.db
tix task ls --server https://tix.example.com --token "$TIX_TOKEN"
```

The same service code runs in both cases, so behaviour including conflict reporting is identical. Name the
target once with a context instead of repeating flags. See [configuration.md](configuration.md).

## Shell completion

`tix completion bash|zsh|fish` generates a script offering dynamic completion of task references, project keys,
tags and statuses. See [shell-completion.md](shell-completion.md).
