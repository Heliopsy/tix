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
