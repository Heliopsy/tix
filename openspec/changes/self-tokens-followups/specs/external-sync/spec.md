## ADDED Requirements

### Requirement: An import never matches a person's agent

An agent with an owner SHALL never be matched to an imported assignee by handle, email or name, and SHALL never be taken for a placeholder. Only a person-kind actor without an account whose handle starts `ext-` SHALL be taken for a placeholder. An agent nobody owns SHALL still match by handle.

#### Scenario: A member's agent named like an assignee

- **GIVEN** a member's agent with the handle `robo`
- **WHEN** an import meets the assignee `robo`
- **THEN** the task is not assigned to the agent

#### Scenario: A member's agent under the prefix

- **GIVEN** a member's agent with the handle `ext-nobody-known`, from before the prefix was reserved
- **WHEN** an import under the placeholder policy meets the unknown assignee `Nobody Known`
- **THEN** the task is not assigned to the agent
