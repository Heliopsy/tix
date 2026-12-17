## MODIFIED Requirements

### Requirement: An API token can be rotated

The system SHALL rotate an API token in one step: it SHALL mint a token for the same actor with the same name, scopes and project, return its value once, and retire the old token in the same transaction. A token SHALL be addressed by identifier or by live name, and a name SHALL resolve only among the tokens the caller may manage.

#### Scenario: Rotating replaces the token

- **GIVEN** a live token named "worker"
- **WHEN** it is rotated with no grace
- **THEN** a new token named "worker" with the same scopes and project is returned with its value
- **AND** the old token's value is refused as unauthenticated

#### Scenario: Rotating by name

- **WHEN** a person rotates a token by a name that they and another person both use
- **THEN** their own token is rotated and the other person's is not considered

## ADDED Requirements

### Requirement: Rotation by name follows precedence

A name SHALL resolve to the caller's own token first, then to a token of an agent the caller owns, then to a token of an agent nobody owns. A token of another person, or of an agent somebody else owns, SHALL be chosen by name only when the rotation names its holder with `--actor`. Two tokens of the same rank carrying the name SHALL be refused asking for the identifier or `--actor`.

#### Scenario: A member cannot make an admin's rotation fail

- **GIVEN** an admin whose agent holds a token named `deploy`
- **AND** a member who mints a token of their own named `deploy`
- **WHEN** the admin rotates `deploy` by name without `--actor`
- **THEN** the admin's agent's token is rotated and the member's is untouched

#### Scenario: Another person's token needs --actor

- **WHEN** an admin rotates by name a token only a member holds, first without `--actor` and then with `--actor` naming the member
- **THEN** the first is not found and the second rotates the member's token

#### Scenario: Ambiguity within one rank is refused

- **GIVEN** two unowned agents each holding a token named `shared`
- **WHEN** an admin rotates `shared` by name without `--actor`
- **THEN** the rotation is refused as a conflict asking for the identifier or `--actor`

### Requirement: The placeholder prefix is reserved

Every path that names a new actor, an agent, a person, an invite, a tenant admin, a sign-up, a single sign-on or SCIM account and a rename, SHALL refuse a handle starting `ext-`, except an import creating its own placeholder. The single sign-on, sign-up and SCIM pickers SHALL move such a name to `ext_` rather than refuse the person.

#### Scenario: An agent cannot take the prefix

- **WHEN** a member creates an agent with the handle `ext-jane`
- **THEN** the creation is refused as a conflict

#### Scenario: A person signing in keeps a handle near their name

- **WHEN** a person whose name is `ext-jane` is created by single sign-on
- **THEN** their handle is `ext_jane`

### Requirement: An admin renames a handle

A caller holding `user:admin` SHALL be able to give a person or an agent a new handle. The actor SHALL keep its identifier, and the change SHALL write an `actor.rename` audit entry and an `actor.renamed` event in the same transaction. Without `user:admin` the rename SHALL be refused as forbidden.

#### Scenario: Renaming keeps the identifier

- **GIVEN** an agent with a live token
- **WHEN** an admin renames the agent
- **THEN** the new handle resolves to the same identifier and the token still acts as the agent

#### Scenario: A member may not rename

- **WHEN** a member renames another person
- **THEN** the rename is refused as forbidden naming `user:admin`

### Requirement: A rename refuses what a new actor may not be called

A rename SHALL refuse a malformed handle as invalid, and a handle already in use, a reserved handle or one starting `ext-` as a conflict. The actors tix creates for itself SHALL keep their handles; an actor merely holding a reserved handle SHALL be renamable.

#### Scenario: A person holding local is renamed

- **GIVEN** a person holding the handle `local`
- **WHEN** an admin renames them
- **THEN** the rename succeeds and the command line without a token creates its own local actor and works again

#### Scenario: tix's own local actor keeps its handle

- **WHEN** an admin renames the local actor tix created
- **THEN** the rename is refused as invalid

### Requirement: The bootstrap refusals name the rename

When the local or sandbox bootstrap refuses an actor under its handle that it did not create, the refusal SHALL name the command that renames it.

#### Scenario: The command line names the way out

- **GIVEN** a person holding `local`
- **WHEN** the command line is used without a token
- **THEN** it refuses with a conflict naming `tix user rename local NEW`
