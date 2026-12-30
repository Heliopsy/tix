## ADDED Requirements

### Requirement: Visibility on the agent and token screens

While the `agent-visibility` flag is on the agent screen SHALL show the agent's mode and offer its owner and
tenant admins a Visibility dialog, and the New agent dialog and the token form SHALL offer a mode. With the
flag off none of it SHALL be drawn.

#### Scenario: Flag off

- **WHEN** the flag is off and an admin opens an agent's screen
- **THEN** no visibility mode or dialog is drawn
