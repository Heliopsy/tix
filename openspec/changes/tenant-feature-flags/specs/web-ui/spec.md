## ADDED Requirements

### Requirement: Feature flags screen

The web UI SHALL offer a Feature flags screen under Manage to a tenant admin, listing every declared
flag with its description, stage, instance default and effective value, with a control to turn it
on, turn it off, or clear the tenant's override. With no flag declared it SHALL say so.

#### Scenario: An admin turns a flag on

- **WHEN** a tenant admin turns a declared flag on from the Feature flags screen
- **THEN** the screen shows the flag on with the tenant's override as its source
