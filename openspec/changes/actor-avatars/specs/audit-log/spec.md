## ADDED Requirements

### Requirement: Picture changes are audited

Setting a picture SHALL write an `actor.avatar_set` entry and removing one an
`actor.avatar_remove` entry, subject `actor`, in the transaction that changes it, with the
actor's naming fields and digest before and after but never the image bytes, and SHALL emit an
`actor.updated` event. Removing a picture that is not set SHALL write nothing.

#### Scenario: An admin sets an agent's picture

- **WHEN** a tenant admin sets the picture of agent atlas
- **THEN** one `actor.avatar_set` entry names the admin as actor and atlas as subject, with the new digest after
