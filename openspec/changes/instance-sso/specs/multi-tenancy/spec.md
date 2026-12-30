## ADDED Requirements

### Requirement: No tenant sees another tenant's opt-in

The catalog a tenant admin lists SHALL name each switched-on instance provider and only the tenant's own
opt-in and mapping. No route SHALL answer which other tenants opted in or what they map, and a sign-in or an
opt-out in one tenant SHALL write nothing in another.

#### Scenario: Two tenants opted in

- **WHEN** tenants A and B both opt in to one provider and A's admin lists the catalog
- **THEN** the answer carries A's mapping and nothing of B

#### Scenario: Opting out in one tenant

- **WHEN** A opts out of a provider B also opted in to
- **THEN** B's members keep their mapped roles, ceilings and grants and can still sign in to B

### Requirement: Explain names an instance provider

`tix access explain` SHALL name an instance provider, by key, as the source of a group, a member ceiling, a
role or a project grant its mapping wrote.

#### Scenario: A ceiling from an instance provider

- **WHEN** a person's member ceiling was written by an instance provider's mapping and their access is
  explained
- **THEN** the ceiling factor names the instance provider
