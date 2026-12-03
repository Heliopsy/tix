## ADDED Requirements

### Requirement: A transition may require the task's dependencies to be done

A transition MAY declare `requires_dependencies_done`. The field SHALL be optional, default to false,
be omitted when false, and survive a workflow being put, read, exported and imported unchanged. It
SHALL be allowed on any transition, whatever the state it leads to.

#### Scenario: The rule round-trips

- **GIVEN** a workflow document whose `doing` to `done` transition sets `requires_dependencies_done: true`
- **WHEN** it is put and read back
- **THEN** the transition still carries `requires_dependencies_done: true` and the others do not carry it
