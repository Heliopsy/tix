## ADDED Requirements

### Requirement: A task names only the parent, copy source and successor its reader may read

A task the service returns SHALL leave `parent_id`, `copied_from_id` and `recurrence_next_id` empty when the task named is in a project the caller may not read, as it does for a task without one. A caller who may read every project SHALL see them unchanged.

#### Scenario: A pinned token reads tasks naming another project's tasks

- **GIVEN** fin-1 is a subtask of secret-1, fin-2 is a linked copy of secret-2, and the successor of the finished repeating task fin-3 was moved to secret
- **WHEN** a token pinned to fin reads, lists or updates them
- **THEN** `parent_id`, `copied_from_id` and `recurrence_next_id` are absent

#### Scenario: A readable parent stays named

- **GIVEN** fin-5 is a subtask of fin-4
- **WHEN** a token pinned to fin reads fin-5
- **THEN** `parent_id` is fin-4's ID

### Requirement: A task tree holds only the subtasks its reader may read

A task tree SHALL leave out a subtask in a project the caller may not read, together with every task under it.

#### Scenario: A pinned token reads a tree through another project

- **GIVEN** fin-6 has the subtask secret-3, which has the subtask fin-7
- **WHEN** a token pinned to fin reads the tree of fin-6
- **THEN** the tree holds fin-6 alone
