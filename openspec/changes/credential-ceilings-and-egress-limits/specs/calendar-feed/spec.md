## ADDED Requirements

### Requirement: A feed minted with an expiring token expires with it

A calendar feed created or rotated with an API token that expires SHALL expire when the token does, and SHALL then answer like a revoked feed. Creating a feed SHALL replace an expired one. A feed created from a session or with a token that never expires SHALL NOT expire.

#### Scenario: The minting token expires

- **GIVEN** a feed created with a token that expires in one hour
- **WHEN** the feed is fetched two hours later
- **THEN** it answers not found, and creating a feed then succeeds

#### Scenario: A feed from a session

- **WHEN** a signed-in person creates a feed
- **THEN** it carries no expiry
