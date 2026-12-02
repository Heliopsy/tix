## ADDED Requirements

### Requirement: Dependency graph around a task

The service SHALL return the dependency graph around a task: every task it waits on and every task that
waits on it, each followed transitively, as nodes carrying reference, title, status, state category,
whether the state is terminal, whether the task waits on unfinished work, and its layer, plus every edge
between two returned tasks.

#### Scenario: Both directions

- **GIVEN** A waits on B, and C waits on A
- **WHEN** the graph of A is read
- **THEN** it holds A at layer 0, B at layer -1 and C at layer 1, with edges A to B and C to A

#### Scenario: A diamond is placed by its longest chain

- **GIVEN** A waits on B and C, B waits on D, and C waits on B
- **WHEN** the graph of A is read
- **THEN** D is at layer -3 and every edge appears once

### Requirement: The dependency graph hides what the caller cannot read

The graph SHALL leave out deleted tasks and tasks the caller may not read, and the walk SHALL NOT pass
through them, so neither their references nor their existence are disclosed.

#### Scenario: A task in another project

- **GIVEN** a token confined to project infra, and infra-1 waiting on ops-1, which waits on infra-2
- **WHEN** the token reads the graph of infra-1
- **THEN** it holds only infra-1

### Requirement: The dependency graph is bounded

The graph SHALL hold at most 200 tasks, the nearest to the root first, and SHALL report itself truncated
when more are connected.

#### Scenario: A wide fan

- **GIVEN** 250 tasks waiting on A
- **WHEN** the graph of A is read
- **THEN** it holds 200 tasks and is marked truncated
