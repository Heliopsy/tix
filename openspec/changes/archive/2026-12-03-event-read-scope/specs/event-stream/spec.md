## ADDED Requirements

### Requirement: A delivered event names only tasks its subscriber may see

For a subscriber confined to one project, every event transport SHALL remove from an event's payload the fields that name a task outside that project: the dependency of `dependency.added` and of a removed dependency, the destination `ref` and `project` of a move, and `copied_from` of a copy and of a copied comment. The event SHALL still be delivered. Stored events and audit entries SHALL be unchanged.

#### Scenario: A pinned token watches a dependency added across projects

- **GIVEN** a token pinned to fin subscribes to events
- **WHEN** fin-2 is made to depend on secret-1
- **THEN** it receives `dependency.added` for fin-2 whose payload does not name secret-1

#### Scenario: The same dependency inside the project

- **WHEN** fin-2 is made to depend on fin-1
- **THEN** the pinned subscriber receives `dependency.added` with `depends_on: fin-1`

#### Scenario: An unconfined subscriber

- **WHEN** a subscriber who reads every project receives the event for fin-2 depending on secret-1
- **THEN** its payload names secret-1
