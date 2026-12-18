## ADDED Requirements

### Requirement: The audit route takes the activity expression

`GET /api/v1/audit` SHALL accept `filter` holding the activity expression, repeatable `subject_type`,
`project` and `task`, a handle or `me` in `actor_id`, and `display=true`. An unreadable expression or an
unknown kind SHALL be a 400, and a reference naming nothing visible a 404.

#### Scenario: Excluding comments from a task's history

- **WHEN** a client requests `/api/v1/audit?task=infra-5&filter=-kind:comment`
- **THEN** the task's own entries are returned and its comments' are not

### Requirement: The audit facets route

`GET /api/v1/audit/facets` SHALL return the kinds, channels, surfaces, token names and actors a client
can offer when filtering the audit log, under the `audit:read` scope.

#### Scenario: A client builds its kind picker

- **WHEN** a client requests the facets
- **THEN** every kind comes back with its type, label, noun and actions
