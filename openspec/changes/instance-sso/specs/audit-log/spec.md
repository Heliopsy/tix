## ADDED Requirements

### Requirement: Instance provider changes are audited

Creating, changing and removing an instance provider SHALL be recorded as `sso.instance.create`,
`sso.instance.update` and `sso.instance.delete` in the acting global admin's tenant. Opting in, changing an
opt-in and opting out SHALL be recorded as `sso.instance.opt_in`, `sso.instance.mapping` and
`sso.instance.opt_out` in the tenant changed, in the same transaction, and worded in every catalog.

#### Scenario: Opting out is recorded

- **WHEN** a tenant admin opts out of an instance provider
- **THEN** the tenant's audit log holds an `sso.instance.opt_out` entry naming the provider and what was
  cleared
