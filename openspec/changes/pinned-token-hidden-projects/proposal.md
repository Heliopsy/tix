# Answer a pinned token about another project as if it did not exist

## Why

A project-pinned token was told a task in another project is not found, but a project was still
refused as forbidden with its identifier in the answer, while a project that does not exist was not
found. The `project:` and `parent:` filters had the same split: a reference to another project, or
to a task in one, listed nothing, where a reference to nothing failed. Both are existence oracles
across the pin, and the forbidden answer named the hidden project's identifier.

A root-only listing (`root_only`, `is:root`) also kept out a task whose parent sits in a project
the reader cannot see, although that task's `parent_id` already reads as empty to the same reader.
The task vanished from both the root listing and every subtree the reader can open.

## What changes

- A project reference from a pinned token to another project answers not found, the same as a
  reference that names no project, on every surface that takes one: reading, changing, archiving,
  deleting and starring a project, its fields and icon, creating or moving a task there, and the
  `project:` filter.
- The `parent:` filter answers not found for a parent in another project, as setting a parent does.
- A root-only listing counts a task whose parent the reader cannot read as a root, consistent with
  its empty `parent_id`. A reader of every project sees exactly what it saw before.
- Unchanged by design: `blocked` and the blocked filter still count an open dependency the reader
  cannot read, without naming it (the requirement "A task names only the dependencies its reader
  may read").
