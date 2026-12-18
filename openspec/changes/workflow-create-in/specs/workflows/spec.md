## ADDED Requirements

### Requirement: A workflow may list the states a new task may start in

A workflow definition MAY carry `create_in`, a list of state keys. Absent or empty SHALL allow a new
task to start in any state. When set, every key SHALL be a state the workflow defines, none SHALL
repeat, and the list SHALL include the initial state; `workflow put` SHALL refuse anything else as
invalid, listing the workflow's states. The field SHALL survive put, get, export and import unchanged.

#### Scenario: An unknown state is refused

- **GIVEN** a workflow with states triage, todo, doing and done
- **WHEN** it is put with `create_in: [todo, ready]`
- **THEN** the put is refused as invalid and the message lists triage, todo, doing, done

#### Scenario: The initial state is required

- **GIVEN** a workflow whose initial state is todo
- **WHEN** it is put with `create_in: [triage]`
- **THEN** the put is refused as invalid naming the initial state

#### Scenario: The list round-trips

- **WHEN** a workflow is put with `create_in: [todo, review]` and read back
- **THEN** it carries `create_in: [todo, review]`

### Requirement: Every surface that shows a workflow shows the list

`tix workflow get` and `ls` SHALL show a CREATE IN column, `any` when the list is unset. The browser's
workflow editor SHALL show and edit the list, keeping the stored list when a post leaves the field
out. The TUI's project view SHALL list the states as `new tasks in` when the list is set.

#### Scenario: The editor saves an emptied list as unset

- **GIVEN** a workflow with `create_in: [todo]`
- **WHEN** the editor is saved with the field empty
- **THEN** the workflow carries no `create_in`
