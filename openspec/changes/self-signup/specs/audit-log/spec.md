## ADDED Requirements

### Requirement: A sign-up is audited in its tenant

A created account SHALL write a `user.signup` entry in the configured tenant, by the system actor, in the same
transaction as the account, with the address, handle and role and without the password or its hash. A taken
address SHALL write no entry.

#### Scenario: Entry written

- **WHEN** a person signs up
- **THEN** the tenant's audit log holds a `user.signup` entry naming their address and role
