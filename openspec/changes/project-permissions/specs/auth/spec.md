## ADDED Requirements

### Requirement: The policy decides with project grants

The authorization policy SHALL decide every action a project grant can decide, given the project, by the scopes the actor holds in that project when a grant or a restriction decides it, and by its tenant scopes otherwise. Asked before the project is known, such an action SHALL pass when the actor holds the scope in some project, and the service SHALL ask again with the project.

#### Scenario: A tenant viewer with one grant starts a task

- **GIVEN** ada's tenant role is viewer and she holds member on ops
- **WHEN** she claims the next task without naming a project
- **THEN** only a task of ops can be claimed
