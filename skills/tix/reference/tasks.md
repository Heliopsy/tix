# Tasks beyond the loop

Adding many tasks, checklists, multi-hop moves, dependencies, deletes, snoozes, imports and stores.

## Adding many tasks

**To add N tasks, call `task add` N times** (or `POST /api/v1/tasks`, or the
MCP task create tool). Do not reach for an import and a mapping file for tasks
you are making up. A plan already written as a list reads in one call with no
mapping, one task per line in quick-add syntax, all lines or none:
`printf 'step one ^default-1\nstep two !high\n' | tix import tasks -p default --lines -`.
`tix import tasks FILE` is for files another tool wrote, a Taskwarrior
export or a todo.txt file among them; see [reference/setup.md](setup.md).

## Checklists

For small steps that do not each deserve a task, a checklist in the
description is enough. A description is Markdown, and `- [ ]` lines are items:

```sh
tix task add "rotate the keys" -p default --body $'- [ ] revoke the old pair\n- [ ] issue the new one' -q
tix task check default-4 1            # tick item 1; `tix task uncheck` clears it
tix task show default-4 -o json | jq .checklist   # {"done":1,"total":2}
```

Items count from 1 in reading order, nested ones included. Pass `--version`
when you read the task first, so a description somebody changed since is a
version conflict, exit `4`, rather than a tick on the wrong line.

## Moving through several states

`tix task mv REF STATUS --hops` reaches a status the workflow only gets to
through another state: it prints the route, then applies one ordinary
transition per hop, so the audit trail records every state the task passed
through. With `--dry-run` it prints the route, makes every check the real
hops would, and writes nothing. When two
routes are equally short it refuses rather than guessing, and asks you to name
one, written `doing>done`.

A workflow may list `create_in`, the states a new task may start in. Then
`tix task add --status done` (or a `status:done` word) exits `2` with `a new
task cannot start in "done"` and names the allowed states: add the task in
one of them, then `tix task mv REF done --hops`, so the work goes through the
flow and its rules. Moving a task between projects and imports are not bound
by it.

## Dependencies

```sh
tix dep add default-3 default-2     # default-3 waits for default-2 to finish
tix dep ls default-3
tix dep graph default-3 -o json   # everything it waits on and everything waiting on it
tix dep rm default-3 default-2
```

A dependency is released when the task it points at reaches a **terminal**
state: `done` or `cancelled` in the built-in workflow, not merely "moved on".
`dep add` fails exit `2` on a self-edge or a cycle (`invalid`, not
`precondition_failed`); the cycle error spells out the existing chain, such as
`default-3 -> default-2 -> default-1`. Adding an edge that already exists
fails exit `4` (`conflict`). `dep ls -o json` carries `depends_on_ref`,
`depends_on_title`, `depends_on_status` and `depends_on_open` beside the IDs.
A task that is itself finished or deleted never counts as blocked.
Moving a task to `done` while it still waits on open tasks is not refused,
unless the workflow's transition sets `requires_dependencies_done`: then it
exits `6` with `cannot move default-3 to "done": it still waits on default-2
(todo)`, and the fix is to finish (or cancel) those first. Otherwise it exits
`0`, prints `default-3 is done but still waits on default-2 (todo)` on stderr,
and the JSON outcome carries `open_dependencies` (ref, title, status). Check
that list before reporting work finished. Cancelling never
warns.

`dep add` needs `task:write` (not just `task:claim`/`task:transition`) and
checks authority over *both* ends of the edge: a project-scoped token can only
link two tasks it can both reach, and a cross-project link with such a token
fails exit `5`, not a database error. `task add --depends-on` is the same
edge, recorded as the task is created, which is what the planning section
uses.

## Undoing a delete

```sh
tix task rm default-4                  # soft delete: gone from lists and from task show
tix task ls --trashed                  # only the deleted tasks, the trash
tix task ls --include-deleted          # the deleted rows alongside the live ones
tix task restore default-4             # and the task is back where it was
```

`task rm` without `--hard` is a soft delete. The task drops out of `task ls`
and `task show` answers exit `3` for it, but `--trashed` (`is:trashed`) and
`--include-deleted` still list it and `task restore` brings it back. `task rm --hard` has no way back: a
restore after it is exit `3` too. Never pass `--hard` to tidy up your own
plan; cancel the task instead, which is terminal and keeps the history.

A tenant admin can turn the tenant's trash off. Then
every `task rm` is permanent, `task rm` says so on stderr, and `task restore`
and `--trashed` fail with exit `6`. `tix task trash -o json` answers
`{"enabled": ..., "held": N}`; check it before deleting anything you might
want back, and prefer cancelling a task over deleting it when it is off.

`tix task purge REF` deletes a task that is already in the trash for good,
with its trashed subtasks. A live task is exit `6` (`not_trashed`), and so is
any purge while the trash is off. It has no way back, so only purge when asked.

A tenant can also tidy up on its own: `tix cleanup show` lists the rules that
move done and cancelled tasks to the trash after N days and empty the trash
after N days, per tenant and per project (`--project KEY`). A task that
vanished from the board weeks after it was finished is probably in the trash
because of them; check `tix cleanup show` before assuming it was deleted by
hand, and `tix task restore` it. `tix cleanup preview --project KEY -o json`
counts what a pass would take now without touching anything. Do not change
these rules or `tix cleanup run` unless asked: the trash rule deletes for
good. [setup.md](setup.md#housekeeping) has the JSON shape and
exit codes.

## Parking a task until later

```sh
tix task snooze default-4 tomorrow     # gone from every listing until 09:00 tomorrow
tix task snooze default-4 3d           # or a duration, a date, or 'YYYY-MM-DD HH:MM'
tix task unsnooze default-4            # back now
```

A snooze is for everybody, not just you, and nothing has to run for the task
to come back: listings compare the wake time with the clock. Snooze a task you
cannot move until a date instead of parking it in a fake status, and note
that it leaves the claim queue for that time too.

## Bringing tasks over from another tracker

For a handful of tasks, copy them one by one with `tix task add`, setting the
assignee, status and due date as you go; check the result with
`tix task ls -o json`.

For a whole tracker, do not script a loop of `task add`: it loses history,
assignees and the link back, and running it twice duplicates everything. Use
`tix sync`, which keeps an external reference on every task so a rerun
refreshes instead of copying again, and carries assignees across by matching
the source's people to tix users (`users` in the mapping; the dry run's
`unmatched_users` names whoever did not match). **Sync runs on the server**: upload the
mapping with `tix sync source set NAME --mapping-file FILE` and store the
credentials with `--token-stdin` or `--user` plus `--password-stdin`, then
`tix sync source ls` must show nothing missing before
`tix sync run ID --dry-run`. Details in
[reference/setup.md](setup.md). A one-off CSV or JSON export can go
through a `generic` source, whose file has to be on the server too; when the
build has a project import (`tix project --help` lists it), that is the
simpler route for such a file.

## Know which store you are writing to

```sh
tix whoami                 # server URL or local database path, tenant, user, token
tix status                 # the same lines, then what the installation holds
tix doctor                 # whether the target is sound, before you trust it
tix config show -v         # what resolved, and why
```

A command with no `--db` and no configured server resolves to the
zero-configuration store at `$XDG_DATA_HOME/tix/tix.db`, **which is somebody's
real work** once it exists (before that, the command refuses with exit `6`).
The absence of the flag is the bug. For anything experimental, pass `--db` at
a scratch path, and prefer a fresh tenant over reusing `default`.

Targets, contexts, tokens and scopes are in
[reference/setup.md](setup.md).
