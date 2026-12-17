## ADDED Requirements

### Requirement: Agents are created and transferred over HTTP

`POST /api/v1/actors` SHALL create an agent from a handle and an optional display name, answering `201` and the agent with its owner. `PUT /api/v1/actors/{id}/owner` SHALL set or, with an empty owner, clear an agent's owner, answering `200` and the agent.

#### Scenario: A member creates an agent

- **WHEN** a member posts `{"handle": "ci-bot"}` to `/api/v1/actors`
- **THEN** the answer is `201` with `kind` `agent` and `owner_id` the member's actor

#### Scenario: A member cannot transfer

- **WHEN** a member puts an owner on an agent
- **THEN** the answer is `403`

### Requirement: Token routes answer non-admins without disclosing others

The token routes SHALL serve a caller without `token:admin` on the self-service rules: `201` for a token they may mint, `200` listing their own tokens or an owned agent's, `403` for another actor's listing, and `404` for revoking or rotating a token that is not theirs or their agent's.

#### Scenario: Revoking a stranger's token

- **WHEN** a member sends `DELETE /api/v1/tokens/{id}` for another member's token
- **THEN** the answer is `404`
