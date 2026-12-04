## ADDED Requirements

### Requirement: A pinned token is told another project is not found

A project reference from a project-pinned token to another project SHALL be answered as not found, the same as a reference that names no project, wherever a project is named: reading or changing a project, its fields or icon, creating or moving a task into it, and the `project:` filter. The answer SHALL NOT carry the other project's identifier.

#### Scenario: Reading another project

- **GIVEN** a token pinned to fin
- **WHEN** it reads project secret, which exists, and project nosuch, which does not
- **THEN** both answers are not found and neither names a project identifier

#### Scenario: Filtering by another project

- **GIVEN** a token pinned to fin
- **WHEN** it lists tasks with `project:secret` and with `project:nosuch`
- **THEN** both listings fail as not found

### Requirement: A pinned token's parent filter does not reach another project

The `parent:` filter from a project-pinned token naming a task in another project SHALL be answered as not found, the same as a parent reference that names no task.

#### Scenario: A parent in another project

- **GIVEN** a token pinned to fin
- **WHEN** it lists tasks with `parent:secret-1`, which exists, and `parent:secret-999`, which does not
- **THEN** both listings fail as not found

### Requirement: A task under a hidden parent is a root to its reader

A root-only listing SHALL include a task whose parent the caller may not read, as it includes a task with no parent, because that task's parent reads as empty to the same caller. A caller who reads every project SHALL see only tasks with no parent.

#### Scenario: A subtask whose parent sits in another project

- **GIVEN** fin-3 is a subtask of secret-1
- **WHEN** a token pinned to fin lists root tasks
- **THEN** fin-3 is listed and its `parent_id` is empty

#### Scenario: An unpinned reader

- **GIVEN** fin-3 is a subtask of secret-1
- **WHEN** an admin who reads every project lists root tasks
- **THEN** fin-3 is not listed
