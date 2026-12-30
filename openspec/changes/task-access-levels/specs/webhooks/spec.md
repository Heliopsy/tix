## ADDED Requirements

### Requirement: An endpoint is sent what its owner sees

An endpoint SHALL record its owner, the actor who registered it or one a tenant admin assigned, and an event
about a task SHALL be queued for it only when the owner may see the task. Updating an endpoint SHALL keep its
owner unless a new one is named.

#### Scenario: A member's endpoint

- **WHEN** an endpoint registered by a member is active and a `restricted` task changes
- **THEN** no delivery is queued for that endpoint

#### Scenario: Assigning an owner

- **WHEN** a tenant admin updates an endpoint naming a member as its owner
- **THEN** the endpoint is sent the task events that member may see

### Requirement: An endpoint without an owner is held to public

While `task-access-levels` is on, an endpoint with no recorded owner, registered before owners were recorded,
SHALL be queued events about `public` tasks only, and SHALL be listed with ceiling `public`. While the flag is off
it SHALL keep receiving every event.

#### Scenario: An old endpoint

- **WHEN** levels are on and an `internal` task changes
- **THEN** no delivery is queued for an endpoint with no owner, and one is queued once it has an owner who reads `internal`
