## ADDED Requirements

### Requirement: Project roles are a fixed ladder

The system SHALL define the project roles none, viewer, member, maintainer and manager, each holding every scope of the one before it. Viewer SHALL read the project, its tasks and events; member SHALL also write, transition and claim tasks, comment and attach; maintainer SHALL also delete and import tasks; manager SHALL also change the project, its fields and who may use it, reclaim and approve. None SHALL hold nothing.

#### Scenario: A maintainer deletes, a member does not

- **GIVEN** ada holds member and bob holds maintainer on project ops
- **WHEN** each deletes a task in ops
- **THEN** ada is refused as forbidden and bob's delete succeeds

### Requirement: A grant replaces the tenant role in its project

A grant SHALL give one actor, or every member of one group, a project role in one project, replacing what their tenant role gives them there, upwards or downwards. A grant to the actor SHALL win over its groups' grants, and the highest group grant SHALL win over the tenant role.

#### Scenario: A viewer is raised in one project

- **GIVEN** ada's tenant role is viewer and she holds member on ops
- **WHEN** she creates a task in ops and then in web
- **THEN** the task in ops is created and the one in web is refused as forbidden

#### Scenario: A member is lowered in one project

- **GIVEN** bob's tenant role is member and he holds viewer on ops
- **WHEN** he edits a task in ops
- **THEN** the edit is refused as forbidden and he can still read the task

#### Scenario: A direct grant beats a group's

- **GIVEN** the group eng holds manager on ops and ada, in eng, holds viewer on ops
- **WHEN** ada changes the ops project name
- **THEN** she is refused as forbidden

### Requirement: A restricted project is seen only by admins and grantees

A restricted project SHALL be visible only to tenant admins and to actors holding a grant above none on it, directly or through a group.

#### Scenario: Restricting hides the project

- **GIVEN** project secret is restricted and bob holds no grant on it
- **WHEN** bob lists projects and reads secret
- **THEN** the listing leaves secret out and the read is not found

### Requirement: Tenant admins are never narrowed

A tenant admin, by role or by holding tenant:admin, SHALL be decided by its tenant authority alone in every project, whatever the grants and restrictions.

#### Scenario: An admin with a none grant

- **GIVEN** the admin carol holds none on the restricted project secret
- **WHEN** she lists secret's tasks
- **THEN** every task is listed

### Requirement: A tenant without grants is unchanged

A project that is not restricted and has no grant SHALL be decided by the tenant role alone, exactly as before this change.

#### Scenario: An existing tenant after the upgrade

- **GIVEN** a tenant migrated with no grant and no restricted project
- **WHEN** its viewer, member and admin act on any project
- **THEN** each is allowed and refused exactly what the tenant role allows and refuses

### Requirement: A hidden project does not exist for its reader

For an actor a project is hidden from, every reference to that project or one of its tasks SHALL be answered as not found with the message a reference naming nothing gets, and no refusal SHALL name the project.

#### Scenario: Reading a hidden task and a missing one

- **GIVEN** secret is hidden from bob
- **WHEN** bob reads secret-1, which exists, and secret-999, which does not
- **THEN** both answers are not found with the same shape

### Requirement: Listings and counts leave hidden projects out

Task listings, search, counts, tallies, next-page cursors, statistics, tags scoped to a project, templates, the trash count, the inbox, saved filter results, calendar feeds, CalDAV collections and tenant and bundle exports SHALL leave out every project hidden from the reader and its tasks.

#### Scenario: Counting and paging past a hidden project

- **GIVEN** secret holds 30 tasks and is hidden from bob, and ops holds 3
- **WHEN** bob lists every task 2 at a time
- **THEN** the total is 3 and following next_cursor reaches no task of secret

#### Scenario: Statistics and calendar

- **WHEN** bob reads tenant statistics and his calendar feed
- **THEN** neither counts nor lists a task of secret

### Requirement: Tokens follow their owner's grants within their scopes

A person's own token SHALL hold, in a project a grant decides, the grant's scopes that the token was minted with. An agent's token, a token issued by somebody else, a calendar feed and an app password SHALL only ever be narrowed by a grant.

#### Scenario: A read-only token stays read-only

- **GIVEN** ada holds manager on ops and her token carries task:read only
- **WHEN** the token edits a task in ops
- **THEN** it is refused as forbidden

#### Scenario: An agent is not raised

- **GIVEN** an agent token carrying task:read and a grant of member to the agent on ops
- **WHEN** the token creates a task in ops
- **THEN** it is refused as forbidden

### Requirement: Managing who may use a project

Reading a project's grants, setting or removing a grant, and restricting or opening a project SHALL need the manager role in the project or a tenant admin. A project-pinned token SHALL be refused them. Setting the role a subject already holds SHALL write nothing.

#### Scenario: A manager grants a member

- **GIVEN** ada holds manager on ops
- **WHEN** she grants bob viewer on ops
- **THEN** the grant is listed in ops' access and an audit entry project.grant names bob

#### Scenario: A member cannot grant

- **WHEN** the tenant member bob grants himself manager on ops
- **THEN** he is refused as forbidden and nothing is written

### Requirement: A manager cannot delete the project

Deleting a project SHALL need the tenant-wide `project:write` that a tenant admin holds; a manager grant SHALL NOT be enough. A token pinned to the project SHALL keep deleting it as before.

#### Scenario: A manager is refused deleting the project

- **GIVEN** the tenant member ada holds manager on ops
- **WHEN** she deletes ops
- **THEN** she is refused as forbidden and ops remains

### Requirement: A grant names an actor or a group

A grant subject SHALL be an actor's handle or identifier, or group:NAME. An unknown actor SHALL be not found, the system actor SHALL be refused as invalid, and removing a grant the subject does not hold SHALL be not found.

#### Scenario: Granting an unknown handle

- **WHEN** a manager grants nobody-here viewer on ops
- **THEN** the request is not found on the field subject

### Requirement: Group grants follow SCIM and single sign-on groups

A grant to group:NAME SHALL reach every member of the SCIM group of that name and every person a single sign-on provider named in that group at their last sign-in through it, matching names ignoring case. A sign-in SHALL replace the groups recorded from its provider.

#### Scenario: An SSO user gains access through a group

- **GIVEN** the restricted project ops grants group:Eng member
- **WHEN** ada signs in through a provider that names her in eng
- **THEN** she lists ops' tasks and may create one there

#### Scenario: Leaving the group at the provider

- **WHEN** ada signs in again and the provider no longer names eng
- **THEN** ops is hidden from her

### Requirement: Changes take effect at once

A change to a grant or a restriction SHALL apply to the subject's next request on the server that made it, and within five seconds on another server of the installation. The change SHALL be audited and SHALL emit project.access_changed in the same transaction.

#### Scenario: Removing a grant

- **GIVEN** bob reads the restricted project ops through his viewer grant
- **WHEN** a manager removes the grant and bob reads ops again
- **THEN** the read is not found

### Requirement: Tenant-wide administration needs every project

An actor some project is hidden from SHALL be refused administering webhooks and sync sources, a snapshot import, changing retention and reading the installation, because each reaches every project at once.

#### Scenario: A narrowed agent and webhooks

- **GIVEN** an agent token carrying webhook:admin and a restricted project it holds no grant on
- **WHEN** it lists webhooks
- **THEN** it is refused as forbidden
