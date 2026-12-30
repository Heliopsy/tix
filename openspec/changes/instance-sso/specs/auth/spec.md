## ADDED Requirements

### Requirement: Instance sign-in providers

A global admin SHALL be able to create, change and remove instance sign-in providers of kind `oidc` or
`oauth_github`, holding the protocol settings and a client secret sealed as a tenant provider's is and
never returned. Anybody else SHALL be refused. A `saml` instance provider SHALL be refused as invalid.

#### Scenario: A tenant admin cannot add an instance provider

- **WHEN** a tenant admin who is not a global admin creates an instance provider
- **THEN** the call is refused as forbidden and nothing is stored

#### Scenario: The secret stays sealed

- **WHEN** a global admin creates an instance provider with a client secret and lists the providers
- **THEN** the listing says a secret is set and never carries it

### Requirement: A tenant opts in to an instance provider

A tenant admin holding `sso:admin` SHALL be able to opt the tenant in to a switched-on instance provider,
which becomes one of the tenant's sign-in providers under the instance provider's key, and to change the
tenant's own settings and mapping for it. A key the tenant's own provider already uses SHALL be refused as a
conflict.

#### Scenario: Opting in offers the provider

- **WHEN** a tenant with the flag on opts in to an instance provider
- **THEN** the tenant's sign-in options list the provider under its key

#### Scenario: A key clash is refused

- **WHEN** a tenant that has its own provider `corp` opts in to an instance provider `corp`
- **THEN** the call is refused as a conflict

### Requirement: Each tenant maps the groups itself

An opt-in SHALL carry the tenant's mapping of the provider's groups to a tenant role, a ceiling, and project
grants (`GROUP=PROJECT:ROLE[:LEVEL]`). A sign-in SHALL apply only the mapping of the tenant it signs in to,
writing a mapped role, ceiling or grant with the opt-in as its source, and SHALL never replace a role or a
grant set by hand.

#### Scenario: Two tenants map the same group differently

- **WHEN** tenants A and B opt in to one provider, A maps `eng` to admin and B to viewer, and a person in
  both signs in to A with group `eng`
- **THEN** the person is an admin of A and keeps their role in B

#### Scenario: A mapped project grant

- **WHEN** a tenant maps `eng=WEB:member` and a person in `eng` signs in
- **THEN** the person holds a member grant on WEB whose source is the opt-in

### Requirement: Opting out undoes what the mapping wrote

Opting out SHALL stop sign-ins through the provider in that tenant, remove its links and recorded groups,
restore each role its mapping set to the role held before, clear each ceiling it wrote, and delete each
project grant it wrote, leaving every value set by hand or by another source.

#### Scenario: Hand-set values survive an opt-out

- **WHEN** a person holds a mapped grant on WEB and a hand-set grant on OPS, and the tenant opts out
- **THEN** the WEB grant is gone and the OPS grant remains

### Requirement: A sign-in picks its tenant first

A sign-in through an instance provider SHALL be a sign-in to the one tenant it started from, as for a tenant
provider. A session SHALL switch to another tenant only when that tenant opted in to the same instance
provider and would admit the person, and the switch SHALL write nothing to the origin tenant.

#### Scenario: Switching between two opted-in tenants

- **WHEN** a person signed in to A through an instance provider switches to B, which opted in to it
- **THEN** the switch goes through and the session's method names the provider in B

### Requirement: The instance-sso flag

While `instance-sso` is off for a tenant, its opt-ins SHALL not be offered, signed in through or switched
to, the groups they recorded SHALL reach no grant, and listing the catalog, opting in and changing a mapping
SHALL be refused. Opting out SHALL stay allowed.

#### Scenario: Turning the flag off

- **WHEN** a tenant opted in, then turns the flag off
- **THEN** its sign-in options leave the provider out and a grant to a group the provider recorded no
  longer reaches the person
