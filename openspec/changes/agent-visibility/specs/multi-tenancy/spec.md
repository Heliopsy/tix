## ADDED Requirements

### Requirement: Visibility modes

An agent and an API token SHALL each carry a visibility mode: `grant`, `claimable` or `assigned`, `grant` by
default. Under `claimable` the actor SHALL see only tasks open to a claim now; under `assigned` only tasks
assigned to it. Under either it SHALL also see the tasks it holds a live claim on and the tasks it created.
Modes SHALL only narrow what grants and ceilings allow.

#### Scenario: An assigned agent

- **WHEN** an agent's mode is `assigned` and a project holds a task assigned to it and one that is not
- **THEN** the agent lists only the task assigned to it

#### Scenario: A claimable agent follows the queue

- **WHEN** an agent's mode is `claimable` and another worker claims a task
- **THEN** that task is missing for the agent until the claim ends

### Requirement: A token never widens its agent

The modes of an agent and of the token it authenticates with SHALL both apply, the actor seeing only what
every mode that applies admits.

#### Scenario: Both modes apply

- **WHEN** an agent is `assigned` and its token `claimable`, and a task assigned to it waits on an unfinished
  dependency
- **THEN** the task is missing for that token

### Requirement: A creator reads back what it created

A task an actor created SHALL stay visible to it under every mode, and creating a task SHALL stay allowed by
scopes alone.

#### Scenario: Creating under assigned

- **WHEN** an agent under `assigned` creates a task assigned to nobody
- **THEN** the create succeeds and the agent reads the task back and finds it listed

### Requirement: Outside the mode is not found

A task outside the caller's mode SHALL be missing exactly as an unknown reference, on every path that reads,
counts or links tasks or records about them, and claim-next SHALL offer only tasks the mode admits.

#### Scenario: Fetching a task outside the mode

- **WHEN** an agent under `assigned` fetches an unassigned task by reference
- **THEN** it gets the same not-found an unknown reference gets

#### Scenario: Claim-next under assigned

- **WHEN** an agent under `assigned` asks for the next task
- **THEN** it is only handed a task assigned to it

### Requirement: Visibility behind a flag

Visibility modes SHALL sit behind the `agent-visibility` feature flag, experimental and off by default. While
it is off every stored mode SHALL be ignored, and none SHALL be cleared.

#### Scenario: Turning the flag off and on

- **WHEN** an agent is `assigned` and the flag is turned off and on again
- **THEN** the agent sees every task while it is off and only its assigned tasks once it is on

### Requirement: Mapped ceilings follow groups

A member ceiling an SSO or SCIM mapping wrote SHALL be recomputed from the person's current groups at every
sign-in and every SCIM group change, and cleared when no group maps one. A ceiling a tenant admin set by hand
SHALL stay as set.

#### Scenario: Leaving the last mapped group

- **WHEN** a person whose ceiling came from a SCIM group mapping leaves every mapped group
- **THEN** their member ceiling is cleared

#### Scenario: A ceiling set by hand

- **WHEN** a tenant admin set a person's ceiling and the person later signs in with a mapped group
- **THEN** the ceiling stays as the admin set it

### Requirement: Who sets a mode

Only an agent's owner or a tenant admin SHALL change an agent's mode, a person SHALL not be given one, and a
token's mode SHALL be set when it is minted and kept on rotation. A token held to a mode SHALL mint only
tokens held to the same mode. Each change to an agent's mode SHALL be audited as `agent.visibility`.

#### Scenario: Somebody else's agent

- **WHEN** a member who does not own an agent sets its mode
- **THEN** the change is refused as forbidden

#### Scenario: Rotation keeps the mode

- **WHEN** a `claimable` token is rotated
- **THEN** the new token is `claimable`

### Requirement: The caller's effective mode

`whoami` SHALL report, while the flag is on, the mode the caller's agent and token leave it: `grant`,
`claimable`, `assigned` or `claimable+assigned`.

#### Scenario: Both modes apply

- **WHEN** an agent under `claimable` asks `whoami` through a token under `assigned`
- **THEN** it is told `claimable+assigned`
