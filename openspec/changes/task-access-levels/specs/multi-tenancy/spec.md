## ADDED Requirements

### Requirement: Task access levels

Every task SHALL carry one access level of the fixed scale `public` < `internal` < `confidential` <
`restricted`. A task stored before levels existed, and one created while the `task-access-levels` flag is
off, SHALL be `public`. A task created while the flag is on SHALL take its project's default level, which
starts at `internal`, lowered to the creator's ceiling in that project.

#### Scenario: Existing tasks stay visible

- **WHEN** a tenant turns `task-access-levels` on
- **THEN** every task created before reads as `public` and nobody loses sight of one

#### Scenario: A new task follows the project default

- **WHEN** a member creates a task in a project whose default level is `restricted`
- **THEN** the task is `confidential`, the member's ceiling, and the member can read it back

### Requirement: Ceilings per way of access

The tenant role, a member's own ceiling, a project grant and an API token SHALL each carry a ceiling. Without
a tenant setting `viewer` SHALL reach `internal` and `member` `confidential`; a tenant admin SHALL reach every
level. A grant without a ceiling SHALL keep its subject's tenant ceiling.

#### Scenario: Default role ceilings

- **WHEN** levels are on and a task is `confidential`
- **THEN** a member reads it and a viewer does not

### Requirement: Ceilings combine like grants

In a project the actor's own grant SHALL decide the ceiling, else the highest ceiling among grants to its
groups there, else its tenant ceiling. A token SHALL be held, project by project, to the lower of its own
answer and that of each person it answers to, then to its own ceiling when set.

#### Scenario: An agent never reads above its owner

- **WHEN** an agent's own ceiling is `restricted` and its owner is a viewer
- **THEN** a `confidential` task is missing for the agent's token

#### Scenario: A grant caps one project

- **WHEN** a member's grant on project A sets ceiling `internal`
- **THEN** a `confidential` task in A is missing for them and one in project B is not

### Requirement: A task above the ceiling is missing

A task above the caller's ceiling in its project SHALL be left out of every listing, search, count, tally,
statistic, claim-next, trash count, export, calendar feed, inbox and link, and naming it SHALL be answered with
the not-found an unknown reference gets.

#### Scenario: Direct fetch

- **WHEN** a member fetches a `restricted` task by its reference
- **THEN** the answer is the not-found an unknown reference of the same project gets

#### Scenario: Links leave it out

- **WHEN** a visible task depends on a `restricted` one
- **THEN** a member reading the visible task finds no dependency on it

### Requirement: Moving and copying keep the level in sight

A task SHALL NOT be moved or copied into a project where the caller's ceiling is below the task's level.

#### Scenario: A move is refused

- **WHEN** a member moves a `confidential` task to a project where their grant reaches `internal`
- **THEN** the move is refused as forbidden

### Requirement: The flag gates levels

While `task-access-levels` is off for a tenant, levels and ceilings SHALL be ignored. Turning it off SHALL NOT
change any stored level or ceiling, so turning it on again restores the same visibility.

#### Scenario: Off and on again

- **WHEN** a task is `restricted`, the flag is turned off and then on again
- **THEN** a member reads the task while the flag is off and not once it is on again

### Requirement: Changing a task's level

A project manager or a tenant admin SHALL change a task's level with `task.level`, to no level above their own
ceiling in the project. An agent SHALL lower a level and SHALL NOT raise one. The change SHALL be audited as
`task.level` and SHALL be refused while the flag is off.

#### Scenario: A manager at their ceiling

- **WHEN** a manager whose ceiling is `confidential` sets a task to `restricted`
- **THEN** the change is refused as forbidden and the level is unchanged

#### Scenario: An agent

- **WHEN** an agent's token raises a task from `public` to `internal`
- **THEN** the change is refused, and lowering a `restricted` task is allowed

### Requirement: Setting levels and ceilings

A task's level on create, a project's default level, and the ceilings of a grant, a tenant role, a member, a
token, an SSO role-map entry and a SCIM group mapping SHALL be settable while the flag is on, none above the
caller's own ceiling, and SHALL be refused while it is off.

#### Scenario: A level on create

- **WHEN** a member creates a task at `restricted` while their ceiling is `confidential`
- **THEN** the task is refused as forbidden

### Requirement: Re-granting keeps the ceiling

Granting a subject again SHALL keep the ceiling its grant holds unless the new grant names one, and changing a
member's tenant role SHALL keep their own ceiling.

#### Scenario: A role change

- **WHEN** a member with ceiling `public` is made a viewer
- **THEN** their ceiling is still `public`

### Requirement: Levels are shown only while on

While the flag is on, a task SHALL carry its `level`, a project its `default_level`, grants, members, tokens, SSO
and SCIM mappings their `ceiling`, a tenant its `role_ceilings`, and `whoami` the caller's `ceilings`. While it is
off none of them SHALL be shown, and a `level` filter term SHALL be ignored.

#### Scenario: Off

- **WHEN** the flag is off and a task is read
- **THEN** the answer carries no `level`
