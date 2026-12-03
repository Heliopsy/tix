## ADDED Requirements

### Requirement: Removing a member ends their credentials in the tenant

Removing an actor's membership SHALL end its sessions and revoke its tokens in that tenant, in the same transaction.

#### Scenario: A member is removed

- **WHEN** an admin removes bob from the tenant
- **THEN** bob's sessions there end and his tokens there are revoked

### Requirement: A tenant keeps an admin

Removing, deleting or demoting an admin SHALL be refused as a conflict with reason `last_admin` when no other enabled admin of the tenant would remain.

#### Scenario: The last admin is demoted

- **GIVEN** carol is the tenant's only enabled admin
- **WHEN** an admin makes carol a member
- **THEN** it is refused, and succeeds once another admin is enabled
