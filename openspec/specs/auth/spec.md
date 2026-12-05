# auth Specification

## Purpose

Establishes who an actor is across no-auth, local accounts and API tokens, and issues, scopes and revokes the credentials each mode needs.

## Requirements

### Requirement: Authentication modes

The system SHALL support three authentication modes over the same data: no-auth, local accounts, and API tokens. No-auth SHALL be the default for a freshly created local database. API tokens SHALL be usable whether or not local accounts are enabled.

#### Scenario: Fresh local database defaults to no-auth

- **WHEN** a user runs any operation against a database file that was just created and never configured for authentication
- **THEN** the operation succeeds without any credential being supplied

#### Scenario: Local accounts enabled

- **WHEN** authentication is configured for local accounts and a request arrives without a credential
- **THEN** the request is rejected as unauthenticated and no domain data is returned

#### Scenario: Tokens work in no-auth mode

- **WHEN** an API token is presented while the deployment is otherwise in no-auth mode
- **THEN** the token is validated and the resulting actor carries only the token's scopes rather than full scope

### Requirement: Synthesized actor in no-auth mode

In no-auth mode the system SHALL synthesize a local actor holding the full scope set, and SHALL still evaluate the authorization policy for every operation. The policy in this mode SHALL always allow, so that no authorization branch exists that is only exercised when authentication is enabled.

#### Scenario: Policy runs in no-auth mode

- **WHEN** an operation is performed in no-auth mode
- **THEN** the authorization policy is consulted for that operation and returns an allow decision

#### Scenario: Actor is attributed

- **WHEN** a mutation is performed in no-auth mode
- **THEN** the resulting audit entry and event record the synthesized local actor rather than an empty actor

#### Scenario: Enabling authentication changes no code path

- **WHEN** a deployment switches from no-auth to local accounts
- **THEN** the same authorization policy decides every operation, with only the actor's scopes differing

### Requirement: Password storage

The system SHALL hash user passwords with argon2id using a per-user random salt, and SHALL NOT store or be able to recover the plaintext password. Password material SHALL NOT appear in API responses, exports, logs, or audit entries.

#### Scenario: Password is hashed on set

- **WHEN** a user account is created or its password is changed
- **THEN** only an argon2id hash and its parameters are persisted, and the plaintext is not retrievable by any operation

#### Scenario: Verification

- **WHEN** a correct password is presented for an existing account
- **THEN** authentication succeeds, and when an incorrect password is presented authentication fails with an authentication error that does not reveal whether the account exists

#### Scenario: Password never exported

- **WHEN** a user record is read through any transport or included in an export
- **THEN** the response contains no password hash and no password field

### Requirement: Session tokens

Successful password authentication SHALL mint an opaque session token. Only a hash of the token SHALL be persisted. Every session SHALL carry an expiry after which it is rejected, and a logout operation SHALL invalidate the session immediately.

#### Scenario: Session issued once

- **WHEN** a user authenticates with a correct password
- **THEN** an opaque session token is returned to the caller and only its hash is stored

#### Scenario: Expired session rejected

- **WHEN** a session token is presented after its expiry time has passed
- **THEN** the request is rejected as unauthenticated

#### Scenario: Logout

- **WHEN** a user logs out
- **THEN** the session is invalidated and any subsequent request presenting the same token is rejected as unauthenticated

### Requirement: Session cookies

When a session is delivered as a browser cookie, the cookie SHALL be set HttpOnly and SHALL carry a SameSite attribute. The cookie SHALL be set Secure whenever the session was established over TLS, and then SHALL be named `__Host-tix_session` with Path `/` and no Domain. A request carrying both names SHALL be authenticated by the `__Host-` cookie; `tix_session` alone SHALL still be accepted.

#### Scenario: Cookie attributes over plain HTTP on loopback

- **WHEN** a session cookie is issued over a non-TLS loopback connection
- **THEN** the cookie is `tix_session` and carries HttpOnly and SameSite and omits Secure

#### Scenario: Cookie attributes over TLS

- **WHEN** a session cookie is issued over a TLS connection
- **THEN** the cookie is `__Host-tix_session` and carries HttpOnly, SameSite, and Secure

#### Scenario: A planted plain cookie

- **GIVEN** a browser holding `__Host-tix_session` for its own session
- **WHEN** a request also carries a `tix_session` cookie another host set
- **THEN** the request is authenticated as the `__Host-` cookie's session

#### Scenario: A client sends the plain name

- **WHEN** the CLI or the mobile app sends its session as `tix_session`
- **THEN** the request is authenticated as before

### Requirement: API token issuance

An API token's secret value SHALL be displayed exactly once, at creation time, and SHALL be stored only as a hash. Subsequent reads of the token record SHALL return metadata only.

#### Scenario: Secret shown once

- **WHEN** an API token is created
- **THEN** the response contains the full token value and the stored record contains only a hash plus metadata

#### Scenario: Secret not retrievable later

- **WHEN** a previously created token is listed or read
- **THEN** the response contains the token identifier, name, scopes, tenant, optional project, expiry, and last use time, and does not contain the token value

### Requirement: API token scoping

Every API token SHALL be bound to exactly one tenant, MAY be further restricted to a single project, and
MAY carry an expiry. A token SHALL grant no more than its declared scopes, and a token restricted to a
project SHALL NOT authorize operations on resources outside that project.

#### Scenario: Project-restricted token

- **WHEN** a token restricted to project A is used to read a task in project B of the same tenant
- **THEN** the request is rejected as unauthorized

#### Scenario: Expired token

- **WHEN** a token is presented after its expiry
- **THEN** the request is rejected as unauthenticated

#### Scenario: Scope not granted

- **WHEN** a token without the task delete scope attempts to delete a task
- **THEN** the request is rejected as unauthorized and the task is unchanged

### Requirement: An expiry can be set on every surface that mints a token

An expiry SHALL be expressible on every surface that can mint a token, since an expiry is the only control
that bounds the damage of a token that leaks unnoticed, and a surface that cannot set one can only mint
credentials that never expire.

#### Scenario: An expiry can be set wherever a token can be minted

- **WHEN** a token is minted from the command line, the HTTP API or the browser
- **THEN** an expiry can be given as part of that request

### Requirement: A token without an expiry is shown as having none

A token carrying no expiry SHALL authenticate until it is revoked, and every surface that displays a
token's expiry SHALL say that it has none rather than leaving the value blank, so that "no expiry" is
distinguishable from an expiry the display failed to render.

#### Scenario: A token with no expiry is shown as having none

- **GIVEN** a token carrying no expiry
- **WHEN** its expiry is displayed
- **THEN** the display says the token does not expire

### Requirement: Project confinement is the default

Confinement SHALL be the default rather than a property of the operation being asked for. The authorization
policy SHALL name the operations a project-restricted token may perform, being those whose subject belongs
to a single project, and SHALL refuse a project-restricted token every other operation outright.

#### Scenario: An operation the policy does not name is refused to a project-restricted token

- **WHEN** a project-restricted token asks for an operation the authorization policy does not name as one it may perform
- **THEN** the request is rejected as unauthorized, even on a resource inside the token's own project
- **AND** an operation the policy does name is permitted inside that project and refused in any other

### Requirement: Tenant-wide operations are refused to a project-restricted token

An operation that reads or writes state belonging to the tenant rather than to one project — exporting,
importing, reading the audit log, subscribing to the tenant event stream, administering tenants, users,
tokens, webhooks, sync sources or retention, and rewriting workflow definitions — SHALL therefore be
refused to a project-restricted token, whether or not the call names a project.

#### Scenario: Project-restricted token cannot export the tenant

- **WHEN** a token restricted to project A and carrying the export scope requests an export
- **THEN** the request is rejected as unauthorized and no tenant data is produced

#### Scenario: Project-restricted token cannot read the audit log

- **WHEN** a token restricted to project A and carrying the audit read scope lists audit entries
- **THEN** the request is rejected as unauthorized, because an audit entry names no project and so cannot be confined to one

#### Scenario: Project-restricted token cannot widen itself

- **WHEN** a token restricted to project A and carrying the token admin scope mints a new token naming no project
- **THEN** the request is rejected as unauthorized and no token is created

### Requirement: API token lifecycle

The system SHALL allow tokens to be revoked, SHALL reject a revoked token immediately, and SHALL record the time a token was last used for authentication.

#### Scenario: Revocation

- **WHEN** a token is revoked
- **THEN** the next request presenting that token is rejected as unauthenticated

#### Scenario: Last use recorded

- **WHEN** a token successfully authenticates a request
- **THEN** the token's last use time is updated to reflect that request

#### Scenario: Revocation is auditable

- **WHEN** a token is created or revoked
- **THEN** an audit entry is written recording the actor and the token identifier, and no token value appears in it

### Requirement: Scope vocabulary

The system SHALL define a coarse, closed scope vocabulary covering task read, task write, task transition, task claim, task delete, project read, project write, workflow read, workflow write, comment write, artifact write, event subscribe, user admin, token admin, webhook admin, audit read, export, import, and sync admin. Every authorized operation SHALL map to one of these scopes.

#### Scenario: Unknown scope refused

- **WHEN** a token is created requesting a scope name outside the vocabulary
- **THEN** the request is rejected as a validation error and no token is created

#### Scenario: Every operation has a scope

- **WHEN** any operation is invoked through any transport
- **THEN** the authorization policy resolves it to exactly one scope from the vocabulary

### Requirement: Human roles

The system SHALL provide the roles viewer, member, and admin, each defined as a fixed composition of scopes. Viewer SHALL hold read scopes only, member SHALL additionally hold the everyday task, comment, and artifact scopes, and admin SHALL additionally hold the administrative scopes.

#### Scenario: Viewer cannot write

- **WHEN** a user whose membership role is viewer attempts to create a task
- **THEN** the request is rejected as unauthorized

#### Scenario: Member cannot administer tokens

- **WHEN** a user whose membership role is member attempts to create an API token for another user
- **THEN** the request is rejected as unauthorized

#### Scenario: Admin can administer

- **WHEN** a user whose membership role is admin manages users, tokens, or webhooks within their tenant
- **THEN** the operations succeed

### Requirement: Least privilege for agent tokens

A token holding only the scopes needed to work a queue, namely task read, task claim, task transition, task write, comment write, artifact write, and event subscribe, SHALL NOT be able to delete a project, delete a task, administer users or tokens, or read the audit log.

#### Scenario: Agent token cannot delete a project

- **WHEN** a token carrying only the queue-working scopes attempts to delete a project
- **THEN** the request is rejected as unauthorized and the project still exists

#### Scenario: Agent token can work the queue

- **WHEN** a token carrying only the queue-working scopes claims the next unblocked task, transitions it, comments on it, and releases it
- **THEN** every one of those operations succeeds

#### Scenario: Agent token cannot read audit

- **WHEN** a token carrying only the queue-working scopes requests the audit log
- **THEN** the request is rejected as unauthorized

### Requirement: Single enforcement point

Authorization SHALL be evaluated in exactly one place in the codebase, reached by every transport. The HTTP layer SHALL only authenticate, resolving identity, tenant, and scopes into the request context, and SHALL NOT make authorization decisions of its own.

#### Scenario: Identical decision across transports

- **WHEN** the same operation is attempted with the same actor once through a direct database call and once through the HTTP API
- **THEN** both attempts produce the same allow or deny outcome and the same error code when denied

#### Scenario: Denial originates in the policy

- **WHEN** an unauthorized operation is attempted over HTTP
- **THEN** the denial is produced by the authorization policy rather than by a route-level check

### Requirement: Authenticator chain

The system SHALL resolve credentials through an ordered chain of authenticators so that additional identity providers can be added without changing callers. SSO and OIDC providers SHALL NOT ship in this version, while the user record SHALL carry the columns an external identity would populate.

#### Scenario: Chain order

- **WHEN** a request carries both a bearer token and a session cookie
- **THEN** exactly one authenticator resolves the actor according to a deterministic, documented order

#### Scenario: No provider configured

- **WHEN** an operator attempts to configure an external identity provider in this version
- **THEN** the configuration is rejected as unsupported and the server continues with the supported modes

#### Scenario: External identity columns present

- **WHEN** a user record is inspected
- **THEN** it carries fields for an external identity provider and subject that are unset in this version

### Requirement: A live API token's name identifies exactly one token

Within one tenant, no two API tokens that are neither revoked nor deleted SHALL carry the same name. A
creation naming a name a live token of that tenant already holds SHALL be refused as a conflict, and no
token SHALL be created.

#### Scenario: A second live token cannot take a name

- **GIVEN** a tenant holding a live token named `ci`
- **WHEN** a second token named `ci` is created in that tenant
- **THEN** the creation is refused as a conflict
- **AND** the tenant still holds exactly one token named `ci`

### Requirement: Token name uniqueness is enforced by the service and the store

The rule that no two live tokens of a tenant share a name SHALL be enforced in the service layer, so
every surface that mints a token — the command line, the HTTP API and the browser — is held to it, and
SHALL additionally be enforced by the store, so two creations that race cannot both pass the check and
both insert.

#### Scenario: Upgrading a database that already holds duplicates

- **GIVEN** a database holding two live tokens of one tenant both named `ci`
- **WHEN** the schema is migrated to the version that requires uniqueness
- **THEN** both tokens still authenticate
- **AND** the two names differ
- **AND** the older of the two still carries the name `ci`

### Requirement: A revoked token keeps its name and releases it

A revoked token SHALL keep its name, so a listing can still say which credential stopped working, and
SHALL release it, so that revoking a token and issuing its replacement under the same name is permitted.
This is the ordinary way a credential is rotated.

#### Scenario: Revoking a token frees its name

- **GIVEN** a tenant holding a live token named `ci`
- **WHEN** that token is revoked and a new token named `ci` is created
- **THEN** the new token is created
- **AND** it is a different token from the revoked one

### Requirement: Token name uniqueness is scoped to the tenant

Token name uniqueness SHALL be scoped to the tenant and no wider. One tenant SHALL NOT be able to learn,
or constrain, what another has named its credentials.

#### Scenario: Two tenants may each name a token the same

- **GIVEN** a tenant holding a live token named `ci`
- **WHEN** a token named `ci` is created in a different tenant
- **THEN** the creation succeeds

### Requirement: A refused token name names the submitted field

A refusal of a taken token name SHALL name the submitted field it concerns, so a surface rendering a
form can present it against the control that caused it.

#### Scenario: The refusal names the field

- **WHEN** a creation is refused because the name is taken
- **THEN** the refusal names the `name` field

### Requirement: A refused token creation names the field it refused

A validation failure on token creation SHALL name the submitted field it concerns: the name where no name
was given, and the scope list where no scope was given.

This exists so that the attribution lives with the rule rather than being reconstructed by matching
message text at a presentation layer.

#### Scenario: A creation with no name

- **WHEN** a token is created with no name
- **THEN** the refusal is a validation error naming the `name` field

#### Scenario: A creation with no scope

- **WHEN** a token is created with no scope
- **THEN** the refusal is a validation error naming the `scopes` field

### Requirement: A token minted without a stated expiry expires

Where a surface is driven by a person composing a command or a form, minting an API token without stating
an expiry SHALL produce a token that expires, and the window SHALL be the same on every such surface.

The command line SHALL default to ninety days, which SHALL be the window the browser form proposes.

#### Scenario: A token minted with no stated expiry expires in ninety days

- **WHEN** a token is minted from the command line with no expiry given
- **THEN** the stored token expires ninety days from the invocation

#### Scenario: An absolute expiry is still accepted

- **WHEN** a token is minted from the command line with the expiry given as a date
- **THEN** the stored token expires on that date

### Requirement: A non-expiring token is minted only when asked for

The command line SHALL accept an explicit instruction to mint a non-expiring token, and that instruction
SHALL be the only way to obtain one: an omitted value and an empty value SHALL both take the default.

#### Scenario: A non-expiring token must be asked for

- **WHEN** a token is minted from the command line with the expiry given as `never`
- **THEN** the stored token has no expiry

#### Scenario: An empty expiry is not a request for a non-expiring token

- **WHEN** a token is minted from the command line with the expiry given as an empty value
- **THEN** the stored token expires ninety days from the invocation

### Requirement: The token expiry default is stated in the flag help

The command line's default expiry SHALL be stated in the command's own flag help, so that a reader is told
what typing nothing does without consulting a changelog.

#### Scenario: The flag help states the default

- **WHEN** the help for the token creation command is read
- **THEN** the expiry flag's own entry states that it defaults to ninety days
- **AND** names the value that mints a non-expiring token

### Requirement: The HTTP API applies no default token expiry

The HTTP API SHALL mint a non-expiring token when the request carries no expiry, because an API client
composes that field rather than typing it, and SHALL NOT substitute a default of its own.

#### Scenario: The API mints a non-expiring token when none is requested

- **WHEN** a token creation request carries no expiry
- **THEN** the minted token has no expiry

### Requirement: Revoking another actor's token is recorded as a different act

Revoking an API token SHALL be recorded in the audit trail against the actor who performed it, and a
revocation of a token held by another actor SHALL be recorded under a different action from a revocation of
the performer's own.

The distinction SHALL be carried by the action, so that it is reachable by the filters the trail is read
through, and SHALL NOT be carried only by a field of the entry's payload.

The entry SHALL name the token and the actor the token was held by.

#### Scenario: Revoking your own token is recorded as your own

- **GIVEN** an actor holding a token of their own
- **WHEN** they revoke it
- **THEN** the trail records the ordinary revocation action against them

#### Scenario: Revoking another actor's token is recorded distinguishably

- **GIVEN** an administrator and a token held by another actor of the same tenant
- **WHEN** the administrator revokes it
- **THEN** the trail records an action different from the one a self-revocation records
- **AND** the entry names the administrator as the actor who performed it
- **AND** the entry names the actor the token was held by

#### Scenario: The distinction can be filtered for

- **WHEN** the trail is filtered by the action recording another actor's revocation
- **THEN** only those revocations are returned

### Requirement: TOTP enrolment

A user SHALL be able to enrol a TOTP authenticator against their global user
record, not against any one tenant actor, so that one enrolment serves every
tenant the user belongs to.

Enrolment SHALL generate a secret from a cryptographically secure source, offer
it as an `otpauth://totp/` URI, and SHALL NOT take effect until the user proves
possession by submitting a correct code. A secret that was generated but never
confirmed SHALL NOT satisfy any requirement to hold a second factor.

#### Scenario: Enrolment requires proof of possession

- **WHEN** a user starts enrolment and abandons it without submitting a code
- **THEN** the account is not enrolled, and a later sign-in asks for no code

#### Scenario: One enrolment covers every tenant

- **WHEN** an enrolled user signs in to a second tenant they are a member of
- **THEN** the same authenticator satisfies the check, and no second enrolment is offered

#### Scenario: Re-enrolment replaces the previous secret

- **WHEN** an enrolled user completes enrolment again
- **THEN** the previous secret stops being accepted and previously issued recovery codes are replaced

### Requirement: TOTP verification parameters

Verification SHALL follow RFC 6238 using HMAC-SHA1, six digits and a thirty
second time step, because authenticator applications widely ignore the
`algorithm` and `digits` parameters of the `otpauth://` URI and assume these
values regardless of what the URI declares.

Verification SHALL accept the immediately preceding, current and following time
steps, to tolerate clock drift in both directions.

#### Scenario: A code from the previous step

- **WHEN** a code generated during the previous time step is submitted
- **THEN** it is accepted

#### Scenario: A code from outside the window

- **WHEN** a code generated more than one time step away is submitted
- **THEN** it is rejected

### Requirement: A code is single use

Each enrolment SHALL record the highest time step it has accepted, and SHALL
reject any code whose time step is less than or equal to that value.

Without this, a code observed over a shoulder, read from a terminal's
scrollback, or repeated by an attacker remains usable for the whole acceptance
window. The window is what makes verification tolerant; this is what keeps a
code single use.

#### Scenario: Replay within the window

- **WHEN** a code is accepted and the same code is submitted again moments later
- **THEN** the second submission is rejected

#### Scenario: The next code still works

- **WHEN** the authenticator produces the code for the following time step
- **THEN** that code is accepted

### Requirement: Secrets are encrypted at rest

A TOTP secret SHALL be stored encrypted under a key held in configuration and
never stored in the database. The user's identifier SHALL be bound into the
encryption so that a ciphertext moved to another user's row fails to open.

When no key is configured, enrolment SHALL be refused. The system SHALL NOT
fall back to storing a secret in plaintext.

#### Scenario: No key configured

- **WHEN** a user attempts to enrol and no TOTP key is configured
- **THEN** enrolment is refused with an error naming the missing configuration, and no secret is written

#### Scenario: A ciphertext moved between rows

- **WHEN** a stored secret is copied into another user's record and that user signs in
- **THEN** verification fails rather than accepting codes from the first user's authenticator

#### Scenario: Diagnostics report the state

- **WHEN** `tix doctor` runs against a deployment holding enrolments
- **THEN** it reports whether a key is configured, and flags enrolments present with no key as unrecoverable

### Requirement: Recovery codes

Enrolment SHALL issue ten single-use recovery codes, each carrying at least 128
bits of entropy from a cryptographically secure source, displayed exactly once
and stored only as hashes.

A recovery code SHALL be accepted anywhere a TOTP code is accepted. A used code
SHALL be marked used rather than deleted, so the audit trail can name which one
was spent.

#### Scenario: A recovery code signs in

- **WHEN** an enrolled user submits a valid unused recovery code instead of a TOTP code
- **THEN** sign-in succeeds and that code is marked used

#### Scenario: A used code is refused

- **WHEN** a recovery code that has already been used is submitted
- **THEN** it is rejected

#### Scenario: Codes are shown once

- **WHEN** a user revisits their security settings after enrolment
- **THEN** the previously issued codes are not displayed again, and the only offer is to regenerate them

### Requirement: Administrative reset

A tenant administrator SHALL be able to clear another user's TOTP enrolment, which removes the secret and every outstanding recovery code and returns the user to an unenrolled state, when that user is a member of the administrator's tenant only. For a user who is also a member of another tenant, only a global admin SHALL be able to clear it.

The reset SHALL be recorded in the audit log naming the administrator who performed it and the user affected.

#### Scenario: Reset returns the user to unenrolled

- **WHEN** an administrator clears the enrolment of a user who is a member of that tenant only
- **THEN** that user's next sign-in asks for no code, and is sent through enrolment if the tenant requires a factor

#### Scenario: Reset of a person in several tenants

- **WHEN** a tenant administrator who is not a global admin clears the enrolment of a user who is also a member of another tenant
- **THEN** it is refused as forbidden and the enrolment is unchanged

#### Scenario: The reset is attributed

- **WHEN** an administrator clears a user's enrolment
- **THEN** an audit entry records the acting administrator, the affected user, and the time

### Requirement: Per-tenant, per-surface requirement

A tenant SHALL be able to require a second factor independently for the browser,
for the command line, and for SSH. The three settings SHALL be independent, and
SHALL all default to not required.

The requirement SHALL be evaluated when a session is minted, against the tenant
the session is for, and SHALL NOT be re-evaluated on each subsequent request.

#### Scenario: Required on one surface only

- **WHEN** a tenant requires a second factor for the browser and not for SSH
- **THEN** a browser sign-in asks for a code and an SSH session with an enrolled key does not

#### Scenario: A flag changed mid-session

- **WHEN** an administrator enables the requirement while a user holds a live session
- **THEN** that session continues, and the requirement applies the next time a session is minted

### Requirement: An unenrolled user is enrolled, not refused

When a user signs in to a surface whose tenant requires a second factor and that
user holds no enrolment, the system SHALL route them through enrolment and
complete the sign-in on success, rather than refusing them.

Refusing would make enabling the requirement lock out every user including the
administrator enabling it.

#### Scenario: First sign-in after the requirement is enabled

- **WHEN** an unenrolled user signs in to a surface that now requires a factor
- **THEN** they are taken through enrolment, and on confirming a code the sign-in completes

### Requirement: API tokens are exempt

An API token SHALL NOT be subject to any second-factor requirement, on any
surface, because a token carries no interactive channel on which a code could be
requested.

Diagnostics SHALL state this, so that a tenant requiring a factor everywhere is
not misled about what a long-lived token still permits.

#### Scenario: A token authenticates under a full requirement

- **WHEN** a tenant requires a second factor on every surface and an agent presents a valid API token
- **THEN** the request is authenticated and no code is demanded

#### Scenario: Diagnostics name the exemption

- **WHEN** `tix doctor` runs in a tenant requiring a second factor
- **THEN** it reports that API tokens bypass the requirement

### Requirement: Verification is rate limited

After five consecutive failed verifications against one enrolment, further
attempts SHALL be refused for fifteen minutes. A successful verification SHALL
reset the counter.

The limit SHALL be counted against the enrolment rather than the network address
or the session, because an attacker controls those and controls neither the
account nor the clock.

The refusal SHALL be distinguishable from a wrong code, so the user is told to
wait rather than told their authenticator is wrong.

#### Scenario: Lockout after repeated failure

- **WHEN** five consecutive wrong codes are submitted for one enrolment
- **THEN** the next attempt is refused as rate limited, even if the code is correct

#### Scenario: Success clears the counter

- **WHEN** a correct code is accepted after some failures
- **THEN** the failure count returns to zero

### Requirement: The directory of actors can be listed

The service SHALL offer a listing of the actors a tenant holds, so that a screen or a command can offer a
choice of who to assign work to rather than asking for an identifier to be typed from memory.

It SHALL include agents as well as people. An agent holding work is ordinary in this product, so a
directory built from the user accounts alone would omit exactly the actors an operator most often needs to
look up.

#### Scenario: Listing the actors of a tenant

- **WHEN** a signed-in caller lists actors
- **THEN** the actors of that caller's tenant are returned, agents among them

#### Scenario: A caller who is not signed in

- **WHEN** an unauthenticated caller lists actors
- **THEN** the request is refused

### Requirement: The actor listing is confined to the tenant and names actors only

The listing SHALL be confined to the caller's tenant, SHALL be keyset paginated like every other listing,
and SHALL return only the fields that name an actor: its identifier, kind, handle and display name. It
SHALL NOT report what an actor may do, because the question it answers is who is here.

#### Scenario: Another tenant's actors are never listed

- **WHEN** a caller lists actors and another tenant holds actors of its own
- **THEN** none of the other tenant's actors appear

#### Scenario: A sort the listing cannot serve

- **WHEN** a sort is requested that the stored rows cannot support
- **THEN** the request is refused rather than answered with an order that is not the one asked for

### Requirement: Assigning work offers the actors that exist

A screen that assigns work SHALL offer the actors of the tenant as suggestions, and SHALL still accept an
identifier that is not among them.

The suggestion is a convenience, not a constraint: an actor from another tenant is deliberately assignable
by identifier, and a control that only permitted what it listed would remove that without saying so.

#### Scenario: The assignee field suggests actors

- **WHEN** the task screen is rendered
- **THEN** it offers the handles of this tenant's actors, people and agents alike

#### Scenario: An identifier that is not suggested is still accepted

- **WHEN** an identifier outside the suggestions is submitted
- **THEN** it is accepted as before

### Requirement: A person signs in with an enrolled SSH key

The service SHALL issue a session for a signature, made with an enrolled and unrevoked SSH key of a
person in the request's tenant, over a challenge it issued. The session SHALL be exactly what a password
sign-in issues, with the same lifetime, and the sign-in SHALL write the `user.login` audit entry and the
`session.created` event with `method` set to `ssh-key`. A password sign-in SHALL record `method`
`password`.

#### Scenario: A valid signature yields a session

- **GIVEN** a person with an enrolled ed25519 key and no second factor
- **WHEN** they sign a fresh challenge with that key under the namespace for this server
- **THEN** a session is issued and the audit entry records method `ssh-key`

#### Scenario: A key of another person, or none, is refused

- **WHEN** the signature verifies but the key is not enrolled in this tenant
- **THEN** the sign-in is refused saying the key is not enrolled, with reason `ssh_key_not_enrolled`

#### Scenario: A revoked key is refused

- **WHEN** the key was revoked
- **THEN** the sign-in is refused saying the key was revoked, with reason `ssh_key_revoked`

#### Scenario: A key enrolled against an agent is refused

- **WHEN** the key belongs to an agent actor
- **THEN** no session is issued and the refusal points at API tokens

### Requirement: An SSH sign-in challenge is short-lived, bound and single use

A challenge SHALL be a value signed by the server naming its tenant, its audience (the host the request
was made to, or `local`), its issue time and an expiry two minutes later. A challenge SHALL be refused
after its expiry, on another tenant or host, or when altered.

#### Scenario: An expired challenge is refused

- **WHEN** a challenge is presented more than two minutes after it was issued
- **THEN** the sign-in is refused saying the challenge expired

### Requirement: An SSH sign-in challenge is accepted at most once per key

A challenge SHALL be accepted at most once per key: accepting it SHALL record a last use no earlier
than its issue time, and a challenge issued at or before a key's last use SHALL be refused, decided by
the database so that it holds across replicas.

#### Scenario: A replayed challenge is refused

- **GIVEN** a sign-in that succeeded with a challenge and a signature
- **WHEN** the same challenge and signature are presented again
- **THEN** the sign-in is refused saying the challenge was already used, and no second session exists

### Requirement: An SSH sign-in signature is bound to tix and to the server

The signature SHALL be an OpenSSH `sshsig` signature whose namespace is `tix-login@` followed by the
audience, and whose public key is the presented key. A signature under any other namespace, a signature
made by another key, and a SHA-1 `ssh-rsa` signature SHALL be refused.

#### Scenario: A signature for another namespace is refused

- **WHEN** the nonce is signed under the namespace `git` or `tix-login@other.example`
- **THEN** the sign-in is refused naming the namespace it expected

#### Scenario: A signature by another key is refused

- **WHEN** the signature was made by a key other than the one presented
- **THEN** the sign-in is refused saying the signature does not verify

### Requirement: An SSH sign-in resolves the tenant like a password sign-in

The tenant SHALL be the one the request resolved, as for a password sign-in, and only that tenant's
enrolments SHALL be read. When the request names a tenant and it is not the resolved one, the sign-in
SHALL be refused as invalid, naming both.

#### Scenario: A key enrolled in two tenants signs in to the one the server names

- **GIVEN** one key enrolled for a person in tenants A and B
- **WHEN** they sign in against tenant A without naming a tenant
- **THEN** the session is for tenant A

#### Scenario: Naming another tenant is refused

- **WHEN** they sign in against tenant A naming tenant B
- **THEN** the sign-in is refused naming tenant A

### Requirement: An SSH key does not replace the second factor

An SSH sign-in SHALL be subject to the second factor exactly as a password sign-in on the command line:
a person with a confirmed enrolment, or in a tenant requiring a factor on the command line, SHALL receive
the same challenge, and the session SHALL be issued only when the code step completes, with the audit
entry recording method `ssh-key`.

#### Scenario: An enrolled person is asked for the code

- **GIVEN** a person with a confirmed TOTP enrolment and an enrolled key
- **WHEN** they sign a fresh challenge with the key
- **THEN** the answer is a code challenge and no session, and the code completes the sign-in

### Requirement: An account can be required to change its password

A user SHALL carry a flag requiring a password change at the next sign-in. A password sign-in on a
flagged account with the right password SHALL answer a `password_change` challenge and mint no
session, on every surface. Sending the same credentials with a new password SHALL complete the
sign-in. A wrong password SHALL answer exactly as it does for an unflagged account.

#### Scenario: A flagged account is challenged

- **GIVEN** a user whose require password change flag is set
- **WHEN** they sign in with the right email and password
- **THEN** the answer is a challenge of kind `password_change` and no session exists

#### Scenario: A wrong password reveals nothing about the flag

- **GIVEN** a flagged user
- **WHEN** somebody signs in with the wrong password
- **THEN** the answer is the same invalid credentials error an unflagged account gives

### Requirement: The replacement password is checked and clears the flag

The new password SHALL meet the password policy and differ from the current one, or be refused as
invalid with the flag left set. Accepting it SHALL store its hash, clear the flag and record a
`user.password_change` audit entry in one transaction. Nothing else SHALL clear the flag except an
administrator turning it off.

#### Scenario: The same password is refused

- **WHEN** a flagged user sends their current password as the new one
- **THEN** the call fails as invalid and the flag stays set

#### Scenario: A changed password signs in

- **WHEN** a flagged user sends a new password of 12 or more characters
- **THEN** a session is minted, the flag is clear, and the next sign-in with the new password needs nothing more

### Requirement: Tokens and keys are not passwords

API tokens and SSH key sign-in SHALL be unaffected by the flag.

#### Scenario: A token keeps working

- **GIVEN** a flagged user holding an API token
- **WHEN** a request presents the token
- **THEN** it is authenticated as before

### Requirement: Invite links

An administrator SHALL be able to invite an email address, which returns a single-use link carrying
a `tix_inv_` secret from a cryptographic random source. Only the secret's SHA-256 hash SHALL be
stored. A link SHALL expire after 7 days unless another expiry between one hour and 30 days is
given.

#### Scenario: An invite returns its link once

- **WHEN** an administrator invites `ada@example.com`
- **THEN** the answer carries a link ending `/invite/tix_inv_...`, and listing the pending invites shows the invite without it

### Requirement: Accepting an invite

Opening a live link SHALL offer to choose a password and a display name, and accepting SHALL set
them, mark the invite used and sign the person in, subject to the tenant's second factor rules. An
account that already has a password SHALL confirm it instead and keep it. A used link SHALL not
work again.

#### Scenario: Accept, sign in, link is dead

- **WHEN** an invited person opens the link, chooses a password and accepts
- **THEN** they are signed in, and opening the link again shows the not valid message

### Requirement: A link that does not work says one thing

An unknown, malformed, expired, used or revoked invite token SHALL answer the same not found with
the same message, on every surface.

#### Scenario: Expired and unknown look alike

- **GIVEN** an invite whose expiry has passed
- **WHEN** its link and a made-up link are opened
- **THEN** both answers have the same status and the same body

### Requirement: An unchanged forced password change is not an account change

An update that sets the forced password change to the value the account already holds SHALL be treated
as leaving it alone, so for a person who belongs to several tenants it is not refused with
`account_in_other_tenants` and the rest of the update applies.

#### Scenario: Role change carrying the current flag

- **GIVEN** a tenant admin who is not a global admin, and a person in that tenant and another who has no forced password change
- **WHEN** the admin changes the person's role with the forced password change set to false
- **THEN** the role is changed and nothing is refused

### Requirement: Account credentials of a person in several tenants belong to that person

The password, email, required password change and second factor of an account that holds a membership in more than one tenant SHALL be changed only by the person or by a global admin. A tenant admin's attempt SHALL be refused as forbidden with reason `account_in_other_tenants`, naming no other tenant.

#### Scenario: Tenant admin of test resets a password

- **WHEN** an admin of tenant `test` who is not a global admin sets the password of a person who is also a member of HO
- **THEN** it is refused as forbidden, the password is unchanged, and the refusal names no tenant

#### Scenario: Person in one tenant only

- **WHEN** a tenant admin sets the password of a person who is a member of that tenant only
- **THEN** the password is changed, as it is today

#### Scenario: Global admin resets it

- **WHEN** a global admin sets the password of a person who is a member of several tenants
- **THEN** the password is changed and the change is recorded in the tenant the global admin acted in

### Requirement: An invite to an existing account is accepted with that account's own credentials

Accepting an invite addressed to an existing account SHALL require that account's password and, when one is enrolled, its second factor. Holding the invite link SHALL NOT be enough to accept it.

#### Scenario: The issuing admin opens the link

- **WHEN** the admin who issued an invite to an existing account opens the link and submits a wrong password
- **THEN** acceptance is refused and no membership is granted

#### Scenario: The person accepts

- **WHEN** the person opens the link and gives their password and a valid second factor code
- **THEN** the membership is granted and their password and enrolment are unchanged

### Requirement: A switch satisfies the target tenant's second factor policy

A tenant switch SHALL require a second factor code when the target tenant requires one on the surface and the current session was minted without one. Each session SHALL record whether its sign-in passed a second factor.

#### Scenario: Target requires a code the session did not give

- **WHEN** a person whose HO session was minted with a password only switches to a tenant that requires a second factor in the browser
- **THEN** they are asked for a code and no session is minted until a valid one is given

#### Scenario: No second factor set up

- **WHEN** a person whose account has no second factor switches to a tenant that requires one in the browser
- **THEN** the switch is refused as forbidden with reason `second_factor_required` and no session is minted

#### Scenario: Session already passed one

- **WHEN** a person whose session was minted with a second factor switches to such a tenant
- **THEN** the switch completes without asking again

### Requirement: Disabled state is read on every request

The session and token verifiers SHALL refuse a credential whose account or actor is disabled, read on each request, so that disabling an account stops every tenant at once.

#### Scenario: Account disabled while signed in to two tenants

- **WHEN** a global admin disables an account that holds live sessions in two tenants
- **THEN** the next request on either session is refused

### Requirement: An API token can be rotated

The system SHALL rotate an API token in one step: it SHALL mint a token for the same actor with the same name, scopes and project, return its value exactly once, and retire the old token in the same transaction. A token addressed by its identifier or by its live name SHALL be rotatable.

#### Scenario: Rotating replaces the token

- **GIVEN** a live token named "worker"
- **WHEN** it is rotated with no grace
- **THEN** a new token named "worker" with the same scopes and project is returned with its value
- **AND** the old token's value is refused as unauthenticated

#### Scenario: Rotating by name

- **WHEN** a token is rotated by its live name
- **THEN** the token carrying that name is the one rotated

### Requirement: A rotated token keeps its lifetime

The new token SHALL expire after the old token's lifetime counted from the rotation, and SHALL NOT expire when the old token did not.

#### Scenario: A 90 day token is good for another 90 days

- **GIVEN** a token issued with a 90 day expiry, 80 days ago
- **WHEN** it is rotated
- **THEN** the new token expires 90 days after the rotation

#### Scenario: A non-expiring token stays non-expiring

- **WHEN** a token without an expiry is rotated
- **THEN** the new token has no expiry

### Requirement: A rotation can leave the old token working for a grace period

A rotation SHALL accept a grace period from zero to 24 hours, zero by default, during which the old token SHALL still authenticate. The end of the window SHALL be stored on the old token and SHALL NOT depend on a background job. A grace outside the range SHALL be refused as invalid.

#### Scenario: The old token works inside the window

- **GIVEN** a token rotated with a grace of ten minutes
- **WHEN** the old value is presented five minutes later
- **THEN** it authenticates
- **AND** when it is presented eleven minutes after the rotation it is refused

#### Scenario: A grace over the cap is refused

- **WHEN** a rotation asks for a grace of 25 hours
- **THEN** it is refused as invalid naming the grace field

### Requirement: A retiring token can still be cut short

A token inside its grace window SHALL be listed as retiring, SHALL stop at once when revoked, SHALL stop at once when its user is disabled, and SHALL NOT be rotated again.

#### Scenario: Revoking a retiring token

- **GIVEN** a token inside its grace window
- **WHEN** it is revoked
- **THEN** its value is refused from that moment

#### Scenario: A retiring token is not rotated twice

- **WHEN** a token inside its grace window is rotated
- **THEN** the rotation is refused as a conflict

### Requirement: A token's own actor may rotate it

The actor a token acts as SHALL be allowed to rotate it without `token:admin`, so an agent can rotate its own credential. A project-restricted caller SHALL rotate only a token restricted to its own project. Rotating a token of another actor SHALL require `token:admin`.

#### Scenario: An agent rotates its own token

- **GIVEN** an agent token holding only task scopes
- **WHEN** the agent rotates that token
- **THEN** the rotation succeeds

#### Scenario: Another actor's token needs token:admin

- **GIVEN** a member without `token:admin`
- **WHEN** they rotate an agent's token
- **THEN** the rotation is refused naming `token:admin`

### Requirement: A rotated token never exceeds its rotator

A rotation SHALL be refused when the token carries a scope the rotator does not hold, applying the same `global:admin` and `account:read` rules as issuing a token.

#### Scenario: An administrator token without a scope cannot rotate a token carrying it

- **GIVEN** a token carrying `export` and a rotator holding `token:admin` but not `export`
- **WHEN** the rotator rotates it
- **THEN** the rotation is refused naming `export`

### Requirement: A rotation is audited without its secret

A rotation SHALL write one audit entry and one `token.rotated` event naming the old and new token identifiers, the actor the token acts as and when the old token stops. Rotating another actor's token SHALL be recorded under a different action from rotating your own. No token value SHALL appear in either.

#### Scenario: Rotating another actor's token

- **WHEN** an administrator rotates an agent's token
- **THEN** the trail records `token.rotate_other` naming both token identifiers and the agent
- **AND** neither value appears in the entry

### Requirement: A native app starts a sign-in through a provider in the browser

A sign-in through any enabled provider SHALL accept `app_redirect`, `code_challenge`, `code_challenge_method` and `app_state` at `/login/sso/KEY`. `app_redirect` SHALL match an entry of `auth.sso_app_redirects` exactly, `code_challenge` SHALL be required and S256 only, and `app_state` SHALL be at most 256 characters; otherwise the start SHALL be refused on the sign-in error screen. The values SHALL be sealed into the flow.

#### Scenario: Redirect off the list

- **WHEN** the app opens `/login/sso/kc` with an `app_redirect` that only begins with a listed entry
- **THEN** the browser gets the sign-in error screen and is not redirected

#### Scenario: Feature off

- **WHEN** `auth.sso_app_redirects` is empty and the app starts a sign-in
- **THEN** it is refused as turned off

### Requirement: An app sign-in hands a one-time code to the app

Where the web flow would set its session, an app flow SHALL set no session cookie and SHALL store a code of at least 32 random bytes, hashed, bound to the challenge, the account, the tenant and the provider, valid two minutes, and send the browser to `app_redirect` with `code` and `state`. The provider, the linking rules and the second factor SHALL run as on the web.

#### Scenario: OIDC

- **WHEN** an app signs in through an OIDC provider
- **THEN** the callback answers 302 to `red.tix.mobile:/sso?code=CODE&state=STATE` without a session cookie

#### Scenario: SAML after a POST

- **WHEN** an app signs in through a SAML provider
- **THEN** the ACS answers a page that navigates to and links the app's redirect with the code

### Requirement: The second factor of an app sign-in is asked in the browser

An app sign-in SHALL ask the tenant's second factor in the browser when the tenant requires it on the web or on the command line, its second factor policy is required, or the person holds one, and SHALL hand over the code only once it passed. An unenrolled person SHALL enrol inside the sign-in once the requirement or the enforced policy applies, rather than get a session confined to enrolment.

#### Scenario: Cli requirement

- **WHEN** the tenant requires a second factor on the command line only and an app signs in
- **THEN** the browser asks for it before the code is handed over

#### Scenario: Enforced policy

- **WHEN** the tenant's second factor policy is required and past its grace and an unenrolled person signs in from an app
- **THEN** the browser enrols them before any code is handed over, and the exchanged session is not confined to enrolment

### Requirement: A refused app sign-in returns to the app

Once `app_redirect` was validated, a refused sign-in, at the start, the provider's answer or the second factor step, SHALL send the browser to `app_redirect` with `error` set to one of `access_denied`, `not_linked`, `expired`, `provider_error` or `server_error` and the app's `state`, and no code. A wrong or rate limited code SHALL stay on the code form.

#### Scenario: Not linked

- **WHEN** the provider vouches for an email no account here holds
- **THEN** the browser goes to the app's redirect with `error=not_linked`

#### Scenario: Second factor step expired

- **WHEN** the second factor step of an app sign-in is posted after its ticket expired
- **THEN** the browser goes to the app's redirect with `error=expired`

#### Scenario: Wrong code

- **WHEN** a wrong code is posted at the second factor step of an app sign-in
- **THEN** the code form is drawn again and the browser does not go to the app

### Requirement: The app exchanges the code once

`POST /api/v1/auth/sso/exchange` SHALL take `code` and `code_verifier` without a credential and answer as a completed `POST /api/v1/auth/login` does, with a remembered session of method `sso:KEY` and a `user.login` audit entry. An unknown, used or expired code or a verifier whose S256 is not the challenge SHALL be 401 invalid credentials, logged as `sso_code_invalid`. A code SHALL be taken once across replicas, and a take SHALL delete the tenant's expired codes.

#### Scenario: Wrong verifier

- **WHEN** an exchange sends the right code with another verifier
- **THEN** it is 401 and the code cannot be exchanged afterwards

#### Scenario: Race

- **WHEN** several exchanges of one code run at once
- **THEN** exactly one gets a session

#### Scenario: Expired codes pruned

- **WHEN** an exchange runs after other codes in the tenant expired unexchanged
- **THEN** those codes are deleted whether or not the exchange succeeds

### Requirement: An enrolling app sign-in hands over the code when the app is opened

When an app sign-in completes by enrolling, the browser SHALL show the recovery codes with Open the app as a CSRF protected form carrying a signed handoff valid fifteen minutes, and no code. Posting it SHALL store the code then and answer 302 to `app_redirect` with it. An expired handoff SHALL send the browser to the app with `error=expired`. A handoff SHALL NOT pass as a second factor ticket, nor the reverse.

#### Scenario: Slow reader

- **WHEN** a person enrols during an app sign-in and presses Open the app five minutes later
- **THEN** the browser goes to the app's redirect with a code the app can still exchange

#### Scenario: Handoff expired

- **WHEN** Open the app is pressed sixteen minutes after the enrolment
- **THEN** the browser goes to the app's redirect with `error=expired`

### Requirement: An app sign-in finishes only in the browser

An app's sealed flow, second factor ticket or handoff SHALL be completed only through the browser interface. Presented to the HTTP API, it SHALL be refused as invalid naming `flow`, `ticket` or `app_handoff`, and no code SHALL be stored.

#### Scenario: Flow sent to the API

- **WHEN** `POST /api/v1/auth/sso/complete` carries the flow of an app sign-in
- **THEN** it is 400 naming `flow` and no code is stored

### Requirement: A credential a token mints is no stronger than the token

An app password minted with an API token SHALL write tasks only when the token carries `task:write` and `task:transition`, and SHALL otherwise be refused unless it is read-only. Its expiry SHALL be no later than the token's. A signed-in session SHALL be held to neither rule.

#### Scenario: A read-only token asks for a writing app password

- **WHEN** a token carrying only `task:read` creates an app password that is not read-only
- **THEN** the request is refused as forbidden, and the same request with `read_only` succeeds

#### Scenario: An expiring token mints an app password

- **GIVEN** a token that expires in one hour
- **WHEN** it creates an app password with no expiry, or one later than the token's
- **THEN** the app password expires when the token does

### Requirement: Identity provider answers are bounded

Every answer the server reads from an identity provider SHALL be capped in size after decompression. A failed discovery of an issuer SHALL be reused for a short time rather than fetched again for every sign-in attempt, and concurrent discoveries of one issuer SHALL share one fetch.

#### Scenario: A compressed discovery document that unpacks past the cap

- **WHEN** an issuer answers discovery with a small gzip body that unpacks to more than the cap
- **THEN** the discovery fails as an upstream error without reading the whole body

#### Scenario: An issuer that is down

- **WHEN** sign-in begins three times in a row against an issuer whose discovery fails
- **THEN** the issuer is fetched once

### Requirement: Signing secrets are sealed at rest

With a sealing key configured, webhook and personal channel signing secrets SHALL be stored sealed under it, bound to their purpose, tenant and row. Secrets stored in plaintext SHALL be sealed when the server starts. Without a key they SHALL be stored as given.

#### Scenario: A secret from before sealing

- **GIVEN** a webhook secret stored in plaintext
- **WHEN** `tix serve` starts with `auth.totp_key` set
- **THEN** the secret is stored sealed and deliveries are signed with it as before

#### Scenario: A ciphertext moved to another row

- **WHEN** a sealed secret is copied into another endpoint's row
- **THEN** reading that endpoint fails rather than signing with the first endpoint's secret

### Requirement: Second factor self-service through a token needs account:read

Enrolling, confirming, proving a code, replacing recovery codes and removing one's own second factor SHALL be refused with forbidden for a caller authenticated by an API token that does not carry `account:read`. Sessions SHALL be unaffected.

#### Scenario: A narrow token cannot strip the factor

- **GIVEN** ada holds a confirmed second factor and a token of hers with scope `task:read`
- **WHEN** the token removes the factor or replaces the recovery codes
- **THEN** the call is refused with forbidden and the enrolment is unchanged

#### Scenario: The owner's account token still manages the factor

- **GIVEN** a token minted for ada's own actor with `*` and `account:read`
- **WHEN** it replaces the recovery codes
- **THEN** new codes are returned

### Requirement: A confirmed factor is not replaced by a new enrolment

Starting an enrolment SHALL be refused with precondition failed while the caller holds a confirmed second factor. An unconfirmed enrolment SHALL be replaced.

#### Scenario: Enrolling twice

- **GIVEN** ada holds a confirmed second factor
- **WHEN** she starts another enrolment
- **THEN** it is refused and her sign-in still asks for a code from the original factor

### Requirement: An invite never sets the password of another tenant's account

Accepting or re-issuing an invite that would set a password SHALL be refused with conflict when the account has no password and holds a membership in another tenant at that moment.

#### Scenario: The account joined another tenant after the invite

- **GIVEN** tenant A invited xavier, who has no password, and a global admin then added xavier to tenant B
- **WHEN** the link is accepted with a new password, or tenant A's admin re-issues it
- **THEN** both are refused and xavier still has no password

### Requirement: Accepting an invite is a password sign-in

Accepting an invite SHALL be refused with forbidden, reason `password_login_disabled`, in a tenant whose password sign-in is disabled, before any password is set.

#### Scenario: A single sign-on only tenant

- **GIVEN** a tenant with password sign-in disabled and a pending invite
- **WHEN** the invite is accepted with a password
- **THEN** the acceptance is refused and no password is stored

### Requirement: An SSH key sign-in is answered only at the server's own address

The SSH key sign-in challenge and verify routes SHALL answer only when the request's host is the host of `server.public_url`, a domain a tenant claims, or a loopback name, and SHALL refuse any other host with precondition failed.

#### Scenario: A relay names its own host

- **GIVEN** a server with `server.public_url` `https://tix.example` and a default tenant
- **WHEN** a challenge is requested with Host evil.example
- **THEN** it is refused, and a request with Host tix.example is answered

### Requirement: Sign-in attempts are throttled per client address

`POST /auth/login`, `POST /auth/ssh/verify`, `POST /auth/invites/{token}` and the browser's sign-in and invite posts SHALL share a per-client-address allowance of a burst of 20 and one more every 3 seconds, and past it SHALL answer 429 with `Retry-After` and reason `sign_in_throttled`.

#### Scenario: A guesser from one address

- **WHEN** one address posts 21 sign-in attempts back to back
- **THEN** the 21st is answered 429 with `Retry-After`, and other requests from that address are not refused

### Requirement: A person's token holds no more than their current role

On every request a token acting as a person SHALL carry only the scopes their current role in the token's tenant grants, with `*` read as that role's scopes; scopes held only when named are kept. A token whose person is no longer a member of the tenant SHALL be refused. A token acting as an agent that names no issuer SHALL keep the scopes it was minted with.

#### Scenario: A demoted admin's token

- **GIVEN** an admin minted a `*` token
- **WHEN** the admin is made a member and the token lists users
- **THEN** the request is refused, and the token still does what a member may

#### Scenario: A removed person's token

- **WHEN** a person who minted a token is removed from the tenant
- **THEN** the token is refused as if its actor were disabled

### Requirement: A role is granted only by a caller holding all of it

Creating, inviting or adding somebody with a role, changing a role, and changing, resetting the password of, removing or deleting a person SHALL be refused unless the caller holds every scope of the role granted and of the role the person holds now.

#### Scenario: A user admin delegate

- **GIVEN** a token holding `user:admin` and a member's scopes but not `*`
- **WHEN** it creates an admin, promotes itself, or resets an admin's password
- **THEN** each is refused as forbidden, and creating a member succeeds

### Requirement: An administrator's password reset ends the person's credentials

When an administrator sets another person's password, the person's sessions in the tenant SHALL end and their tokens there SHALL be revoked, in the same transaction.

#### Scenario: Reset after a suspected compromise

- **WHEN** an admin sets a new password for bob
- **THEN** bob's sessions and tokens in the tenant stop working

### Requirement: A pinned token does not create projects

Creating a project SHALL be refused to a token pinned to a project.

#### Scenario: A pinned agent creates a project

- **WHEN** a token pinned to one project creates another
- **THEN** it is refused as forbidden

### Requirement: A token minted for another actor answers to its issuer

A token a member person mints for another actor SHALL record that person as its issuer, and SHALL then carry only the scopes the issuer's current role grants, and `scim:provision` only while the issuer is a tenant admin. It SHALL be refused once the issuer is disabled or no longer a member. An agent minting a token SHALL pass on its own token's issuer, and a person rotating another actor's token SHALL become its issuer.

#### Scenario: An offboarded admin's agent token

- **GIVEN** an admin minted a `*` token for an agent
- **WHEN** the admin is made a member
- **THEN** the agent's token can no longer list users, and still does what a member may
- **WHEN** the admin is removed from the tenant
- **THEN** the agent's token is refused

#### Scenario: A token the shell minted

- **WHEN** the shell holding the database mints a token for an agent
- **THEN** it names no issuer and keeps the scopes it was minted with

### Requirement: Tokens from before the issuer was recorded take it from the audit log

On upgrade, a token SHALL take as its issuer the person of the same tenant, other than the token's actor, named by the audit entry that created it or rotated it for somebody else. A token with no such entry, and the tenant's SCIM agent's tokens, SHALL name no issuer.

#### Scenario: An old agent token

- **GIVEN** a token an admin minted for an agent before the upgrade
- **WHEN** the store is migrated
- **THEN** the token names that admin as its issuer

### Requirement: The SCIM token belongs to the tenant

The token minted by enabling SCIM or issuing a new SCIM token SHALL name no issuer, so it keeps working after the admin who minted it leaves, and minting it SHALL need every scope of the admin role.

#### Scenario: The admin who set up SCIM leaves

- **GIVEN** an admin enabled SCIM
- **WHEN** the admin is removed from the tenant
- **THEN** the SCIM token still provisions

#### Scenario: A tenant admin delegate mints the SCIM token

- **WHEN** a token holding `tenant:admin` without `*` enables SCIM
- **THEN** it is refused as forbidden

### Requirement: Single sign-on and SCIM grant no role above the caller's

Creating or changing a single sign-on provider SHALL be refused, naming `default_role` or `role_mapping`, unless the caller holds every scope of the provider's default role and of every role its group mapping grants, as the provider would be stored. Mapping a SCIM group to a role SHALL be refused unless the caller holds every scope of that role. A provider's default role SHALL be `member` unless set.

#### Scenario: An SSO admin delegate

- **GIVEN** a token holding `sso:admin` and a member's scopes but not `*`
- **WHEN** it creates a provider defaulting to admin, or mapping a group to admin
- **THEN** each is refused as forbidden, and a provider defaulting to member is created
