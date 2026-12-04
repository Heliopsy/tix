## ADDED Requirements

### Requirement: A minted secret is never kept for replay

An answer carrying a minted secret SHALL NOT be kept under its idempotency key; a repeat SHALL be told the request was applied without a kept answer.

#### Scenario: A token mint is repeated

- **WHEN** `POST /api/v1/tokens` with an idempotency key succeeds and is sent again with the same key
- **THEN** the repeat is answered 409 and carries no token

### Requirement: A kept answer replays only to its credential

An idempotency key SHALL replay a kept answer only to the token or session that sent the first request; another credential of the same actor reusing the key SHALL be answered as a different request.

#### Scenario: A weaker token reuses a key

- **WHEN** a second token of the same actor sends the same request with the same key
- **THEN** it is not shown the first answer
