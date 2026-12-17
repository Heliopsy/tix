## ADDED Requirements

### Requirement: Project settings manage people and access

The project settings screen SHALL draw a People and access section, to a reader who may manage the project, with the project's restriction as a toggle, its grants with each subject's role, a form to set a grant by handle or group:NAME and role, and a remove button per grant that confirms first. Each change SHALL work without scripting.

#### Scenario: Restricting from the settings screen

- **WHEN** a manager turns Restricted on and saves
- **THEN** the section shows the project as restricted and a viewer without a grant no longer sees it in the sidebar

### Requirement: Affordances follow the project role

The web interface SHALL offer creating, editing and deleting a project's tasks and changing the project from what the reader's role in that project allows, not from the tenant role alone.

#### Scenario: A viewer granted member

- **GIVEN** a tenant viewer holds member on ops
- **WHEN** she opens ops' board
- **THEN** the New task button is drawn
