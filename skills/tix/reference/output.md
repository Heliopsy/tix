# Machine-readable output

Formats, JSON shapes and the task commands beyond the loop.

`-o json`, `-o yaml`, `-o ndjson` (default is `table`), and `-o csv` on
`tix task ls` only. `tix task ls`
streams so large listings never buffer. Machine formats **never** carry
colour escapes, even with `--color` forced. `-q` suppresses diagnostics (not
errors, which still go to stderr with a nonzero exit), and it does not
suppress the command's own result table.

Timestamps in `json`, `yaml`, `ndjson` and `csv` are always RFC 3339 in UTC.
Only the `table` format follows a date preference (the person's own from
`tix user time`, the tenant's default, or the deployment's
`output.time_format`), so never parse a date out of a table.

```console
$ tix claim next -p default -s todo -o json -q
{
  "task": {"ref": "default-1", "status": "todo", "priority": 2, ...},
  "lease_token": "M3eGR7ubYpHzHaUJ3nl-weTlTY1DL2q577Nqk2aHp8M",
  "lease_expires_at": "2026-09-22T10:23:38.942529676Z"
}
```

`priority` is numeric: 1 highest … 5 lowest, 3 is `normal`. `--priority
high` on `task add` maps to `2`.

**A failed listing writes nothing usable to stdout:** a listing that fails
part way through leaves its JSON array *unterminated* on purpose, so a
consumer gets a syntax error rather than a short listing it would believe.
Check the exit status; never infer success from parseable output.

Reading one task or a few:

```sh
tix task show default-1 -o json      # one task
tix task tree default-1              # a task and its descendants
tix task link default-1 --as markdown   # its web address as a Markdown link, for a PR or a chat
tix task ls -s todo --unclaimed -o json
tix task ls --blocked                # only tasks blocked by a dependency
tix task ls --starred                # only tasks you starred
tix task ls --filter 'deploy api' --limit 10 -o json   # find by words, as the browser's ctrl+k palette does
tix task ls --snoozed                # only snoozed tasks, hidden by default
tix task ls --include-snoozed        # snoozed tasks beside the rest
tix task copy default-1 --to work --with-subtasks --link   # a fresh copy in another project
tix task move default-1 --to work    # the same task in another project, under a new number
tix project ls -o json               # the project keys, if you do not know them
tix project ls --starred             # only the projects you starred (tix project star KEY)
```

When the server sets `server.public_url`, every task in `-o json` output (and
in the API and MCP) carries `web_url`, the address a person opens it at. Hand
that to a human instead of building a link yourself; it is absent when the
server knows no public address, and then `tix task link` needs `--base` or a
remote context. `tix task link` also runs over the SSH listener.

`tix project rm KEY` exits 6 while the project holds tasks. Say what happens
to them: `--move-tasks-to OTHER` (renumbered there, statuses mapped onto its
workflow) or `--delete-tasks` (permanent). `--dry-run` shows the mapping first.
In JSON, `deleted` is how many tasks went and a dry run says `would_delete`.

A project's key can change (`tix project edit infra --key ops`). Every
reference changes with it, so `infra-8` becomes `ops-8`, but the old key stays
an alias: an old reference you hold still resolves, and the JSON you get back
carries the new `ref`. Store the `id` if you need a handle that never changes,
and write the `ref` from the latest response rather than the one you started
with.

A fresh database seeds four projects (`default`, `work`, `homelab`, `house`),
so `task ls` with no `-p` spans all of them, while `task add` with no `-p`
lands in `default`. `--limit` (default 25) sizes a page, `--cursor` continues
one, `--all` follows them for you. Tasks the caller starred (`tix task star
REF`) list first under every sort; a star is per actor, so another worker's
stars never reorder your queue, and a token that stars nothing sees the plain
order. Projects take a star the same way (`tix project star KEY`, `tix project
unstar KEY`): yours alone, it lists the project first for you and sets
`starred` in its JSON. The whole filter language, deadlines and sorting are in
[reference/queries.md](queries.md).

A project can be restricted to the people granted it. One you have no grant
on is simply missing (exit 3), and project JSON carries `restricted` and
`your_role` (`none`, `viewer`, `member`, `maintainer`, `manager`). A manager of
the project or a tenant admin reads and changes who may use it: `tix project
access KEY`, `tix project grant KEY HANDLE|group:NAME ROLE`, `tix project
ungrant KEY SUBJECT`, `tix project restrict KEY` and `tix project unrestrict
KEY`. Anyone else gets exit 5.

A project's JSON may carry an icon as one of `icon` (an emoji or monogram),
`icon_name` (a built-in symbol such as `rocket`) or `icon_image` (the digest of
an uploaded image, fetched with `tix project icon KEY --out FILE`). Set one with
`tix project edit KEY --icon`, `--icon-name` or `--icon-file`; it replaces the
others. None of it affects how tasks are listed or claimed. A tenant carries
the same three fields, set with `tix tenant edit REF --icon`, `--icon-name` or
`--icon-file` and fetched with `tix tenant icon REF --out FILE`.

An actor's JSON may carry `avatar_image`, the digest of its picture, fetched
with `tix actor avatar REF --out FILE`. An agent's picture is set by somebody
holding `user:admin` (`tix account avatar set FILE --actor HANDLE`); it changes
nothing about the work.

**Titles are literal unless you pass `--parse`.** `tix task add` stores the
title you give it, `#`, `@` and `!` included, so pass issue titles and commit
subjects as they are. `--parse` reads quick-add syntax out of the line instead:
`tix task add --parse 'Fix login !high #auth @raj due:fri +web ^infra-3'`.
Prefer explicit flags in scripts; `--parse` is for a line a person wrote. A
`due:` date there is read in the order the caller's date format writes dates
(`due:06.11.2026` under `dotted`); `YYYY-MM-DD` reads the same everywhere and is
what to write. Over HTTP the same switch is `"parse": true` on `POST /v1/tasks`,
which reads `YYYY-MM-DD` only.

**A recurring task makes its own successor.** A task whose JSON carries
`recurrence` (set with `tix task add --repeat 'every week'`, changed with
`tix task edit --repeat` or removed with `--no-repeat`) creates the next
occurrence itself when you move it to a done state, in the same write, and
records it as `recurrence_next_id`. Do not create the next one yourself, or
there will be two. Moving it to `cancelled` ends the series instead.

**Columns and lanes are arranged per reader.** `tix view set board done
--hidden`, `tix view set lanes homelab --starred`, `tix view set board doing
--collapsed` (each flag takes `=false` to undo it), `tix view order lanes work
homelab` and `tix view reset board` change how the caller's own boards and
lanes are drawn (views `board`, `lanes`, `lanes:assignee`, `lanes:priority`,
`lanes:tag`, `lanes:due`, `mine`, `project:KEY`), and `tix view ls
board -o json` lists it. It reorders no listing and changes nothing another
actor sees, so an agent has no reason to touch it unless asked to.

**Your own work is `assignee:me`.** In any filter, `me` in `assignee:`,
`creator:` or `claimed-by:` is the caller, so `tix task ls --mine` (the same
as `--filter assignee:me`) lists what is assigned to you and
`--filter claimed-by:me` what you hold. In the browser the same list is My
work, grouped by deadline. `@HANDLE` is short for `assignee:HANDLE`, so
`--filter '@lena tag:ops'` is lena's ops work.

**Saved filters are named filters a person keeps.** `tix filter save NAME
--filter EXPR [--view list|board|lanes] [--sort FIELD] [--shared]` keeps one,
`tix filter ls -o json` lists yours and the shared ones, `tix filter set`,
`tix filter rename`, `tix filter order` and `tix filter rm` change them, and
`tix task ls --saved NAME` lists what one selects, with its sort. A shared
filter is listed for the whole tenant and only its owner or an admin may
change it. They belong to the person who saved them; do not create or rename
one unless asked to.

**Due dates in a calendar app.** `tix calendar create` (or `--filter EXPR`)
prints a private iCalendar address, once, that Google Calendar, Apple Calendar
or Outlook subscribes to; each task with a due date becomes an all-day event.
`tix calendar show` reports the feed without the address, `tix calendar filter
EXPR` changes what it lists (no expression restores "assigned to me, not
finished"), `tix calendar rotate` issues a new address and stops the old one,
and `tix calendar revoke` stops it. Only do this when a person asks: the
address reads their tasks without signing in.

**Your inbox says what concerns you.** `tix inbox ls --unread -o json` lists
items written when somebody mentions you as `@handle`, assigns you a task,
comments on a task you are assigned to or starred, or moves a task assigned to
you; each names the task (`task_ref`), who (`actor_handle`) and the `kind`
(`mention`, `assigned`, `comment`, `status`); `--kind mention,assigned` lists
only those. `tix inbox count -o json` is the
unread count, `tix inbox read ID` and `tix inbox read-all` mark them, and
`tix inbox prefs --mute comment` stops a kind. `tix inbox channel add NAME URL
--format slack|discord|ntfy|generic --kinds mention` sends your items to an
endpoint of your own (`--off` adds it turned off); its secret is printed once, `tix inbox channel test ID`
tries it and `tix inbox channel deliveries ID` shows how it answered. Write `@handle` in a comment to
get a person's attention; your own changes never reach your own inbox.

**Copy rather than retype.** `tix task copy REF` makes a new task with a fresh
reference, in the same project or another (`--to`), keeping the title (or
`--title`), description, priority, tags, assignee, due date, repeat rule and
the custom fields the target defines. It starts in the target workflow's
initial state unless `--keep-status` finds a state of the same name.
`--with-subtasks`, `--with-comments` and `--with-deps` bring those along, and
`--link` records the original as `copied_from_id`. It never copies a lease, so
a copy of a task you hold is unclaimed. Exit `3` on an unknown project.

**Move when it is in the wrong project.** `tix task move REF... --to KEY` moves
the task itself: same id, comments, artifacts, history and links, the next
number in the target. The old reference keeps resolving, so mentions you wrote
still work; use the new `ref` from the answer from then on. The status is kept
when the target workflow has it (`status_kept`), custom fields the target lacks
are listed in `dropped_fields`. A task somebody else holds is exit `4`; your
own claim moves with it.

**Many tasks in one request.** `tix task bulk ACTION REF...` applies `move
--to S`, `priority --priority P`, `tag-add`/`tag-remove --tag T`, `assign
--assignee H` (empty clears), `star`, `unstar`, `copy --project K`, `delete`
or `restore` to up to 500 tasks (`-` reads references from stdin). Each task
is changed on its own, so read every outcome: the exit status is non-zero when
any was refused, and the others still changed. `tix task edit`, `tix task
copy`, `tix tag rm REF... TAG` and `tix tag add REF,REF TAG` take many
references too, one request per task.

`tix task ls -o csv` prints `ref, project, title, status, priority, assignee,
tags, due, created, updated` for a human's spreadsheet; parse `-o json` or
`-o ndjson` yourself, since a CSV cell that looks like a formula is prefixed
with `'`.

**Recurring shapes of work live in templates.** `tix template ls` lists them,
`tix template use NAME` creates a task (and the subtasks the template holds) in
the template's project or `--project`, with `--title` and `--due-in 3d` to
override (`--no-due` for no due date whatever the template says), and prints
the new task. `tix template save REF --name NAME
[--with-subtasks] [--tenant-wide]` keeps a task's shape, `tix template show`,
`edit` and `rm` manage them. A template is not a task: it never appears in a
listing and cannot be claimed. Titles may carry `{N}`, `{DATE}` and `{PROJECT}`
in any case, filled in at each use.

**Do not poll `tix task ls` in a loop.** `tix watch` subscribes to the event
stream instead; see [reference/queries.md](queries.md).
Where a WebSocket cannot stay up, `tix events --since N --wait 25s -o json`
reads the same events once over plain HTTP; resume from its `next_seq`.
