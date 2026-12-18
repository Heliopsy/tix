## ADDED Requirements

### Requirement: Creating a task honours the workflow's create_in

Creating a task with a status its project's workflow does not list in `create_in` SHALL be refused as
invalid (exit 2) on field `status`, creating nothing. The message SHALL name the allowed states and
suggest `tix task mv REF STATE --hops`, and `details.create_in` SHALL list them. This SHALL hold for
every create path: CLI, quick add, HTTP, MCP, web, TUI and CalDAV.

#### Scenario: Straight to done is refused

- **GIVEN** a project whose workflow sets `create_in: [todo, doing]`
- **WHEN** `tix task add "shipped" --status done` runs
- **THEN** it exits 2 naming todo, doing and `tix task mv REF done --hops`, and no task exists

#### Scenario: A workflow without the list is unchanged

- **GIVEN** a project whose workflow has no `create_in`
- **WHEN** a task is created with status done
- **THEN** it is created in done

### Requirement: Existing work keeps its state

Moving a task to another project, snapshot and bundle import, task import and sync SHALL NOT be
bound by `create_in`, since they carry work that already reached its state. A copy with
`keep_status` SHALL keep the source's state only where the target workflow starts tasks in it, and
start in the initial state otherwise.

#### Scenario: A finished task moves into a strict project

- **GIVEN** a done task in a project without `create_in`
- **WHEN** it is moved to a project whose workflow sets `create_in: [todo, doing]`
- **THEN** it stays done

#### Scenario: A copy falls back to the initial state

- **WHEN** a done task is copied with `keep_status` into that project
- **THEN** the copy starts in todo
