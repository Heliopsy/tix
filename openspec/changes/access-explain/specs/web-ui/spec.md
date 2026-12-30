## ADDED Requirements

### Requirement: Why can they see this?

The browser SHALL draw an access explanation at `/access/explain` from the subject, target and action in its
address, with the verdict, the refusing factor and what would change it, and every factor in order. A task's
screen SHALL link to it for a manager of the task's project or a tenant admin, and an actor's screen for a
tenant admin, a project manager or the agent's owner.

#### Scenario: An admin asks about a member

- **WHEN** a tenant admin opens the explanation of a member updating a task
- **THEN** the screen shows the verdict and the factors, with a way back to the task

#### Scenario: A member is not offered it

- **WHEN** a member who manages no project opens a task or a colleague's screen
- **THEN** neither offers the explanation
