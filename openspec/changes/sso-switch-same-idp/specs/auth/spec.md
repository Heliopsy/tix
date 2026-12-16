## ADDED Requirements

### Requirement: An SSO session switches only within one identity provider

A switch from a session signed in through a provider SHALL be allowed only when the target tenant has an enabled provider of the same protocol, issuer and client that admits the account's email and links neither its subject to another account nor the account to another subject. Every other switch from such a session SHALL be refused as forbidden with reason `sso_session_confined`.

#### Scenario: Same issuer and client

- **WHEN** a person signed in to HO through an OIDC provider switches to `test`, whose enabled provider has the same issuer and client id
- **THEN** a session is minted in `test`

#### Scenario: Another issuer or client

- **WHEN** the provider of `test` has another issuer, or the same issuer with another client id
- **THEN** the switch is refused with reason `sso_session_confined` and the session stays in HO

#### Scenario: Provider disabled or domain excluded

- **WHEN** the matching provider of `test` is disabled, or its allowed domains exclude the person's email
- **THEN** the switch is refused with reason `sso_session_confined`

### Requirement: A switched SSO session stays an SSO session

A session minted by a single sign-on switch SHALL record the sign-in method `sso:` with the target provider's key, so a further switch is held to the same rule, and SHALL be recorded in the target as `user.login` with method `switch`. The target's password sign-in policy SHALL NOT refuse it.

#### Scenario: Password sign-in off in the target

- **WHEN** `test` signs in through single sign-on only and a person switches to it from an SSO session through the same provider
- **THEN** the switch completes and the new session's method is `sso:` with the key of the provider of `test`

### Requirement: An SSO switch carries only a second factor the target would accept

A second factor proved by the origin session SHALL count toward the target's policy only when the origin provider does not trust the identity provider's multi-factor assertion, or the target provider trusts the same assertion values. Otherwise the target's second factor policy SHALL apply as to a session without one.

#### Scenario: Asserted factor the target does not trust

- **WHEN** a person signed in through a provider that trusts the identity provider's `mfa` assertion switches to a tenant requiring a second factor whose provider does not trust it
- **THEN** the switch asks for a code, or is refused with reason `second_factor_required` when the account has none set up
