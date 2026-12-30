# Agents

How an autonomous worker uses tix. Everything here is reachable from a shell, so it works the same from a Python
agent, a shell script, a CI job or a language model with a `bash` tool.

## Check where you are writing

Before an agent does anything, it confirms that tix points where the person expects:

```sh
tix whoami
```

`target  server https://...` with a `token   yes, from ...` line is a server. `target  local database PATH`
means the tasks stay on this machine. If the person expected a server, stop and set one up with the URL and an
API token from the server (its `/connect` page prints the exact line):

```sh
tix ctx add work --server https://tix.example.com --token "$TOKEN" --use
tix whoami
```

The token in the context is used by every command; exporting `TIX_TOKEN` is not needed. With nothing
configured at all, a command run by an agent fails with exit `6` instead of creating a local database, and the
message names both commands above and `tix init`. While the default local database is in use, every command
prints `using local database PATH` on standard error, `-q` included.

## The shape of a worker

```sh
#!/bin/sh
set -eu

claim=$(tix claim next -p infra --start -o json -q) || exit 0   # exit 3: empty queue, or a filter naming nothing
ref=$(printf '%s' "$claim" | jq -r .task.ref)
token=$(printf '%s' "$claim" | jq -r .lease_token)

# ... do the work, renewing on a ticker ...
tix claim renew "$ref" --token "$token" --ttl 15m -q

tix claim release "$ref" --token "$token" --status done --result exit_code=0 --comment "built and pushed"
```

Three things make this safe: the claim is atomic, the lease expires on its own, and every write after the claim
requires the token the claim minted.

`--start` moves the task to its first in-progress state (`doing` on the default workflow) in the claim's own
transaction, so the loop is a claim, the work and a release. Finishing with `tix task mv "$ref" done
--lease-token "$token"` instead of the release works too: a move into a terminal state under your own token
releases the lease in the same write.

## Claiming

`tix claim next` selects and claims one task in a single compare-and-swap. Two workers racing for the same queue
each get a different task, with no lock, no coordinator and no server process.

| Flag | Effect |
| --- | --- |
| `-p, --project` | restrict to project keys |
| `-s, --status` | restrict to statuses |
| `-l, --tag` | restrict to tags |
| `--ttl` | how long the lease holds; falls back to the task's lease, the project's, an authored workflow's `default_lease`, the tenant's, the deployment's, then 30m (see [How long a lease lasts](#how-long-a-lease-lasts)) |
| `--actor` | claim on behalf of another actor |
| `--start` | also move the task to the first in-progress state its workflow allows from where it is |
| `--start-status` | the state `--start` moves the task to; implies `--start` |

Claim eligibility covers every task that is not blocked by an unfinished dependency, not held by a live lease,
not snoozed, and not already in a terminal state (`done`, `cancelled`). A queue whose tasks are all terminal
reports the same empty-queue result as a queue with nothing in it: exit 3, `no_task_available`. A worker that
should only pick up work in a specific non-terminal status still should say so, e.g. `tix claim next -s todo`,
since a task sitting in `blocked` is non-terminal and would otherwise be handed out.

A queue filter that names nothing is a different answer from an empty queue, and the codes say which is which.
`-p` naming no project, and `-s` naming a status no workflow of this tenant defines, both fail with exit 3 and
`not_found` before the queue is looked at. The status check matters most: the same code path used to report a
typo as `no_task_available`, and a worker told to read that as "nothing to do right now" would idle for ever on a
misspelling. Both are checked without regard to case, so `-p INFRA -s TODO` claims what `-p infra -s todo`
claims. A tag is deliberately not checked, for the reason [filtering.md](filtering.md#a-term-that-names-nothing)
gives: a tag exists by being applied, so an unused tag and an unknown one are the same state.

`tix claim task REF` claims one named task instead of taking the next. It fails with exit 4 when the task is
already held.

### Claiming and starting in one call

`--start` on `claim next` and `claim task`, and `start` / `start_status` on `POST /api/v1/claims/next` and
`POST /api/v1/tasks/REF/claim` (so the MCP claim tools too), move the task in the same transaction as the claim.
The state is `--start-status` when given, else the first state in the workflow's order whose category is in
progress and which has an edge from where the task is. A task already there, or already in progress when no
state is named, stays put. The audit trail holds the claim and then an ordinary transition, and the claim's
JSON carries `started_from` with the status the task left.

If the move is refused, nothing is claimed: a state the workflow lacks is exit 2 and lists its states, a state
with no edge from here is exit 6. A worker is never left holding a task in a state it did not ask for.

It is opt-in, and deliberately not the default. The worker shape this page used to show, and plenty of scripts
written from it, claim and then run `tix task mv REF doing` themselves; a claim that had already moved the task
would turn that second call into a refused `doing` to `doing` move. A tenant or workflow setting was considered
and left out, because a claim whose behaviour depends on a setting the worker cannot see is the same surprise
in another place.

A snoozed task is not work anybody should start. `claim next` skips it until its wake time passes, and
`tix claim task REF` refuses it with exit 6 (`precondition`) and the wake time in `details.snoozed_until`.
`tix task unsnooze REF` is how a person hands it out early. Snoozing a task somebody already holds leaves the
lease alone: the holder can still finish or release it.

## The JSON an agent sees

`tix claim next -o json` prints exactly this:

```json
{
  "task": {
    "id": "01M30B3Y1TVT299QJPV8W8MM4X",
    "tenant_id": "01M30B3Y1QN9WXZH9YK9VJYMFM",
    "project_id": "01M30B3Y1RBSS6JAHPY850QMB6",
    "seq": 1,
    "ref": "default-1",
    "title": "migrate the database",
    "status": "todo",
    "priority": 3,
    "creator_actor_id": "01M30B3Y1SNEPGNQJ489NMR8TT",
    "claimed_by_actor_id": "01M30B3Y1SNEPGNQJ489NMR8TT",
    "claimed_at": "2026-09-20T21:21:24.047605506Z",
    "lease_expires_at": "2026-09-20T21:51:24.047605506Z",
    "claim_count": 1,
    "version": 1,
    "created_at": "2026-09-20T21:21:24.026248465Z",
    "updated_at": "2026-09-20T21:21:24.048938578Z",
    "blocked": false
  },
  "lease_token": "gu-zHLY0JqUx4F767USCHPjyR_rrQovZNgZMstT92Ic",
  "lease_expires_at": "2026-09-20T21:51:24.047605506Z"
}
```

`lease_token` is the only field that is not derivable from a later read. Capture it before anything else can
fail. `priority` is numeric: 1 highest, 3 normal, 5 lowest. A claim without `--start` does not transition the
task, so `status` is whatever it was; with `--start` it is the state the task was moved to, and `started_from`
says where it was.

## Leases

A lease is a claim with a deadline. `lease_expires_at` is absolute UTC, not a duration, so a worker never has to
reason about its own clock drift relative to the store.

Renew before the deadline:

```sh
tix claim renew infra-42 --token "$TOKEN" --ttl 15m
```

If nobody renews, the lease expires. `tix claim sweep` reaps expired leases and, for any state whose workflow
definition sets `revert_on_lease_expiry`, sends the task back to its `revert_to` state. The default workflow
marks `doing` that way, reverting to `todo`. A server started with `tix serve` runs the sweeper on a ticker
(`--sweep-interval`, default `1m`); on a machine with no server, run `tix claim sweep` from cron or before each
poll. `--dry-run` reports what would be swept without writing.

Sweeping clears the claim fields and records, on the task itself, the instant the claim expired and the actor
that held it: `lease_expired_at` and `lease_expired_by_actor_id`, both cleared again by the next claim. They are
what lets a reader tell a task nobody ever took from a task somebody took and stopped answering for, once the
lease columns are gone; the lease-expired event and its audit entry remain the full record. Surfaces treat the
evidence as current for 24 hours and then stop reporting it, without clearing the fields.

No supervisor is involved in any of this. A worker that is SIGKILLed, loses power or is scheduled away simply
stops renewing, and its task returns to the queue. Expiry is lazy: a lapsed lease reads as unclaimed at the
next query, so the task is claimable again with nothing running at all.

The status is the part that is not lazy. Until a sweep runs the task sits in whatever state it was left in, so
a worker draining the queue with `tix claim next -s todo` will not see a crashed `doing` task again: it
gets `no_task_available`, exit 3, while the task is claimable. Either sweep, or do not scope the claim by status.
`tix status` reports how many leases have expired and are unswept, which says whether anything is sweeping.

### How long a lease lasts

A claim that names no `--ttl` takes the first length set on this list, most specific first:

| Level | Set with | Notes |
| --- | --- | --- |
| claim | `tix claim task/next --ttl 15m`, `ttl` on the claim request | refused when above the maximum |
| task | `tix task add --lease 2h`, `tix task edit REF --lease 4h`, `lease` on `POST /tasks` and `PATCH /tasks/REF`, the Lease field of Add with details and the Lease row of the task screen | `--lease ""` clears it |
| project | `tix project edit KEY --lease-default 2h`, `lease_default` on `PATCH /projects/KEY`, the Claims panel on the board | `""` inherits the tenant's |
| workflow | `default_lease` in an authored workflow | the shipped builtin's figure does not count |
| tenant | `tix tenant edit KEY --lease-default 1h`, the Tenant screen | |
| deployment | `lease.default` in the config file, `TIX_LEASE_DEFAULT` | |
| built-in | 30m | |

The ceiling is the lowest of the deployment's `lease.max` (24h when unset), the tenant's `lease_max` and the
project's `lease_max` (`tix project edit KEY --lease-max 8h`). A project can only lower the tenant's ceiling:
setting one above it is refused. A `--ttl` above the ceiling is refused; a length from any other level above it
is cut down to it, so lowering a maximum later never stops claims.

The same order decides a renewal that names no `--ttl`. Setting a task's or a project's length refuses a figure
above its ceiling, and each change is a `task.update` or `project.update` with its audit entry and event.

Every claim and renewal reports what it granted and why:

```json
"lease": {"ttl": "4h0m0s", "source": "project", "max": "24h0m0s", "max_source": "builtin"}
```

`source` and `max_source` are one of `claim`, `task`, `project`, `workflow`, `tenant`, `deployment` and
`builtin`; `clamped` is true when the length was cut to the ceiling. `GET /api/v1/tasks/REF/lease` reports the
same for a claim taken now, `tix task show` prints it as `claims last 4h, from the project`, and the task screen
shows it under the Lease row.

A task's lease travels with the task through `tix task copy`, a template and the next occurrence of a repeating
task, and through export and import, because it describes the work rather than the worker.

## Taking a lease back before it runs out

Waiting is the ordinary answer, and on a workflow with a long `default_lease` it is an expensive one. An actor
holding `task:reclaim` can end a live lease without its token:

```sh
tix claim reclaim infra-42 --reason 'agent host died'
```

The task is free at once: the previous holder's token stops working exactly as it would after an expiry, and
the next `tix claim next` can pick the task up.

A reclaim moves the lease and nothing else. The task keeps its status, a finished task stays finished, and
`revert_on_lease_expiry` is not consulted, since that rule belongs to a lease that lapsed, not to a person who
decided. Reopening finished work is `tix task mv`, made separately so the trail says who chose it.

A reclaim writes no `lease_expired_at` / `lease_expired_by_actor_id`. Those columns mean "the holder stopped
answering", which is how a repeatedly dying agent is spotted, and an operator's decision recorded there would
read as exactly the failure it is not. What happened is in the audit entry, under the action `task.reclaim`,
and in the `task.reclaimed` event, which carries the previous holder, the status the task kept and the reason
if one was given.

`task:reclaim` is not part of `task:claim`. Every worker holds that one, and a worker able to end another
worker's lease can end work it knows nothing about. The `admin` role holds it through `*`; `member` does not.

## Why a zombie cannot write

A worker whose lease expired while it was blocked on something has no way to notice on its own. The lease token
makes that harmless: while a task holds a live lease, its status and its results can only be written under
that lease's token.

- `tix claim renew` needs `--token`
- `tix claim release` needs `--token`
- `tix task mv` needs `--lease-token` when the task is claimed
- `tix artifact put` needs `--lease-token` when the task is claimed

This holds for the holder too. The token proves the process that holds the lease, not the account it runs
under: several workers often share one agent token, and a worker whose lease lapsed and whose task was then
re-claimed by the same account is exactly the zombie the guard is for. So a holder that leaves the token out is
refused like anybody else, and the message says it is the holder and names the flag and the field to pass.

A token that is not the one currently held, and no token at all, both fail with exit 4 and a `lease_expired`
error:

```console
$ tix claim renew default-1 --token stale
error: lease_expired: the lease on task "default-1" is no longer held under that token; claim it again

$ tix task mv default-1 done
error: lease_expired: task "default-1" is claimed by you; pass the lease_token your claim printed (--lease-token TOKEN on the command line, lease_token over the API)

$ tix artifact put default-1 --kind result --payload '{"stale":true}'
error: lease_expired: task "default-1" is claimed; supply the lease token
```

When the lease expired and another worker re-claimed the task, the store minted a new token. The old one no
longer matches, so the zombie can neither move the task out from under the new holder nor write a result over
it. A zombie presenting no token at all is refused the same way, so the zombie does not need to cooperate and the
new holder does not need to defend itself.

One guard decides this, `requireLeaseToken`, and it runs against the lease rather than against the token's text:
the store is asked to renew under the offered token, so holding the lease is what passes. A task whose lease
has lapsed and that nobody has re-claimed reads as unclaimed and takes these writes with **no** token; offering
one for a lease that is no longer live is itself a `lease_expired`, because a caller that believes it still holds
the task should find that out rather than write.

### What the lease deliberately does not cover

tix is one queue shared by humans and agents, so two writes are left open on purpose:

- **Comments.** `tix comment add` never needs a token, on a claimed task or any other. A person commenting on a
  task an agent is working is the ordinary case, and comments are append-only: nothing replaces another, so
  there is no work for a token to defend. It is also the channel that always works from the browser, which holds
  no lease, and that is what makes guarding the artifact list affordable.
- **Field edits.** `tix task edit` never needs a token. Re-prioritising, re-assigning or re-titling live work is
  what a human operator is for. The control for two editors colliding on a field is `--version`, which refuses
  an edit built on a stale read in either direction; a lease answers a different question, and answers it wrongly
  for the common case.

Custom fields are the part of an edit closest to being work product, and the lease-bound way to write them
already exists: pass them to the transition the holder makes anyway, which carries the token.

Because the browser and terminal interfaces cannot mint a lease token, neither can move a claimed task nor
attach an artifact to one; both can always comment on it and edit its fields. Ending a live lease without its
token is a separate authority, `task:reclaim`, described above.

## tix claim exec

`tix claim exec` is the whole loop in one command: claim, run a child process while renewing the lease, then
release with the child's exit status recorded as the result.

```sh
tix claim exec --on-start doing -- ./worker.sh
tix claim exec --ref infra-42 --on-start doing --on-failure blocked -- make test
```

| Flag | Effect |
| --- | --- |
| `--on-start` | status to move the task to, in the same write as the claim, before running the child |
| `--on-success` | status to release to when the child exits 0 (default `done`) |
| `--on-failure` | status to release to when the child exits non-zero |
| `--ref` | claim this task instead of the next eligible one |
| `-p`, `-s`, `-l`, `--ttl`, `--actor` | as for `claim next` |

The release status must be reachable from the task's current state. The default workflow has no `todo` to `done`
edge, so `--on-start doing` is not optional there; without it the release fails after the child has already run.

The child's exit status becomes the exit status of `tix claim exec`, which is why the exec exit codes are
different from every other command:

| Exit | Meaning |
| --- | --- |
| 3 | no eligible task; the child was never started |
| 4 | the lease was lost |
| other | the child's own exit status |

Because 3 and 4 collide with plausible child exit codes, distinguish them by checking whether the child produced
output, or claim explicitly with `claim next` when the distinction matters.

If `tix claim exec` is killed, renewal stops with it. The lease expires on schedule and the task becomes
claimable again with no cleanup step.

## Exit codes

Every command uses the same table, which `tix --help` also prints.

| Exit | Meaning |
| --- | --- |
| 0 | success |
| 1 | error |
| 2 | usage, including an invalid flag or a dependency cycle |
| 3 | not found, including an empty queue and a filter term that names nothing |
| 4 | conflict, including a held task, a lost lease and a version clash |
| 5 | permission denied |
| 6 | precondition failed, such as an illegal transition or a task with subtasks |
| 7 | a system tix imports from could not be read, such as an unreachable Jira |

An empty queue is exit 3 with a `no_task_available` error on stderr, not exit 0 with an empty result.

Exit 3 carries two different answers, so a polling worker should read the error code and not only the number.
`no_task_available` is "sleep and try again". `not_found` is a filter term naming something this tenant does not
have, which sleeping will not fix: the queue is not empty, the question was wrong. Anything above 3 is a real
failure either way.

```sh
if ! claim=$(tix claim next -p infra -s todo -o json -q 2>err); then
  case $? in
    3) grep -q no_task_available err && exit 0 || { cat err >&2; exit 1; } ;;
    *) cat err >&2; exit 1 ;;
  esac
fi
```

A listing that fails writes nothing to standard output, so a pipeline reading only stdout cannot mistake a
failure for an empty answer. Where records were already streamed, a bracketed document is left unterminated
rather than closed. See [scripting.md](scripting.md#exit-codes).

Exit 7 is the one failure worth retrying rather than alerting on. It means a system tix imports from could
not be read, which is an outage somewhere else and usually over by the next run; a scheduled `tix sync run`
can back off on 7 and page someone on 1.

## Tokens and scopes

The browser's **Connect an agent** screen (`/connect`) issues a token and fills it into every command an
agent needs, one tab per way in: CLI, MCP (a tab per client), SSH, API and Skill. Each tab is a link, so
`/connect?tab=mcp&client=codex` is the Codex setup for your server. See
[web-ui.md](web-ui.md#connect-an-agent).

Give an agent a token, not a user session:

```sh
tix token create ci --scope task:read --scope task:claim --scope task:transition
```

`--project` on `token create` takes either the project's key or its id, the same as `-p/--project` on `task ls`,
`claim next` and friends: `tix token create ci --project infra ...` restricts the token to that project.

The token value is printed once and cannot be retrieved again. Supply it with `--token`, or the `TIX_TOKEN`
environment variable, or a named context (`tix ctx add NAME --server URL --token TOKEN --use`), which every
command then presents. `tix whoami` says which one is in use.

`tix token ls` lists what a tenant holds, with the name, scopes, claim requirement, creation time, expiry and
last use of each; `tix token rm ID` revokes one, and a revoked token stops authenticating immediately.

### Running AI agents

Give every agent its own token, and do not share one admin token between agents. When several agents work
through one token, history cannot tell them apart and nothing stops one from moving a task another is
working. A setup that keeps them apart:

```sh
tix token create worker-1 --actor worker-1 --project infra --require-claim \
  --scope task:read --scope task:claim --scope task:transition --scope comment:write
```

- **One token per agent.** Each agent's changes then carry its own token name in the audit trail.
- **`--actor`** an agent actor of its own, if you want claims and history to name the agent rather than you.
  A claim belongs to an actor, so two tokens acting as the same actor share their claims.
- **`--project`** confines the token to the project the agent works in.
- **Minimal scopes.** The four above work a queue; add others only when the agent needs them.
- **`--require-claim`** refuses any change to a task the agent's actor has not claimed.
- **`--visibility`** keeps the token to the tasks it could claim or those assigned to it, with the
  `agent-visibility` flag on; see [Visibility modes](#visibility-modes).

### Tokens that require a claim

A token minted with `--require-claim` (`require_claim` over the API, a checkbox on the browser's issue form,
the "require a claim" field in the terminal's token form) changes a task only while its actor holds a live
claim on it. Without one, these are refused as permission denied, exit `5` (HTTP `403`):

- moving a task (`tix task mv`, `tix task done`, a route, a bulk move, the board), dry runs included;
- editing its fields, ticking a checklist item, adding or removing a tag;
- moving it to another project;
- deleting it, and every subtask of a cascading delete;
- each task of a bulk action, reported as that task's refusal while the rest are applied.

The message says what to run:

```console
$ tix task mv infra-12 done
error: forbidden: this token requires a claim on infra-12 before changing it; run: tix claim task infra-12 --start
```

Claiming is not affected, so `tix claim task REF --start` and `tix claim next --start` claim and move in one
step. Nor are creating tasks, commenting, reactions, reading, renewing and releasing a claim. Stars, snoozes,
dependencies, and restoring or purging a task from the trash are not gated either: a dependency or a snooze
changes no field of the task, and a trashed task cannot be claimed. Leave `task:delete` off an agent's token
if it must not purge the trash. A claim held by
another actor, or one whose lease has run out, does not count. Moving a claimed task still needs the lease
token, as it always has, and a move into a finished state under it releases the lease.

The setting is fixed when the token is minted. Tokens have no edit path; `tix token rotate` keeps it, and to
change it you issue a new token and revoke the old one. People signed in, SSH sessions, a shell holding the
database and tokens without the setting behave exactly as before.

### Names and expiry

A token's name has to identify one token of its actor: two of your credentials called `ci` make "revoke the
one that leaked" a guess. No actor may hold two live tokens of the same name, on every surface: the command
line, the API and the browser. Names are per actor, not per tenant, so another person's `ci` is neither
refused nor revealed to you, and the admin listing names each token's owner beside it. A revoked token
keeps its name in the listing and releases it, which is what lets a rotated token keep its name.

`tix token rotate NAME` looks for the name among the tokens you may manage, in this order: yours, then your
agents', then those of agents nobody owns. Another person's token, or one of an agent somebody else owns, is
picked by name only with `--actor`, so a member who mints a token under the name an admin rotates by cannot
make the admin's rotation fail or land on the wrong token. When two tokens of the same rank carry the name,
the command asks for the identifier or `--actor`.

Give a token an expiry. It is the only control that bounds what a leaked token can do while nobody has
noticed, and an agent's credential is by definition held somewhere you do not watch.

```sh
tix token create ci --expires 2027-01-01 --scope task:read --scope task:claim
```

**`tix token create` defaults to a 90-day expiry.** This is a breaking change: until it landed, omitting
`--expires` minted a token that never expired, so a script that said nothing got an immortal credential and
now gets one that stops working after ninety days. `--expires never` is the only way to mint a
non-expiring token, and it is still there for the credential that genuinely needs one.

```sh
tix token create ci --expires never --scope task:read   # never expires
tix token create ci --expires 30d   --scope task:read   # a duration from now
tix token create ci --expires 2027-01-01 --scope task:read
```

`--expires` takes a duration such as `90d`, a date, an RFC 3339 timestamp, or `never`. The browser form at
`/admin/tokens` proposes ninety days too, so the product does not hand out an immortal credential on one
surface and a bounded one on the other. `tix token ls` shows which of your tokens expire
and when.

The HTTP API has no default of its own and is left that way. `POST /api/v1/tokens` takes the `expires_at` the
caller sends and mints a non-expiring token when the field is absent, because an API client composes the
value rather than typing it, and a transport that quietly rewrites a field nobody set is worse than one that
does what it was told. The ninety days belong to the two surfaces a person drives.

### Rotating a token

`tix token rotate ID|NAME` replaces a token in one step: it issues a new one with the same name, scopes,
project, claim requirement and lifetime, prints its value once, and retires the old one.

```sh
tix token rotate ci                  # the old value stops at once
tix token rotate ci --grace 10m      # the old value keeps working for ten minutes
tix token rotate 01J000000000000000000A --actor ci-bot -o json
```

- **Lifetime.** The new token gets the old one's lifetime counted from now: a 90-day token rotated on day 80 is
  good for another 90 days, and a token that never expired still does not. Rotating should not shorten a
  credential each time it is done.
- **Grace.** `--grace` keeps the old value working beside the new one for up to `24h`, so a running agent can
  pick up the new value without a failed request. The default is `0`: after a leak, stop it now. The end of
  the window is stored on the old token as its revocation time, so nothing has to run when it closes. Until
  then the listings show the old token as *retiring*; `tix token rm` on it, or disabling its user, ends the
  window at once. A retiring token cannot be rotated again: rotate its replacement.
- **Who may.** A token may rotate itself without `token:admin`, so an agent can rotate the token it runs
  on, and a signed-in person (or their login token, which carries `account:read`) may rotate their own
  tokens and their agents'. A script's token rotates only itself, not its siblings, and so does a token
  pinned to a project unless it holds `token:admin` for that project. Anybody else's token
  needs `token:admin`; without it, somebody else's token is answered exactly as a missing one.
- **Expiry from a token.** When a token without `token:admin` rotates another token, the new one expires no
  later than the rotating token, as a token it mints would. A token rotating itself keeps its lifetime. The
  new token never carries a scope the rotator does not hold, by the same rules as `tix token create`.
- **Trail.** The audit entry is `token.rotate`, or `token.rotate_other` for somebody else's token, naming the
  old and new token ids and never a value; the event is `token.rotated`.

Over HTTP it is `POST /api/v1/tokens/{id}/rotate` with an optional `{"grace": "10m", "actor_id": "..."}`,
answering `201` and the issued token, and so an MCP tool. The browser's Tokens screen has a Rotate button
beside Revoke, and the terminal's account view rotates the selected token with `R`.

An agent rotating its own token, without downtime:

```sh
new=$(tix token rotate "$TOKEN_NAME" --grace 10m -o json | jq -r .token)
tix ctx add work --server "$SERVER" --token "$new" --use   # or update TIX_TOKEN wherever it lives
```

Store the new value before the window closes; it is not shown again.

### Your own tokens and agents

You do not need `token:admin` to run your own credentials. Any person signed in, a viewer as much as an admin
and whether they signed in with a password or single sign-on, may create, list, rotate and revoke tokens that
act as themselves, from the browser's Settings, `tix token create` and `POST /api/v1/tokens`:

```sh
tix token create laptop --scope task:read --scope task:write
```

The usual ceiling holds: a token never names a scope its creator does not hold, `account:read` is only for your
own account, `global:admin` only for a global admin and `scim:provision` only for a tenant admin. A token
pinned to a project needs that project to be visible to you; a project hidden from you is answered as not
found. From a token rather than a sign-in, this needs the `account:read` your `tix login` token carries: a
script's token cannot mint, list or revoke its person's other tokens, though it may still rotate itself.

**Agents with an owner.** A member or admin may create an agent, a service account, and owns it:

```sh
tix actor create ci-bot --display-name "CI bot"
tix token create ci --actor ci-bot --scope task:read --scope task:claim
tix pair --actor ci-bot --scope task:read      # pair the app as the agent
```

The owner mints, lists, rotates and revokes the agent's tokens and pairs it, within the owner's own scopes. A
viewer may not create agents. Agents created before owners existed, or by the shell holding the database,
have no owner and stay with the tenant's admins.

**The person decides at use time.** A token acting as you never does more than you may now: a demotion, a
project grant or restriction, and a disable reach it on its next request, as for every token. An owned
agent's tokens answer to its owner the same way, whoever issued them: an admin's `*` token for a member's agent
holds no more than the member, the owner's grants narrow it project by project, and the owner being
disabled, deleted or removed from the tenant stops it. An agent has no role of its own to raise, so an owner
cannot give it more than they have.

**Handing an agent over.** Only `token:admin` changes an agent's owner, to another enabled member or to
nobody, from the agent's screen or the command line; the agent's tokens follow the new owner at once:

```sh
tix actor transfer ci-bot --owner carol
tix actor transfer ci-bot --none                # back to the tenant's admins
```

Without `token:admin`, the listing shows your tokens and your agents', and nobody else's; a token that is
neither yours nor your agent's is answered as not found when you try to revoke or rotate it. Token names are
per actor, so a name somebody else uses is free for you. The audit trail records the issuer as before, and
`agent.create` and `agent.owner` for the agents. A `user:admin` renames an agent, or a person, with
`tix actor rename OLD NEW`; it keeps its identifier, so its tokens go on working.

A person without `token:admin` owns at most 20 agents. The handles `local`, `visitor`, `system` and `scim`
belong to tix's own actors and are refused to every person and agent, and so is any handle starting `ext-`,
which names the placeholders an import creates. A person signing in with such a name gets `ext_` instead.

### Revoking somebody else's token

`token:admin` reaches every token of the tenant, not only your own, on every surface: `tix token ls --actor
carol` lists hers and `tix token rm ID` ends it.

In the browser, `/admin/tokens` lists the whole tenant's tokens to a reader holding `tenant:admin`, with an
Owner column saying whose each one is, and offers the same confirming disclosure to revoke them. A reader
without `tenant:admin` sees their own and their agents' by default, and the Actor box above the table lists
anybody else's on `token:admin` alone, as `--actor` does: `/admin/tokens?actor=carol`. The own-tokens-only
view was decided before anybody considered incident response, and it was useless for the case the browser has
to serve: somebody else's token leaking and needing to be dead now.

Revoking a token that is not yours is recorded in the audit trail as `token.revoke_other` rather than
`token.revoke`, against the actor who performed it, so an operator reading the trail afterwards can tell the
two apart by filtering on the action. The entry names the token and the actor it belonged to.

| Scope | Grants |
| --- | --- |
| `task:read` | read tasks |
| `task:write` | create and edit tasks |
| `task:transition` | move a task between states |
| `task:claim` | claim, renew, release |
| `task:reclaim` | end the lease another worker holds |
| `task:approve` | cross a workflow edge that names it, such as approving or rejecting in the `tix-agent-review` and `tix-approval` templates. No role but `admin` carries it, so the worker doing the work cannot sign it off |
| `task:delete` | delete and restore tasks |
| `project:read` / `project:write` | read and change projects |
| `workflow:read` / `workflow:write` | read and change workflows |
| `comment:write` | comment on tasks |
| `artifact:write` | attach artifacts |
| `event:subscribe` | subscribe to the event stream: task, comment, artifact, dependency, label, project, workflow and field events. Events about people, credentials, webhooks and sync sources additionally need the admin scope that reads them |
| `user:admin` | manage users |
| `token:admin` | manage tokens |
| `webhook:admin` | manage webhooks |
| `tenant:admin` | manage the tenant, its members and its domains |
| `global:admin` | act as a global admin: create tenants, reach every tenant. Not carried by `*`; see [tenancy.md](tenancy.md#global-admins) |
| `account:read` | read the token owner's own account history, which names every tenant they belong to, and list or revoke the owner's own sessions. Not carried by `*`; minted only for the owner's own actor; see [tenancy.md](tenancy.md#account-history) |
| `scim:provision` | answer the SCIM endpoints under `/scim/v2` for an identity provider, and nothing else. Not carried by `*`; carried alone, with no project; minted only by a tenant admin; refused outside `/scim/v2`; see [scim.md](scim.md#the-token) |
| `sync:admin` | manage and run import sources |
| `audit:read` | read the audit log |
| `export` / `import` | stream a tenant snapshot out or in |

`*` grants everything but `global:admin`, `account:read` and `scim:provision`, and is what the `admin` role
carries. Human roles map to scope sets: `viewer` gets the read scopes plus `event:subscribe` and `audit:read`;
`member` adds task write, transition, claim, comments, artifacts and `export`; `admin` gets `*`.

A token acting as a person never holds more than that person's role grants now. A `*` token, which `tix login`
stores, is an admin's while its person is an admin and a member's once they are made a member; it stops
working when they leave the tenant. A token a person mints for an agent actor answers to that person the
same way: it holds no more than the person's role grants now, and stops working when they leave the tenant.
Rotating it as another admin makes that admin its issuer. A token minted by the shell holding the database
keeps the scopes it was minted with. The token listing shows the issuer as `issued_by`.

`--project` on a token pins it to one project, and it cannot create new ones. Another project, and every task
in one, answers to it as not found, the same as a reference that names nothing, in a filter too. A task whose
parent sits in another project reads as having no parent, so `is:root` lists it. A project-scoped credential
subscribing to the event stream has its subscription narrowed to that project, and naming a different project
is refused.

A useful agent token is `task:read`, `task:claim`, `task:transition` and, if the agent comments on its work,
`comment:write`. Anything more is unnecessary.

### Public keys

A public key is the third kind of credential, beside a password and a token. `tix ssh` and `tix serve
--ssh-listen` accept only the keys somebody enrolled, and a session holds exactly the authority its key's actor
holds in that tenant: the key itself grants nothing, so the authority is read from the membership on every
connection. Enrol one with `tix user key add --file ~/.ssh/id_ed25519.pub --actor <handle>`, or over the API at
`/api/v1/ssh-keys`, or in the browser at `/admin/ssh-keys`. The SSH username selects the tenant rather than an
account: `ssh tix@host` for a key enrolled in exactly one, `ssh acme@host` to name the tenant when a key is
enrolled in several. See [deployment.md](deployment.md#the-terminal-interface-over-ssh).

`tix ssh --demo` makes the opposite trade and is off by default. There any key is accepted, the fingerprint is
the whole identity, and each new one is handed a seeded ephemeral tenant that is deleted after `--tenant-ttl`
without a visit. That listener faces strangers, so it refuses to share a database with real work.

An enrolled key also runs tix commands on the listener, `ssh acme@host task ls -o json`, with nothing
configured on the client; see [deployment.md](deployment.md#commands-over-ssh). An agent should still use a
token: it carries only the scopes you grant, where a key carries everything its person's role allows.

## Adding many tasks

To add tasks, create each one: `tix task add` per task, `POST /api/v1/tasks`, or the task create tool under
MCP. A batch of a few dozen is still just that many calls. For a plan written as a list, one line per task
reads in one call, with no mapping:

```sh
printf 'Write the migration ^infra-12 !high\nRun it on staging\nRun it on production due:fri\n' |
  tix import tasks -p infra --lines -
```

Each line is quick-add syntax, and a line that names someone unknown or a parent that does not exist
stops the whole list, so nothing half-lands. `tix import tasks` with a file and a mapping is for files
another tool wrote, a Jira or GitHub export, not for tasks an agent makes up; under MCP the import is a
destructive tool for that reason. See [import-export.md](import-export.md).

## Reporting results

`tix claim release` records what happened:

```sh
tix claim release infra-42 --token "$TOKEN" --status done \
  --result exit_code=0 --result artifact=s3://bucket/build.tar.gz \
  --comment "built at $(git rev-parse --short HEAD)"
```

`--result` takes repeatable `key=value` pairs, `--comment` records a comment with the release, and `--status`
transitions the task if the workflow allows that edge from the current state. A status the workflow does not
define is exit 2, and the message lists the states it does.

### Finishing releases the lease

`tix task mv REF done --lease-token TOKEN`, or any move into a terminal state (a `done` or `cancelled`
category) under the caller's own live token, gives the lease up in the same write. The audit trail shows the
transition and then a `task.release` with `reason: terminal`, and a `task.released` event follows the
`task.transitioned` one. A move into a non-terminal state keeps the lease.

A script that still runs `tix claim release REF --token TOKEN` afterwards keeps working: a release whose token
no longer matches succeeds without writing anything when the task is unclaimed, finished, and the release
carries no status, result or comment. One that carries something to write is refused with `lease_expired`, so
a stale token cannot attach a result to finished work.

A move into a terminal state while somebody else holds a live lease is refused for want of their token, as
before.

## Dry runs

`tix task mv REF STATE --dry-run`, with or without `--hops`, and `dry_run` on `POST /api/v1/tasks/REF/transition`
and `/route`, run the move inside its transaction and roll it back. Every check the move makes is made: the
state exists, the edge exists, a required comment or scope, the lease token and `--version`. A refused dry run
fails with the same error and exit code as the move, so `--dry-run` approving a state means the move will take
it. A route dry run judges each hop against the state the hops before it would leave.

## Watching instead of polling

An agent that reacts to work rather than polls for it should subscribe to the event stream over WebSocket and
claim when a `task.created` or `task.released` event arrives. See [api.md](api.md) for the protocol and for
resuming a subscription after a disconnect without missing events.

`tix watch -o ndjson` gives the same stream on the command line, for a script or for a person watching agents
work: `--type` narrows to event types, `--project` to projects, and `--actor` to the agents whose activity
matters right now, each repeatable. `--since` resumes without a gap. On connecting it prints one line to
standard error confirming the stream is live and what it is filtered on; standard output carries nothing but
events, so a script reading ndjson off stdout never has to skip it. See
[scripting.md](scripting.md#watching-the-event-stream) for the human-readable default a person reads instead
of ndjson.

## Handing one task over from the browser

The task screen's **Hand to an agent** button gives a prompt, filled in for that task and server, that tells
an agent to claim the task with `tix claim task REF -o json`, read it with `tix task show REF`, comment on its
progress with `tix comment add`, and close it with `tix claim release REF --token LEASE --status done`. It
also gives the command that starts Claude Code, Codex, OpenCode, Gemini CLI, Cursor or VS Code on that prompt,
and a variant for an agent holding the [MCP tools](mcp.md). It never contains a token: the agent brings its
own, through its configuration or `TIX_TOKEN`. See [web-ui.md](web-ui.md#handing-a-task-to-an-agent).

## Access levels

With the `task-access-levels` flag on, a task above an agent's ceiling is missing for it everywhere,
including `tix claim next`, and naming it answers like an unknown reference (exit 3). An agent never reads a
level its owner cannot, and a token reads no more than the person who minted it. Narrow an agent further with
`tix member ceiling AGENT LEVEL` or `tix token create NAME --actor AGENT --ceiling LEVEL`. An agent may lower a
task's level with `tix task level REF LEVEL`, never raise one; `tix whoami -o json` reports its `ceilings`.
See [access-levels.md](access-levels.md).

## Visibility modes

Grants and ceilings decide which projects and which levels an agent reads. A visibility mode keeps it to a
slice of that: the queue it works, or the tasks it was handed. Modes sit behind the `agent-visibility`
[feature flag](feature-flags.md), experimental and off by default.

| Mode | The agent sees |
| --- | --- |
| `grant` | whatever its grants and ceilings allow, as without the flag |
| `claimable` | the tasks open to a claim right now, plus those it holds a claim on and those it created |
| `assigned` | the tasks assigned to it, plus those it holds a claim on and those it created |

A task is open to a claim while it is not trashed, not finished, held by no live lease, not snoozed, and
waits on no unfinished dependency. Whether the agent may take it is still up to its scopes, so a read-only
token under `claimable` sees the queue without taking from it. A task somebody claimed on the agent's behalf
(`--actor`) is one it holds. A task it created stays visible under every mode, so an agent that files a
follow-up or splits off a subtask can always read it back; creating needs only the scopes it needs today.

An agent carries a mode, and so does each token, a person's token as much as an agent's. Both apply: a
token under `claimable` for an agent under `assigned` sees the assigned tasks that are open to a claim, and
never a task the agent's own mode hides.

A task outside the mode is missing exactly as an unknown reference is, on every path that also hides a task
above a [ceiling](access-levels.md): listings, counts, `tix claim next`, the inbox, the audit log, the
event stream and its replay, webhooks the agent owns, exports and every link from a task it can read. The
history of a task goes with it and comes back with it: an agent assigned a task reads everything about it,
and a claimable agent stops reading a task as soon as somebody else claims it or it is finished.

### Setting a mode

```sh
tix tenant feature set ~ agent-visibility on
tix actor create triage-bot --visibility assigned        # a new agent held to what it is handed
tix actor edit ci-bot --visibility claimable             # an existing one held to the queue
tix token create queue --actor ci-bot --visibility claimable --scope task:read --scope task:claim
tix whoami -o json | jq .effective_visibility            # what the credential in use is held to
```

Only the agent's owner or a tenant admin changes an agent's mode, never the agent itself, and a person
cannot be given one: narrow your own credentials by minting a token with `--visibility`. A token's mode is
fixed when it is minted and kept by `tix token rotate`. A token held to a mode mints only tokens held to the
same mode, so a narrowed credential cannot hand out a wider one. Every change is audited as
`agent.visibility`.

Over the API it is `PUT /api/v1/actors/ID/visibility` with `{"visibility": "assigned"}`, and `visibility`
on `POST /api/v1/actors` and `POST /api/v1/tokens`. An agent and a token carry `visibility` while the flag is
on and the mode is not `grant`; `GET /api/v1/whoami` carries `effective_visibility`: `grant`, `claimable`,
`assigned` or `claimable+assigned`. In the browser the agent's screen has a Visibility dialog for its owner
and the tenant's admins, the New agent dialog and the token form a Visibility picker, and the token list
names each token's mode. The terminal's token form offers the mode and its token rows name it. With the
flag off none of it is drawn and a mode other than `grant` is refused.

### Why an agent cannot see a task

`tix access explain AGENT REF --action claim` tells an agent's owner whether it may, and if not which factor
refused: its mode or its token's, a ceiling it or its owner sits below, a token pinned to another project, a
missing scope or `require_claim`, with what would change it. An agent runs it on itself with no subject. See
[access-explain.md](access-explain.md).

## Related

- [scripting.md](scripting.md) for output formats, piping and NDJSON
- [workflows.md](workflows.md) for state machines and what `revert_on_lease_expiry` does
- [api.md](api.md) for the same operations over HTTP
