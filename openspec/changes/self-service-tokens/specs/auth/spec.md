## ADDED Requirements

### Requirement: A person manages their own tokens without token:admin

Any person signed in to a tenant, whatever their role and however they signed in, SHALL be allowed to create, list, rotate and revoke the API tokens that act as themselves without `token:admin`. The scopes of a token they mint SHALL be refused unless the caller holds each of them, by the same rules as before.

#### Scenario: A viewer mints a read token for themselves

- **GIVEN** a viewer signed in to the browser
- **WHEN** they create a token carrying `task:read`
- **THEN** the token is issued, acts as the viewer and is listed among their tokens

#### Scenario: A viewer cannot mint a write token

- **GIVEN** a viewer
- **WHEN** they create a token carrying `task:write`
- **THEN** it is refused as permission denied naming `task:write`

#### Scenario: A single sign-on member mints a token

- **GIVEN** a member signed in through a single sign-on provider
- **WHEN** they create a token carrying `task:read` and `task:write`
- **THEN** the token is issued and acts as the member

### Requirement: Self-service needs a credential that speaks for the person

Managing your own tokens without `token:admin` SHALL need a session, or an API token that names `account:read` and is not pinned to a project. Any other token SHALL be refused, except that a token's own actor may still rotate it.

#### Scenario: A person's star token cannot mint a sibling

- **GIVEN** a member's token carrying `*` and not `account:read`
- **WHEN** it creates another token for the member
- **THEN** it is refused as permission denied

#### Scenario: The login token can

- **GIVEN** the token `tix login` stored for a member, carrying `*` and `account:read`
- **WHEN** it creates a token carrying `task:read`
- **THEN** the token is issued

### Requirement: A pinned token needs the project to be visible to its issuer

A token pinned to a project SHALL be refused unless the caller holds `project:read` in that project once grants and restrictions are applied, and a project hidden from the caller SHALL be answered as not found.

#### Scenario: A restricted project the member cannot see

- **GIVEN** a restricted project OPS that grants nothing to the member bob
- **WHEN** bob creates a token pinned to OPS
- **THEN** it is refused as not found

### Requirement: A token never outlives its person's rights

A token acting as a person SHALL hold at use time no more than the person's current tenant role and project grants allow, and SHALL stop working when the person is disabled or leaves the tenant.

#### Scenario: Demoting the person narrows their token

- **GIVEN** a member's own token carrying `task:write`
- **WHEN** the member is made a viewer and the token creates a task
- **THEN** it is refused as permission denied

#### Scenario: A project grant narrows their token

- **GIVEN** a member's own token carrying `task:write` and a grant making the member a viewer of OPS
- **WHEN** the token creates a task in OPS
- **THEN** it is refused as permission denied

### Requirement: Agents have an owner

An agent SHALL record the person who owns it. A member or admin who speaks for themselves SHALL be allowed to create an agent, which they then own; a viewer SHALL be refused. An agent created by a caller that is not a member of the tenant SHALL be unowned. Agents that existed before owners SHALL be unowned.

#### Scenario: A member creates an agent

- **WHEN** a member creates the agent `ci-bot`
- **THEN** `ci-bot` is an agent whose owner is the member, and the trail records `agent.create`

#### Scenario: A viewer cannot create an agent

- **WHEN** a viewer creates an agent
- **THEN** it is refused as permission denied naming `task:write`

### Requirement: An owner manages their agent's tokens

The owner of an agent SHALL be allowed, without `token:admin`, to create, list, rotate and revoke the agent's tokens and to pair the mobile app as the agent, with their own scopes as the ceiling. Somebody else's agent and an unowned agent SHALL still need `token:admin`.

#### Scenario: The owner mints for their agent

- **GIVEN** the member alice owns the agent `ci-bot`
- **WHEN** alice creates a token for `ci-bot` carrying `task:read` and `task:claim`
- **THEN** the token acts as `ci-bot` and records alice as its issuer

#### Scenario: Another member's agent

- **GIVEN** alice owns `ci-bot`
- **WHEN** the member bob creates a token for `ci-bot`
- **THEN** it is refused as permission denied

#### Scenario: An unowned agent

- **GIVEN** an agent with no owner
- **WHEN** a member creates a token for it
- **THEN** it is refused as permission denied

### Requirement: An owned agent's tokens answer to its owner

A token acting as an owned agent SHALL hold at use time no more than its owner's current tenant role and project grants allow, whoever issued it, and SHALL stop working while the owner is disabled, removed from the tenant or deleted.

#### Scenario: Demoting the owner narrows the agent

- **GIVEN** alice owns `ci-bot`, whose token carries `task:write`
- **WHEN** alice is made a viewer and the token creates a task
- **THEN** it is refused as permission denied

#### Scenario: Disabling the owner stops the agent

- **WHEN** the owner of `ci-bot` is disabled
- **THEN** every token acting as `ci-bot` is refused as unauthenticated

#### Scenario: An admin's token for somebody's agent

- **GIVEN** an admin mints a `*` token for `ci-bot`, which the member alice owns
- **WHEN** the token updates the tenant
- **THEN** it is refused as permission denied

### Requirement: An admin transfers an agent

A caller holding `token:admin` SHALL be allowed to give an agent to another person who is a member of the tenant and not disabled, or to make it unowned. The agent's tokens SHALL answer to the new owner from the next request. Anybody else SHALL be refused.

#### Scenario: Transferring an agent

- **GIVEN** alice owns `ci-bot` and alice is disabled
- **WHEN** an admin transfers `ci-bot` to bob
- **THEN** `ci-bot`'s tokens work again, held to bob, and the trail records `agent.owner`

#### Scenario: The owner cannot transfer

- **WHEN** alice, who owns `ci-bot`, transfers it to bob
- **THEN** it is refused as permission denied naming `token:admin`

### Requirement: Somebody else's tokens are not disclosed

Without `token:admin`, revoking or rotating a token that is neither the caller's nor their agent's SHALL answer not found, and listing another actor's tokens SHALL be refused.

#### Scenario: Revoking another member's token

- **GIVEN** a token of the member bob
- **WHEN** the member alice revokes it by identifier
- **THEN** it is refused as not found and the token keeps working

#### Scenario: Listing another member's tokens

- **WHEN** alice lists bob's tokens
- **THEN** it is refused as permission denied naming `token:admin`

## MODIFIED Requirements

### Requirement: A token's own actor may rotate it

The actor a token acts as SHALL be allowed to rotate it without `token:admin`, so an agent can rotate its own credential. A project-restricted caller SHALL rotate only a token restricted to its own project. The owner of an agent SHALL be allowed to rotate the agent's tokens, by the rules for managing them. Rotating any other actor's token SHALL require `token:admin`.

#### Scenario: An agent rotates its own token

- **GIVEN** an agent token holding only task scopes
- **WHEN** the agent rotates that token
- **THEN** the rotation succeeds

#### Scenario: Another actor's token needs token:admin

- **GIVEN** a member without `token:admin`
- **WHEN** they rotate an agent's token they do not own
- **THEN** the rotation is refused as not found
