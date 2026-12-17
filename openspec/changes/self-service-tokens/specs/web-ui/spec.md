## ADDED Requirements

### Requirement: The Tokens screen serves everyone

The Tokens screen SHALL be reachable from Settings for every signed-in reader. A reader without `tenant:admin` SHALL see their own tokens and those of the agents they own, with an owner column when any row is an agent's, and nobody else's. The issue form SHALL offer only the scopes the reader holds.

#### Scenario: A member sees their agent's tokens

- **GIVEN** the member alice owns `ci-bot` and the member bob holds a token
- **WHEN** alice opens `/admin/tokens`
- **THEN** her tokens and `ci-bot`'s are listed and bob's token is not

### Requirement: The directory creates an agent

The directory screen SHALL carry a New agent button for a reader who may create one, opening a dialog asking for a handle and a display name. The created agent SHALL open on its own screen.

#### Scenario: A viewer is not offered it

- **WHEN** a viewer opens `/actors`
- **THEN** no New agent button is drawn

### Requirement: The actor screen names an agent's owner

An agent's screen SHALL name its owner, linked to the owner's screen, or say it is unowned and managed by admins. The owner SHALL be offered the links to its tokens and pairing; a reader holding `token:admin` SHALL also be offered a Transfer action choosing a new owner or none.

#### Scenario: The owner opens their agent

- **GIVEN** the member alice owns `ci-bot`
- **WHEN** alice opens `/actors/ci-bot`
- **THEN** the screen names alice as the owner and links to `ci-bot`'s tokens, with no Transfer action

## MODIFIED Requirements

### Requirement: Issuing a token on the connect screen

The connect screen SHALL issue an API token for the reader from a preset scope bundle or a custom set,
offering only scopes the reader holds, and SHALL show the value once. Its script SHALL write the value
into every command on the screen without storing it or placing it in a URL. Before a token is issued
the commands SHALL read `$TIX_TOKEN`.

#### Scenario: The token fills every command

- **GIVEN** a reader signed in to the browser
- **WHEN** they issue a token with the agent preset
- **THEN** the screen shows the value once, and every token position in the commands holds it

#### Scenario: A reader who cannot issue tokens

- **GIVEN** a reader whose credential may not issue tokens, such as a project-pinned one
- **WHEN** they open `/connect`
- **THEN** no issuing form is drawn and the commands read `$TIX_TOKEN`

#### Scenario: A viewer issues a read token

- **GIVEN** a viewer
- **WHEN** they open `/connect`
- **THEN** the issuing form is drawn and offers only the scopes a viewer holds

### Requirement: An actor has a screen of its own

`GET /actors/{id}` SHALL show the actor a handle or an identifier names: its handle, display name, kind and
identifier, a link to the tasks assigned to it, for a reader holding `token:admin` links to its tokens
and SSH keys, and for an agent's owner a link to its tokens. It SHALL show no scope or role of that actor. An
identifier this tenant does not hold SHALL be not found.

#### Scenario: Opening an agent by handle

- **GIVEN** an agent with the handle `ci-bot`
- **WHEN** a member opens `/actors/ci-bot`
- **THEN** the screen names `ci-bot`, the kind agent and its identifier
