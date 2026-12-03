# Name only readable dependencies on a task

## Why

A task's `waiting_on` and `depends_on` were filled from every dependency edge, with no read check.
A caller confined to one project (a project-pinned token) who read a task there that depends on a
task in another project was told that task's reference and ID, while `tix dep ls`, the dependency
graph and the refusal of a move under `requires_dependencies_done` already leave such tasks out or
only count them.

## What changes

- Every task the service returns (get, list and search, tree, create, update, move, route, restore,
  copy, check, snooze, template use, claim, renew and force reclaim) drops from `waiting_on` and
  `depends_on` the tasks the caller may not read.
- `blocked` is unchanged: a task waiting on an open task the caller cannot read is still blocked, is
  still selected by `is:waiting-on`, and still counts in the tally, but names nothing it waits on.
  That says no more than the refusal under `requires_dependencies_done` does.
- A task export leaves the `depends_on` and `parent` cells empty for tasks the caller may not read.
- A caller who reads every project of its tenant sees exactly what it saw before.
