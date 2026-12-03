## ADDED Requirements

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
