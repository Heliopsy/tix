## ADDED Requirements

### Requirement: Token visibility in the terminal

The terminal's token form SHALL offer a visibility mode while the flag is on, and a token row SHALL name a
token's mode when it has one.

#### Scenario: Issuing a claimable token

- **WHEN** the reader picks `claimable` on the token form
- **THEN** the token is minted held to `claimable`
