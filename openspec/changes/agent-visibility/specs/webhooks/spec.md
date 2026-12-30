## ADDED Requirements

### Requirement: An agent's endpoint follows its mode

An endpoint whose owner is an agent with a visibility mode SHALL be queued only the task events that mode
admits.

#### Scenario: An assigned agent's endpoint

- **WHEN** an agent under `assigned` owns an endpoint and a task not assigned to it changes
- **THEN** no delivery is queued for the endpoint
