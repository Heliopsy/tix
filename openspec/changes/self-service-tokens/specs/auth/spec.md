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

A token pinned to a project SHALL be refused unless that project is visible to the caller once its pin, grants and restrictions are applied, and a project hidden from the caller SHALL be answered as not found.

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

### Requirement: Built-in handles are reserved

The handles of the actors tix creates for itself (`local`, `visitor`, `system`, `scim`) SHALL be refused for every person and agent created by any path, and the pickers choosing a handle for somebody signing in SHALL skip them. A bootstrap finding its handle held by anything but the actor it created SHALL refuse rather than adopt it.

#### Scenario: A member cannot take the local handle

- **WHEN** a member creates an agent with the handle `local`
- **THEN** the creation is refused as a conflict

#### Scenario: The local bootstrap refuses a squatter

- **GIVEN** a tenant where an owned agent holds the handle `local`
- **WHEN** the command line opens that tenant without a token
- **THEN** it is refused as a conflict and acts as nobody

### Requirement: A person owns a bounded number of agents

A person without `token:admin` SHALL own at most twenty agents; creating another SHALL be refused as a conflict. An admin SHALL NOT be held to it.

#### Scenario: The twenty-first agent

- **GIVEN** a member who owns twenty agents
- **WHEN** they create another
- **THEN** the creation is refused as a conflict

### Requirement: A handle picked for a person never runs out

The handle chosen for somebody signed in by single sign-on, signed up or provisioned by SCIM SHALL be the name asked for, else that name with the first free number of the first twenty, else that name with a random suffix, so a run of taken handles never refuses the person.

#### Scenario: Twenty squatted numbers

- **GIVEN** a tenant where `jane` and `jane-2` to `jane-20` are taken
- **WHEN** Jane signs in for the first time by single sign-on
- **THEN** her account is created with a handle starting `jane-`

## MODIFIED Requirements

### Requirement: A live API token's name identifies exactly one token

Within one actor, no two API tokens that are neither revoked nor deleted SHALL carry the same name. A creation naming a name a live token of the same actor already holds SHALL be refused as a conflict. A name another actor's token holds SHALL be accepted, so a name is neither disclosed nor squatted across people.

#### Scenario: A second live token cannot take a name

- **GIVEN** a person holding a live token named `ci`
- **WHEN** they create a second token named `ci`
- **THEN** the creation is refused as a conflict

#### Scenario: Two people may each name a token the same

- **GIVEN** a person holding a live token named `ci`
- **WHEN** another person creates a token named `ci`
- **THEN** the creation succeeds

### Requirement: Token name uniqueness is enforced by the service and the store

The rule that no two live tokens of an actor share a name SHALL be enforced in the service layer, so every surface that mints a token is held to it, and SHALL additionally be enforced by the store, so two creations that race cannot both insert.

#### Scenario: Upgrading a database that already holds duplicates

- **GIVEN** a database holding two live tokens of one tenant both named `ci`
- **WHEN** the schema is migrated
- **THEN** both tokens still authenticate and the older still carries the name `ci`

### Requirement: An API token can be rotated

The system SHALL rotate an API token in one step: it SHALL mint a token for the same actor with the same name, scopes and project, return its value once, and retire the old token in the same transaction. A token SHALL be addressed by identifier or by live name; a name SHALL resolve among the tokens the caller may manage, the caller's own first, and a name several of them carry SHALL be refused asking for the identifier or the actor.

#### Scenario: Rotating replaces the token

- **GIVEN** a live token named "worker"
- **WHEN** it is rotated with no grace
- **THEN** a new token named "worker" with the same scopes and project is returned with its value
- **AND** the old token's value is refused as unauthenticated

#### Scenario: Rotating by name

- **WHEN** a person rotates a token by a name that they and another person both use
- **THEN** their own token is rotated and the other person's is not considered

### Requirement: A rotated token keeps its lifetime

The new token SHALL expire after the old token's lifetime counted from the rotation, and SHALL NOT expire when the old token did not. When a token without `token:admin` rotates a token other than itself, the new token SHALL expire no later than the rotating token.

#### Scenario: A 90 day token is good for another 90 days

- **GIVEN** a token issued with a 90 day expiry, 80 days ago
- **WHEN** it rotates itself
- **THEN** the new token expires 90 days after the rotation

#### Scenario: A non-expiring token stays non-expiring

- **WHEN** a token without an expiry rotates itself
- **THEN** the new token has no expiry

#### Scenario: A short-lived token cannot rotate an immortal one into another immortal one

- **GIVEN** a login token expiring in an hour and a token of the same person without an expiry
- **WHEN** the login token rotates the other
- **THEN** the new token expires within the hour

### Requirement: A token's own actor may rotate it

A token SHALL be allowed to rotate itself without `token:admin`, so an agent can renew its own credential, and a signed-in person SHALL be allowed to rotate their own tokens. Rotating any other token, a sibling of the same actor included, SHALL follow the rules for managing tokens: `token:admin`, or a credential that speaks for the person rotating their own or their agent's token.

#### Scenario: An agent rotates its own token

- **GIVEN** an agent token holding only task scopes
- **WHEN** the agent rotates that token
- **THEN** the rotation succeeds

#### Scenario: A script's token cannot rotate a sibling

- **GIVEN** a person's token without `account:read`
- **WHEN** it rotates another token of the same person
- **THEN** the rotation is refused

#### Scenario: Another actor's token needs token:admin

- **GIVEN** a member without `token:admin`
- **WHEN** they rotate an agent's token they do not own
- **THEN** the rotation is refused as not found
