## ADDED Requirements

### Requirement: Self-service sign-up is off unless the operator turns it on

A person SHALL be able to create their own account only while `auth.signup.mode` is `open` or `domains`.
While it is `off`, the default, the sign-up operation SHALL answer not found on every surface before reading
its input.

#### Scenario: Default server

- **WHEN** a server started with no sign-up configuration receives a sign-up request
- **THEN** it answers not found and no account is created

### Requirement: Sign-up is offered only on the configured tenant

Sign-up SHALL create accounts only in the tenant `auth.signup.tenant` names. A sign-up request resolved to any
other tenant SHALL be answered not found, exactly as when sign-up is off.

#### Scenario: Another tenant

- **WHEN** sign-up is open for tenant `acme` and a request resolves to tenant `other`
- **THEN** it answers not found and nothing is written

### Requirement: Sign-up follows the tenant's password policy

Sign-up SHALL be unavailable, answered not found and offered nowhere, on a tenant whose password sign-in is
turned off, since an account it created could never sign in.

#### Scenario: Single sign-on only tenant

- **WHEN** the configured tenant turns password sign-in off
- **THEN** a sign-up request answers not found and sign-in options carry no `sign_up`

### Requirement: A signed-up account gets the configured role and never more

A created account SHALL get an actor and a membership in the configured tenant at `auth.signup.role`,
`viewer` unless `member` is configured. No input field SHALL choose the role. Sign-up SHALL NOT grant
`admin` or global admin, and the service SHALL refuse a policy naming any role but viewer or member.

#### Scenario: Forged role

- **WHEN** a sign-up request carries `role: admin`
- **THEN** the account is created as the configured role and is not a global admin

#### Scenario: Member configured

- **WHEN** `auth.signup.role` is `member` and a person signs up
- **THEN** their membership in the tenant is member

### Requirement: Sign-up checks input like an administrator's create

Sign-up SHALL require an address `core.ValidateEmail` accepts and a password of at least the administrator's
minimum length, and SHALL refuse a handle outside `a-z`, `0-9`, `.`, `_` and `-`, over 32 characters, or not
starting with a letter or digit, and a display name over 64 characters. Each refusal SHALL name its field.

#### Scenario: Short password

- **WHEN** a sign-up request carries an 8 character password
- **THEN** it is refused as invalid naming the field `password`, and nothing is written

### Requirement: Domains mode accepts only listed domains

In `domains` mode sign-up SHALL accept only an address whose domain equals, compared lowercased, one listed
in `auth.signup.domains`. Another address SHALL be refused as invalid naming the field `email`. A subdomain
SHALL NOT count as its parent.

#### Scenario: Unlisted domain

- **WHEN** the list is `example.org` and a person signs up as `a@mail.example.org`
- **THEN** the request is refused naming `email`

### Requirement: Sign-up does not reveal which addresses exist

A sign-up request that passes validation SHALL get the same answer whether its address was free or already
held by an account of any tenant. A taken address SHALL create nothing, SHALL NOT change the existing account
or its memberships, and SHALL NOT be recorded in the tenant's audit log.

#### Scenario: Taken address

- **WHEN** a person signs up with the address of an existing account and a new password
- **THEN** the answer equals the one a free address gets, and the existing account keeps its password and memberships

### Requirement: Sign-up does not reveal which handles exist

A requested handle already held in the tenant SHALL be replaced by the first free one formed by appending
`-2`, `-3` and so on, rather than refused. No handle given SHALL derive one from the address's local part.

#### Scenario: Taken handle

- **WHEN** a person signs up asking for the handle `alice`, which is taken
- **THEN** the account is created with the handle `alice-2` and the answer is the usual one

### Requirement: Sign-up does not sign the person in

A sign-up SHALL NOT mint a session or a token. The person SHALL sign in afterwards with the address and
password they chose, under the tenant's session and second factor policy.

#### Scenario: Signing in after sign-up

- **WHEN** a person signs up and then signs in with the same address and password
- **THEN** the sign-in succeeds as for any account of the configured role

### Requirement: Sign-up is throttled per client address

Sign-up posts SHALL be limited per client address to a burst of 5 and then one every 10 minutes, separately
from the sign-in throttle, and refused past it with 429 and `Retry-After`.

#### Scenario: A burst from one address

- **WHEN** one address sends a sixth sign-up post within a minute
- **THEN** it is answered 429 with `Retry-After` and no account is created

### Requirement: Sign-up never applies to SSH

An SSH connection with a key no account holds SHALL be refused as before, whatever `auth.signup.mode` says.
Sign-up SHALL NOT create an account from an SSH connection.

#### Scenario: Unknown key with sign-up open

- **WHEN** sign-up is open and an unknown key connects over SSH
- **THEN** the connection is refused and no account is created
