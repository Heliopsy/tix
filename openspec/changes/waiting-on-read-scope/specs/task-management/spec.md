## ADDED Requirements

### Requirement: A task names only the dependencies its reader may read

A task the service returns SHALL list in `waiting_on` and `depends_on` only the tasks the caller may read. It SHALL still be reported as blocked, selected by the blocked filter and counted in the blocked tally when an open dependency the caller may not read holds it, without naming that dependency. A task export SHALL leave out references to tasks the caller may not read.

#### Scenario: A pinned token reads a task waiting across projects

- **GIVEN** fin-2 waits on the open tasks fin-1 and secret-1
- **WHEN** a token pinned to fin reads, lists, searches or exports fin-2
- **THEN** `waiting_on` and `depends_on` name only fin-1, and `blocked` is true

#### Scenario: Only unreadable dependencies are open

- **GIVEN** fin-2 waits only on the open task secret-1
- **WHEN** a token pinned to fin reads fin-2
- **THEN** `blocked` is true and `waiting_on` and `depends_on` are empty

#### Scenario: An unpinned caller sees every dependency

- **WHEN** a caller who may read every project reads fin-2
- **THEN** `waiting_on` names fin-1 and secret-1
