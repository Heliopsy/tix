## ADDED Requirements

### Requirement: Feature flag changes are audited

Setting a tenant's flag SHALL write one `feature_flag.set` audit entry and clearing it one
`feature_flag.unset` entry, on subject kind `feature_flag` with the flag name as subject, holding
the effective value before and after, in the same transaction as the change.

#### Scenario: Setting a flag is recorded

- **WHEN** a tenant admin turns a flag on
- **THEN** the tenant's audit log holds a `feature_flag.set` entry naming the flag and the admin
