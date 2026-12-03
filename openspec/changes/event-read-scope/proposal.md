# Name only readable tasks in delivered events

## Why

A task read over the API names only the dependencies its caller may read. The event stream did
not: a subscriber confined to one project (a project-pinned token) received `dependency.added` and
the `task.updated` of a removed dependency for a task in its project, each carrying the reference
of the task at the far end, even when that task sits in a project the token cannot read. The same
held for a task copied in from such a project (`copied_from` on `task.created` and on each copied
comment's `comment.added`) and for a task moved out to one (`ref` and `project` on the `task.updated`
its old project receives).

## What changes

- Every event transport (poll, direct subscription, WebSocket replay and live fan-out) removes,
  for a subscriber confined to one project, the payload fields naming a task outside that project.
- The event itself is still delivered, so the history of the task the subscriber can read still
  says a dependency was added or removed, a copy was made or the task left.
- What is stored is unchanged: the outbox row and the audit entry stay complete, and a subscriber
  who reads every project sees exactly what it saw before.
