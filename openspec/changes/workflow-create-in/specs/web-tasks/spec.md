## ADDED Requirements

### Requirement: Adds offered in the browser follow create_in

A board column or status group's add field SHALL be offered only for projects whose workflow starts
new tasks in that state. The quick-add box SHALL complete `status:` with only the states the line's
project, or the box's, starts new tasks in, and its preview SHALL mark a status chip the project
refuses, naming the allowed states.

#### Scenario: A column without an add

- **GIVEN** a project whose workflow sets `create_in: [todo]`
- **WHEN** its board is drawn
- **THEN** the todo column's menu offers an add field and the doing column's does not

#### Scenario: The preview flags a refused status

- **WHEN** the quick-add line `Ship it status:done` is previewed for that project
- **THEN** the status chip is marked and says new tasks start in todo
