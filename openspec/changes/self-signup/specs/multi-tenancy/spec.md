## ADDED Requirements

### Requirement: Sign-up joins one tenant only

An account created by sign-up SHALL hold exactly one membership, in the tenant `auth.signup.tenant` names, and
SHALL NOT be given an actor in any other tenant.

#### Scenario: Two tenants on one server

- **WHEN** sign-up is open for `acme` on a server that also hosts `other`
- **THEN** a signed-up account is a member of `acme` and has no actor in `other`
