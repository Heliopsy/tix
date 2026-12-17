## ADDED Requirements

### Requirement: Events of a hidden project are withheld

Every event transport SHALL withhold the events of a project hidden from the subscriber and SHALL remove from a delivered event the payload fields naming a task in such a project.

#### Scenario: Subscribed while a restricted project changes

- **GIVEN** bob subscribes and secret is hidden from him
- **WHEN** a task is created in secret and another in ops
- **THEN** bob receives the ops event alone

### Requirement: A change of access reaches live streams

A WebSocket stream SHALL re-check its credential before writing the first event after a project.access_changed event in its tenant, and SHALL close with a policy violation when what it may see changed. A direct subscription SHALL re-read what its subscriber may see on that event.

#### Scenario: A grant removed while connected

- **GIVEN** bob streams events through his grant on the restricted project ops
- **WHEN** the grant is removed and a task is then created in ops
- **THEN** the task's event is not written and the stream is closed
