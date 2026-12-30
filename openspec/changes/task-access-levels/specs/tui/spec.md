## ADDED Requirements

### Requirement: Levels in the terminal

While `task-access-levels` is on, the terminal interface SHALL name a task's level in the detail view, note
`confidential` and `restricted` on cards, and SHALL offer a level picker on `i` to a reader who may change
levels. With the flag off the picker SHALL be refused and no level drawn.

#### Scenario: Picking a level

- **WHEN** a manager presses `i` on a task and picks `confidential`
- **THEN** the task's level is set through `SetTaskLevel`
