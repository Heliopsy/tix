## MODIFIED Requirements

### Requirement: Every account affordance is gated by the authority it needs

The account screen SHALL offer issuing and revoking tokens and keys only to a reader who may perform them, and its additions form SHALL offer only the subjects the reader may add. A person's session SHALL be offered issuing their own tokens whatever their role; a session running on a token that does not name `account:read` SHALL NOT.

#### Scenario: A reader without token:admin

- **WHEN** a reader who may not issue tokens or enrol keys opens the add form
- **THEN** it offers neither a token nor a key

#### Scenario: A viewer issues their own token

- **GIVEN** a viewer signed in over SSH
- **WHEN** they open the add form on the account view
- **THEN** it offers an API token, whose scope picker refuses scopes a viewer does not hold
