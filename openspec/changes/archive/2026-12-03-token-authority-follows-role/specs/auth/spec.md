## ADDED Requirements

### Requirement: A person's token holds no more than their current role

On every request a token acting as a person SHALL carry only the scopes their current role in the token's tenant grants, with `*` read as that role's scopes; scopes held only when named are kept. A token whose person is no longer a member of the tenant SHALL be refused. A token acting as an agent SHALL keep the scopes it was minted with.

#### Scenario: A demoted admin's token

- **GIVEN** an admin minted a `*` token
- **WHEN** the admin is made a member and the token lists users
- **THEN** the request is refused, and the token still does what a member may

#### Scenario: A removed person's token

- **WHEN** a person who minted a token is removed from the tenant
- **THEN** the token is refused as if its actor were disabled

### Requirement: A role is granted only by a caller holding all of it

Creating, inviting or adding somebody with a role, changing a role, and changing, resetting the password of, removing or deleting a person SHALL be refused unless the caller holds every scope of the role granted and of the role the person holds now.

#### Scenario: A user admin delegate

- **GIVEN** a token holding `user:admin` and a member's scopes but not `*`
- **WHEN** it creates an admin, promotes itself, or resets an admin's password
- **THEN** each is refused as forbidden, and creating a member succeeds

### Requirement: An administrator's password reset ends the person's credentials

When an administrator sets another person's password, the person's sessions in the tenant SHALL end and their tokens there SHALL be revoked, in the same transaction.

#### Scenario: Reset after a suspected compromise

- **WHEN** an admin sets a new password for bob
- **THEN** bob's sessions and tokens in the tenant stop working

### Requirement: A pinned token does not create projects

Creating a project SHALL be refused to a token pinned to a project.

#### Scenario: A pinned agent creates a project

- **WHEN** a token pinned to one project creates another
- **THEN** it is refused as forbidden
