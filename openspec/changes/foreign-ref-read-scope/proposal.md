# Name only readable tasks as a task's parent, copy source and successor

## Why

After the dependency fields were scoped to what the caller may read, three more fields on a task still
named another task with no read check: `parent_id`, `copied_from_id` and `recurrence_next_id`. A parent
may sit in another project, a linked copy may come from one, and a recurrence successor may be moved to
one. A caller confined to one project (a project-pinned token) who read the task was told the other
task's ID. The task tree went further: it walked into subtasks in other projects and returned them whole.

## What changes

- Every task the service returns leaves `parent_id`, `copied_from_id` and `recurrence_next_id` empty when
  the task they name is in a project the caller may not read, as if the task had none. No flag marks the
  omission.
- The task tree leaves out a subtask the caller may not read, and everything under it.
- A caller who reads every project of its tenant sees exactly what it saw before.
