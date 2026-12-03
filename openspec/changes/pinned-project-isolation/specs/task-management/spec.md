## ADDED Requirements

### Requirement: A parent is a task the caller may update

Setting a task's parent, on create or update, SHALL require that the caller may update the parent task. A project-pinned token naming a task in another project SHALL be told it is not found.

#### Scenario: A pinned token reparents under another project

- **GIVEN** a token pinned to fin
- **WHEN** it sets fin-1's parent to secret-1
- **THEN** the update is refused as not found and fin-1 keeps no parent

### Requirement: Only a comment's author rewrites it

Editing a comment SHALL be allowed only to its author. Deleting a comment SHALL be allowed to its author and to a tenant admin who is not pinned to a project. The web view SHALL offer each control only to who may use it.

#### Scenario: A member edits an admin's comment

- **GIVEN** an admin's comment "Approved for release"
- **WHEN** a member edits or deletes it
- **THEN** both are refused as forbidden and the comment is unchanged

#### Scenario: An admin removes a member's comment

- **WHEN** a tenant admin deletes a member's comment
- **THEN** it is deleted, while editing it is refused
