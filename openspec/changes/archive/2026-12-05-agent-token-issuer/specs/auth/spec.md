## MODIFIED Requirements

### Requirement: A person's token holds no more than their current role

On every request a token acting as a person SHALL carry only the scopes their current role in the token's tenant grants, with `*` read as that role's scopes; scopes held only when named are kept. A token whose person is no longer a member of the tenant SHALL be refused. A token acting as an agent that names no issuer SHALL keep the scopes it was minted with.

#### Scenario: A demoted admin's token

- **GIVEN** an admin minted a `*` token
- **WHEN** the admin is made a member and the token lists users
- **THEN** the request is refused, and the token still does what a member may

#### Scenario: A removed person's token

- **WHEN** a person who minted a token is removed from the tenant
- **THEN** the token is refused as if its actor were disabled

## ADDED Requirements

### Requirement: A token minted for another actor answers to its issuer

A token a member person mints for another actor SHALL record that person as its issuer, and SHALL then carry only the scopes the issuer's current role grants, and `scim:provision` only while the issuer is a tenant admin. It SHALL be refused once the issuer is disabled or no longer a member. An agent minting a token SHALL pass on its own token's issuer, and a person rotating another actor's token SHALL become its issuer.

#### Scenario: An offboarded admin's agent token

- **GIVEN** an admin minted a `*` token for an agent
- **WHEN** the admin is made a member
- **THEN** the agent's token can no longer list users, and still does what a member may
- **WHEN** the admin is removed from the tenant
- **THEN** the agent's token is refused

#### Scenario: A token the shell minted

- **WHEN** the shell holding the database mints a token for an agent
- **THEN** it names no issuer and keeps the scopes it was minted with

### Requirement: Tokens from before the issuer was recorded take it from the audit log

On upgrade, a token SHALL take as its issuer the person of the same tenant, other than the token's actor, named by the audit entry that created it or rotated it for somebody else. A token with no such entry, and the tenant's SCIM agent's tokens, SHALL name no issuer.

#### Scenario: An old agent token

- **GIVEN** a token an admin minted for an agent before the upgrade
- **WHEN** the store is migrated
- **THEN** the token names that admin as its issuer

### Requirement: The SCIM token belongs to the tenant

The token minted by enabling SCIM or issuing a new SCIM token SHALL name no issuer, so it keeps working after the admin who minted it leaves, and minting it SHALL need every scope of the admin role.

#### Scenario: The admin who set up SCIM leaves

- **GIVEN** an admin enabled SCIM
- **WHEN** the admin is removed from the tenant
- **THEN** the SCIM token still provisions

#### Scenario: A tenant admin delegate mints the SCIM token

- **WHEN** a token holding `tenant:admin` without `*` enables SCIM
- **THEN** it is refused as forbidden

### Requirement: Single sign-on and SCIM grant no role above the caller's

Creating or changing a single sign-on provider SHALL be refused, naming `default_role` or `role_mapping`, unless the caller holds every scope of the provider's default role and of every role its group mapping grants, as the provider would be stored. Mapping a SCIM group to a role SHALL be refused unless the caller holds every scope of that role. A provider's default role SHALL be `member` unless set.

#### Scenario: An SSO admin delegate

- **GIVEN** a token holding `sso:admin` and a member's scopes but not `*`
- **WHEN** it creates a provider defaulting to admin, or mapping a group to admin
- **THEN** each is refused as forbidden, and a provider defaulting to member is created
