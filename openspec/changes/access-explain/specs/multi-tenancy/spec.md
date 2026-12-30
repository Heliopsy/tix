## ADDED Requirements

### Requirement: Explaining an access decision

The service SHALL answer whether a subject may perform an action on a task or a project with the verdict
the real request would get (allowed, refused, or hidden as not found) and an ordered list of the factors
that decided it, naming the first factor that refused and what would change it.

#### Scenario: A ceiling hides a task

- **WHEN** a tenant admin explains `task.read` for a member whose ceiling on project OPS is `internal` on a
  `confidential` task there
- **THEN** the verdict is hidden and the refusing factor is the level, naming the member's ceiling, where it
  came from, and a grant with ceiling `confidential` on OPS as what would change it

#### Scenario: A grant through a group

- **WHEN** a person sees a restricted project only through a grant to a group a single sign-on provider
  named for them
- **THEN** the explanation names the group grant and the provider the group came from

### Requirement: The explanation is the enforcement

The verdict of an explanation SHALL be computed by the same subject resolution, access computation,
policy and claim requirement as the request it explains, so for every subject, target and action it SHALL
equal the outcome of performing the action.

#### Scenario: Explain agrees with the request

- **WHEN** a subject is explained for an action on a task and then performs it
- **THEN** an allowed verdict succeeds, a hidden verdict answers not found and a refused verdict answers
  forbidden

### Requirement: Who may explain whom

Anybody SHALL explain their own access. Explaining another subject SHALL need a tenant admin, a manager of
the target's project, or the owner of the agent being explained, and SHALL be audited as `access.explain`.

#### Scenario: A member explains a colleague

- **WHEN** a member who manages no project explains another member
- **THEN** the request is refused and nothing is audited

#### Scenario: An owner explains its agent

- **WHEN** a person explains an agent they own on a task they can read
- **THEN** the explanation is answered and audited as `access.explain`

### Requirement: An explanation leaks nothing

An explanation SHALL answer not found, with no trace, for a target the caller cannot read themselves,
exactly as for a reference naming nothing, whoever the subject is.

#### Scenario: Explaining yourself on a hidden task

- **WHEN** an agent explains its own access to a task above its ceiling
- **THEN** the answer is the not-found an unknown reference gets

#### Scenario: Explaining somebody else on a task you cannot read

- **WHEN** a project manager explains a tenant admin's access to a task above the manager's own ceiling
- **THEN** the answer is not found
