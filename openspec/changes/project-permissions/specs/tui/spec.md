## ADDED Requirements

### Requirement: The terminal manages project access

The terminal's projects view SHALL leave out projects hidden from the reader and SHALL open, for the selected project, its access: the restriction and the grants, with keys to set a grant, remove one and toggle the restriction, offered only to a reader who may manage the project.

#### Scenario: Granting from the terminal

- **WHEN** a manager opens access on ops in the projects view and grants bob viewer
- **THEN** the access list names bob with role viewer
