## ADDED Requirements

### Requirement: Audit entries keep their task's level

An audit entry about a task, its comments or its artifacts SHALL keep the level of that task, written with the
entry and rewritten when the task's level changes. A reader SHALL NOT read, fold, facet or filter by an entry
above their ceiling.

#### Scenario: Raising a task hides its history

- **WHEN** a `public` task is raised to `confidential`
- **THEN** a viewer's audit listing no longer holds any entry about it
