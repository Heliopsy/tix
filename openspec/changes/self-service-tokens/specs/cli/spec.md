## ADDED Requirements

### Requirement: The command line creates and transfers agents

`tix actor create HANDLE` SHALL create an agent owned by the caller, taking `--display-name`. `tix actor transfer HANDLE` SHALL take `--owner PERSON` or `--none` and set or clear the agent's owner. Both SHALL print the agent, honour `-o json`, and exit `5` when refused.

#### Scenario: Creating an agent as JSON

- **WHEN** a member runs `tix actor create ci-bot -o json`
- **THEN** the output is the agent with `kind` `agent` and `owner_id` the member's actor

#### Scenario: Transfer needs one target

- **WHEN** an admin runs `tix actor transfer ci-bot` with neither `--owner` nor `--none`
- **THEN** it exits `2` naming the two flags

### Requirement: Token commands serve people without token:admin

`tix token create`, `tix token ls`, `tix token rm` and `tix token rotate` SHALL work for a person without `token:admin` on their own tokens and, with `--actor`, on an agent they own. `tix pair --actor` SHALL pair an agent the caller owns.

#### Scenario: A member mints for their agent

- **GIVEN** the member alice owns `ci-bot`
- **WHEN** alice runs `tix token create runner --actor ci-bot --scope task:read`
- **THEN** the token is printed once and acts as `ci-bot`

## MODIFIED Requirements

### Requirement: A tenant login stores an API token

`tix login --tenant KEY` against a server SHALL exchange the session for an API token of the person's actor in that tenant, carrying the person's role's scopes (`*` for an admin) and `account:read`, SHALL end the session, and SHALL write the token to the context. When the person may not mint a token there, it SHALL write nothing and say how to add a token instead.

#### Scenario: Member without token authority

- **WHEN** a person whose role in `test` may not mint tokens runs `tix login --tenant test`
- **THEN** the command is refused, the sign-in session is ended and the configuration is unchanged

#### Scenario: A viewer signs in to a tenant

- **WHEN** a viewer of `test` runs `tix login --tenant test`
- **THEN** the context holds a token of theirs carrying the viewer scopes and `account:read`, and not `*`
