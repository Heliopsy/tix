# Design

The check joins the dependency check in `present`, the one place every returned task passes through
after the transaction, so audit entries and events keep the whole task. The parent, copy source and
successor IDs go into the same batched `TaskHomes` read as the dependencies, so the cost is unchanged:
nothing for a caller who reads every project (`Policy.ReadsEveryProject`), otherwise one read per answer
and one policy check per distinct project.

A hidden parent is omitted rather than flagged (`parent_hidden`). Every client already handles a task
without a parent, which is how it shows: as a top-level task. A flag would tell the caller that a task
it cannot see exists, and no client needs it to draw the task. A hidden successor reads the same way as
a repeating task not yet finished; the successor is still there and the task still never spawns twice.

The tree is pruned rather than flattened: the tasks under a hidden subtask are reached only through it,
and returning them would put tasks with an empty `parent_id` under the root. The pruning reads the rows
the walk already has, so it costs only the per-project policy checks.

The task export already leaves the `parent` cell empty for an unreadable parent. A snapshot export is
not open to a pinned token. Bulk outcomes (`copy_ref`, `moved_ref`) name only tasks in projects the
caller could create in, and `open_dependencies` was scoped with the dependency change.
