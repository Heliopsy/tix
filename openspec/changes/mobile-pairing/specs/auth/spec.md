## ADDED Requirements

### Requirement: A pairing is a one-time code for the mobile app

A pairing SHALL be a code of 32 random bytes for one actor in one tenant, stored only as its
SHA-256, that works once and stops working ten minutes after it was created. The link drawn for it
SHALL carry the server address, the tenant key and the code, and never a token, session or password.

#### Scenario: Only the hash is stored

- **WHEN** a pairing is created
- **THEN** its row holds the SHA-256 of the code and the code appears in no row, audit entry or event

#### Scenario: A pairing works once

- **WHEN** a pairing's code is redeemed and then redeemed again
- **THEN** the first redemption succeeds and the second is refused as invalid credentials

#### Scenario: A pairing expires

- **WHEN** a pairing's code is redeemed ten minutes after it was created
- **THEN** it is refused as invalid credentials

### Requirement: Refused redemptions are indistinguishable

An unknown code, a used code and an expired code SHALL each be refused with the same
unauthenticated error and message, and the refusal SHALL be logged as `pairing_code_invalid`.

#### Scenario: Wrong, used and expired answer the same

- **WHEN** a wrong code, a used code and an expired code are redeemed
- **THEN** all three answer `401` with the message `invalid credentials`

### Requirement: A token pairing needs the rights to mint its token

A pairing with scopes SHALL mint an API token for its actor when redeemed, with the scopes, project,
expiry and claim requirement given when pairing. Creating it SHALL be refused wherever minting that
token for that actor would be, and the token SHALL record the issuer creating the pairing would.

#### Scenario: A member cannot pair somebody else's service account

- **WHEN** a member without `token:admin` pairs the service account `ci` with `task:read`
- **THEN** it is refused as permission denied and no pairing is stored

#### Scenario: The token minted has the chosen scopes and actor

- **WHEN** an admin pairs `ci` with `task:read` and `task:claim` pinned to project `OPS`, and the code is redeemed
- **THEN** the answer carries a token acting as `ci` with exactly those scopes and that project

### Requirement: A sign-in pairing signs in only its creator

A pairing without scopes SHALL sign in the caller's own person on the app and SHALL be refused for
any other actor, for a caller authenticated with an API token, and for an actor with no account.

#### Scenario: A token cannot pair a sign-in

- **WHEN** a caller authenticated with an API token creates a pairing without scopes
- **THEN** it is refused as permission denied

#### Scenario: Pairing somebody else's sign-in is refused

- **WHEN** an admin creates a pairing without scopes naming another person
- **THEN** it is refused as permission denied

### Requirement: A sign-in pairing keeps the second factor

Redeeming a sign-in pairing SHALL ask for the second factor exactly where a password sign-in on the
`cli` surface would, answering a challenge whose ticket completes at the sign-in route with the code.

#### Scenario: An enrolled person proves the code

- **WHEN** a person with a confirmed second factor redeems their sign-in pairing
- **THEN** the answer is a `code` challenge and no session, and sending the ticket and a valid code to `POST /api/v1/auth/login` with `surface` `cli` mints the session

### Requirement: A single sign-on session pairs a single sign-on session

A sign-in pairing created from a session that signed in through single sign-on SHALL mint a session
with that `sso:KEY` sign-in method, so every rule for single sign-on sessions applies to it as to the
session it was paired from. Any other sign-in pairing SHALL record method `pair`.

#### Scenario: The paired session keeps the provider

- **WHEN** a person signed in through the provider `okta` pairs the app and the code is redeemed
- **THEN** the app's session records sign-in method `sso:okta`, not `pair`

### Requirement: Pairings are audited

Creating a pairing SHALL write a `pairing.create` audit entry and redeeming one a `pairing.redeem`
entry, naming the pairing, its kind and actor, and the token minted when there is one.

#### Scenario: Both halves are in the trail

- **WHEN** a token pairing is created and redeemed
- **THEN** the trail holds `pairing.create`, `pairing.redeem` and `token.create` naming the token
