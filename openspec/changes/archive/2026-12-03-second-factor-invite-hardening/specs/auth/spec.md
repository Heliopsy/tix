## ADDED Requirements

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
