## ADDED Requirements

### Requirement: The actor screen renames

The actor screen SHALL offer a reader holding `user:admin`, not pinned to a project, a Rename action opening a dialog with the new handle, on any actor but tix's own. A refused handle SHALL come back in the dialog with its reason. Other readers SHALL not be offered it.

#### Scenario: An admin renames an agent

- **WHEN** an admin submits a free handle in the Rename dialog of an agent's screen
- **THEN** the screen opens again headed by the new handle

#### Scenario: A member is not offered it

- **WHEN** a member opens an agent's screen
- **THEN** no Rename form is drawn
