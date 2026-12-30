## ADDED Requirements

### Requirement: Levels on the screens

While `task-access-levels` is on, the browser SHALL draw a badge with the level on a task above `public` in
lists and boards, an Access level row on a task's screen with a picker for a reader who may change it offering
levels up to their ceiling, and ceiling fields on project grants, role defaults, members, tokens, SCIM
mappings and SSO mappings. While it is off none of them SHALL be drawn.

#### Scenario: The picker

- **WHEN** levels are on and a tenant admin opens a task
- **THEN** the task screen offers every level and saving one changes the task's level

#### Scenario: Off

- **WHEN** levels are off
- **THEN** no task screen, listing or admin screen draws a level or a ceiling

### Requirement: Webhook owners on the screen

While levels are on, the webhook screen SHALL name each endpoint's owner, let an admin set one, and mark an
endpoint without one as sent events about public tasks only.

#### Scenario: An endpoint with an owner

- **WHEN** an admin registers an endpoint
- **THEN** its row names them as owner and offers to set another
