## ADDED Requirements

### Requirement: A transition that requires done dependencies refuses a task that still waits

A move across a transition that sets `requires_dependencies_done` SHALL be refused as a failed
precondition while the task depends on a task that is neither finished nor deleted, and nothing SHALL
be written. The same move across a transition without the rule SHALL behave as before.

#### Scenario: Refused with the rule

- **GIVEN** the `doing` to `done` transition requires done dependencies
- **AND** default-3, in doing, depends on default-2 in todo and default-5 in doing
- **WHEN** default-3 is moved to done
- **THEN** the move is refused with exit code 6 and
  `cannot move default-3 to "done": it still waits on default-2 (todo), default-5 (doing)`
- **AND** default-3 is still in doing

#### Scenario: Allowed without the rule

- **GIVEN** no transition requires done dependencies
- **WHEN** a task with an open dependency is moved to done
- **THEN** the move succeeds and answers `open_dependencies`

#### Scenario: Finished and deleted dependencies do not block

- **GIVEN** the transition to done requires done dependencies and the task depends only on a done task
  and a task in the trash
- **WHEN** the task is moved to done
- **THEN** the move succeeds

### Requirement: The refusal names only what the caller may read

The refusal SHALL name at most five open dependencies by reference and status, then count the rest.
An open dependency the caller may not read SHALL still block the move, and SHALL be counted as a task
the caller cannot see, never named.

#### Scenario: A dependency the caller cannot read

- **GIVEN** the transition to done requires done dependencies and default-3 depends on an open task in
  a project the caller cannot read
- **WHEN** the caller moves default-3 to done
- **THEN** the move is refused with `it still waits on 1 task you cannot see`, and the refusal holds
  neither the reference nor the title of that task

### Requirement: Every way of moving a task honours the rule

The rule SHALL be checked by every write that changes a task's status: a single move, each hop of a
route and its dry run, a bulk move, the web, the TUI, HTTP and MCP, a release naming a final status,
and CalDAV write-back. A bulk move SHALL report the refusal as that task's failed outcome and still move
the others. A dry run SHALL report the same refusal. CalDAV SHALL answer 403 with the sentence.

#### Scenario: Bulk move

- **GIVEN** the transition to done requires done dependencies, default-3 waits on open work and
  default-4 waits on nothing
- **WHEN** both are bulk moved to done
- **THEN** default-4 is moved and default-3's outcome is failed with the refusal

#### Scenario: Dry run

- **WHEN** a dry run moves a task that still waits across a transition requiring done dependencies
- **THEN** the dry run is refused with the same sentence

#### Scenario: The browser

- **WHEN** a task that still waits is moved across the rule from its screen
- **THEN** the page shows the refusal as an error and the task does not move

## MODIFIED Requirements

### Requirement: Finishing a task with open dependencies says which are open

A transition into a state that completes work SHALL succeed while the task depends on tasks that are
neither finished nor deleted, unless that transition requires done dependencies, and SHALL answer the
task with `open_dependencies`, the reference, title and status of each such task the caller may read.
The field SHALL be additive and set on no other answer.

#### Scenario: Done with an open dependency

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** default-3 is moved to done
- **THEN** the move succeeds and the task answered carries `open_dependencies` naming default-2, its
  title and status todo

#### Scenario: Finished and deleted dependencies do not count

- **GIVEN** default-3 depends on default-1, which is done, and on default-2, which is in the trash
- **WHEN** default-3 is moved to done
- **THEN** the task answered carries no `open_dependencies`

#### Scenario: A dry run reports the same list

- **WHEN** a dry run moves a task with an open dependency to done
- **THEN** the task answered carries the same `open_dependencies` and nothing is written
