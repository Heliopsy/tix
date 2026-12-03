## ADDED Requirements

### Requirement: A pinned token is told another project's task is not found

A reference from a project-pinned token to a task in another project SHALL be answered as not found, the same as a reference that names no task, and the answer SHALL NOT name the other project.

#### Scenario: Reading another project's task

- **GIVEN** a token pinned to fin
- **WHEN** it reads secret-1, which exists, and secret-999, which does not
- **THEN** both answers are not found

### Requirement: A pinned token's statistics cover its own project

Statistics read by a project-pinned token SHALL cover its project when no project is named, and SHALL be refused for any other project.

#### Scenario: Stats with no project named

- **GIVEN** a token pinned to fin
- **WHEN** it reads statistics without naming a project
- **THEN** they cover fin alone and list no task of another project

### Requirement: A pinned token lists only its project's tags

The tag list for a project-pinned token SHALL hold only the tags scoped to its project or carried by one of its project's tasks.

#### Scenario: A tag used only elsewhere

- **GIVEN** the tag secret-only is carried only by a task in project secret
- **WHEN** a token pinned to fin lists tags
- **THEN** secret-only is not listed

### Requirement: A pinned token's sweep and wake stay in its project

Clearing expired leases and waking due snoozes as a project-pinned token SHALL touch only tasks in its project.

#### Scenario: Expired leases in two projects

- **GIVEN** expired leases on a task in fin and a task in secret
- **WHEN** a token pinned to fin sweeps leases
- **THEN** only the fin task's lease is cleared
