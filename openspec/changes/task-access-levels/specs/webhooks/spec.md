## ADDED Requirements

### Requirement: An endpoint is sent what its creator sees

An endpoint SHALL record who registered it, and an event about a task SHALL be queued for it only when that
person may see the task. An endpoint registered before the record SHALL keep receiving every event.

#### Scenario: A member's endpoint

- **WHEN** an endpoint registered by a member is active and a `restricted` task changes
- **THEN** no delivery is queued for that endpoint
