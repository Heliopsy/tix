## ADDED Requirements

### Requirement: Finishing a task with open dependencies says which are open

A transition into a state that completes work SHALL succeed while the task depends on tasks that are
neither finished nor deleted, and SHALL answer the task with `open_dependencies`, the reference, title
and status of each such task the caller may read. The field SHALL be additive and set on no other answer.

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

### Requirement: A cancelled task never warns about its dependencies

A transition into a cancelled state SHALL NOT set `open_dependencies`, whatever the task depends on.
Neither SHALL an import that sets a task's status directly.

#### Scenario: Cancelled with an open dependency

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** default-3 is moved to cancelled
- **THEN** the task answered carries no `open_dependencies`

### Requirement: A bulk move reports open dependencies per task

A bulk move SHALL report, on the outcome of each task it moved into a state that completes work,
the same `open_dependencies` the single move answers.

#### Scenario: One of two tasks still waits

- **GIVEN** default-3 depends on the open default-2, and default-4 depends on nothing
- **WHEN** default-3 and default-4 are bulk moved to done
- **THEN** both are applied, the outcome of default-3 names default-2, and the outcome of default-4
  carries no `open_dependencies`

### Requirement: Every surface shows the open dependencies as a notice

The command line SHALL print `REF is STATUS but still waits on DEP (DEP-STATUS)` on stderr, once per
task, unless `--quiet` is set, exit 0, and carry the list in structured output. The browser SHALL add
the sentence, translated, to the toast. References are named, never identifiers.

#### Scenario: The command line

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** `tix task mv default-3 done` runs
- **THEN** it exits 0 and stderr holds `default-3 is done but still waits on default-2 (todo)`
- **AND** with `--quiet` stderr holds nothing, and with `-o json` the outcome carries the list

#### Scenario: The browser

- **WHEN** a task with an open dependency is moved to done from its screen or the board
- **THEN** the toast says the task is done but still waits on the open dependency, in the reader's
  language
