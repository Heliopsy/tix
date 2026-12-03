# task-transitions Specification

## Purpose

Works out, as a pure function of a workflow and a starting state, which states are reachable and by what route, so every surface offers the same moves.

## Requirements

### Requirement: Reachability is one answer the whole product shares

The domain SHALL provide, as a pure function of a workflow definition and a starting state, the routes
that reach every other state: the adjacent ones as a single hop and the ones reachable only through
another state as the sequence of states they pass through.

No surface SHALL compute reachability for itself.

#### Scenario: A state reachable only through another is offered as a route

- **WHEN** the workflow reaches a state only by passing through another
- **THEN** that state is offered, named with every state the route passes through and the number of
  moves it takes

### Requirement: The reachability walk is breadth first and bounded

The walk SHALL be breadth first, so an adjacent state is never offered as a detour, and SHALL terminate
on a workflow containing cycles. It SHALL drop an edge naming a state the definition does not declare,
and SHALL bound both the length of a route and the number of equally short routes it enumerates to one
state.

#### Scenario: An adjacent state is offered as one hop

- **WHEN** a state is reachable directly
- **THEN** it is offered as a single hop and never as a longer route to the same place

#### Scenario: A cycle does not walk forever

- **WHEN** the workflow contains a cycle, such as todo to doing and doing back to todo
- **THEN** the walk terminates and offers no state twice by the same route

### Requirement: A route is applied one ordinary transition per hop

The service SHALL apply a route by performing each hop as an ordinary transition, in order. Each hop
SHALL write its own domain rows, its own audit entry and its own outbox event in one transaction, exactly
as making those moves separately would.

A route of N hops SHALL write exactly N transition audit entries and emit exactly N transition events, in
the order the hops were applied, each naming the state it left and the state it entered. It SHALL write
nothing for a hop that did not happen.

#### Scenario: Three hops are three entries

- **WHEN** a route through three states is applied
- **THEN** the trail holds exactly three transition entries, in order, each naming its own from and to
- **AND** exactly three transition events are emitted, naming the same states in the same order

#### Scenario: One hop is one entry

- **WHEN** a route of a single state is applied
- **THEN** the trail holds exactly one transition entry, and no more

#### Scenario: A subscriber sees the journey

- **WHEN** a route through another state is applied and a subscriber is watching the stream
- **THEN** the subscriber sees one event per hop, and never a single event jumping to the last state

### Requirement: A route that stops part way reports where it stopped

When a hop after the first is refused, the service SHALL report a result rather than an error. The result
SHALL name the hops that were applied, the state it could not reach and why, and SHALL leave the task in
the state the last successful hop reached.

Exactly the hops that happened SHALL be written to the trail and the event stream, and none of the hops
that did not.

A route refused on its first hop SHALL be an error, because nothing happened.

#### Scenario: The middle hop is refused

- **WHEN** the second of three hops is refused by the workflow
- **THEN** the caller is told the task moved to the first state and then stopped, naming the state it
  could not reach
- **AND** the trail and the event stream hold exactly one entry and one event, for the hop that happened

#### Scenario: The first hop is refused

- **WHEN** the first hop of a route is refused
- **THEN** the call fails, and nothing is written to the trail or the event stream

### Requirement: An ambiguous destination is refused rather than decided

When a caller names a destination rather than a route, and two or more routes of the same length reach
it, the service SHALL refuse. It SHALL NOT choose one, including by any tie-break of its own.

The refusal SHALL name at least two of the competing routes and SHALL say that the caller is to name the
route they want.

A caller that names the route explicitly SHALL be served.

#### Scenario: Two equal routes are refused

- **WHEN** a destination is reachable by two routes of the same length and only the destination is named
- **THEN** the call is refused as invalid, the refusal names both routes, and nothing is written

#### Scenario: Naming the route resolves it

- **WHEN** the caller names one of those routes explicitly
- **THEN** the route is applied, hop by hop, and the trail records the states that route passed through

### Requirement: Every surface offers routes

The terminal interface, the command line, the HTTP API and the browser SHALL each offer moves to states
reachable through another state, not only to adjacent ones.

The terminal's transition picker SHALL list the adjacent states before the routes, so a single hop costs
the same one keystroke it costs today, and SHALL name the states a route passes through and how many
moves it is before it is applied.

#### Scenario: The terminal offers a route

- **WHEN** the transition picker is opened on a task whose workflow reaches a state only through another
- **THEN** that state appears in the picker, named with the states it passes through and its hop count
- **AND** the adjacent states are numbered first, so a direct move is still one digit

### Requirement: The command line finds and prints a route before it acts

The command line SHALL offer a switch on the move command that finds the route, prints it before acting,
and honours the existing dry-run switch by printing the route and writing nothing. Its machine-readable
output SHALL report the route found and the hops applied.

#### Scenario: The command line prints the route before acting

- **WHEN** the move command is asked for a status reachable only through another state, with the switch
- **THEN** the route is printed, and then applied one transition per hop

#### Scenario: A dry run writes nothing

- **WHEN** the same command is given the dry-run switch
- **THEN** the route is printed and reported as planned, and the task's state and trail are unchanged

### Requirement: The HTTP API accepts a route additively

The HTTP API SHALL accept a route additively, leaving the single-state form working unchanged, and SHALL
use the existing error envelope.

#### Scenario: The single-state API form is unchanged

- **WHEN** a client posts a single target status to the existing transition endpoint
- **THEN** it behaves exactly as before, with no route semantics applied

### Requirement: The browser offers routes on every screen its task list does

The browser's task detail screen and its board SHALL offer what its task list already offers. Dragging a
card between columns SHALL remain a single hop, because a drop names a destination and no journey.

#### Scenario: The task detail screen offers a route

- **WHEN** a task's detail screen is opened in a workflow that reaches `done` only through `doing`
- **THEN** its move control offers `done` by way of `doing`, naming the state the route passes through
- **AND** `doing` is still offered on its own

### Requirement: Multi-hop is an operation the capability registry names

The capability registry SHALL declare applying a route as an operation in its own right, with its own
bindings on the command line, the HTTP API, the browser and the terminal.

It SHALL NOT be recorded only as a capability of the single transition operation, because the registry
asserts that bindings exist and cannot see a difference in what bound surfaces offer.

#### Scenario: A surface that does not offer routes fails the build

- **WHEN** a surface binds no route operation and records no exemption for it
- **THEN** the parity tests fail

### Requirement: Finishing a task with open dependencies says which are open

A transition into a state that completes work SHALL succeed while the task depends on tasks that are
neither finished nor deleted, unless that transition requires done dependencies, and SHALL answer the
task with `open_dependencies`, the reference, title and status of each such task the caller may read.
The field SHALL be additive and set on no other answer.

#### Scenario: Done with an open dependency

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** default-3 is moved to done
- **THEN** the move succeeds and the task answered carries `open_dependencies` naming default-2, its
  title and status todo

#### Scenario: Finished and deleted dependencies do not count

- **GIVEN** default-3 depends on default-1, which is done, and on default-2, which is in the trash
- **WHEN** default-3 is moved to done
- **THEN** the task answered carries no `open_dependencies`

#### Scenario: A dry run reports the same list

- **WHEN** a dry run moves a task with an open dependency to done
- **THEN** the task answered carries the same `open_dependencies` and nothing is written

### Requirement: A cancelled task never warns about its dependencies

A transition into a cancelled state SHALL NOT set `open_dependencies`, whatever the task depends on.
Neither SHALL an import that sets a task's status directly.

#### Scenario: Cancelled with an open dependency

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** default-3 is moved to cancelled
- **THEN** the task answered carries no `open_dependencies`

### Requirement: A bulk move reports open dependencies per task

A bulk move SHALL report, on the outcome of each task it moved into a state that completes work,
the same `open_dependencies` the single move answers.

#### Scenario: One of two tasks still waits

- **GIVEN** default-3 depends on the open default-2, and default-4 depends on nothing
- **WHEN** default-3 and default-4 are bulk moved to done
- **THEN** both are applied, the outcome of default-3 names default-2, and the outcome of default-4
  carries no `open_dependencies`

### Requirement: Every surface shows the open dependencies as a notice

The command line SHALL print `REF is STATUS but still waits on DEP (DEP-STATUS)` on stderr, once per
task, unless `--quiet` is set, exit 0, and carry the list in structured output. The browser SHALL add
the sentence, translated, to the toast. References are named, never identifiers.

#### Scenario: The command line

- **GIVEN** default-3 depends on default-2, which is in todo
- **WHEN** `tix task mv default-3 done` runs
- **THEN** it exits 0 and stderr holds `default-3 is done but still waits on default-2 (todo)`
- **AND** with `--quiet` stderr holds nothing, and with `-o json` the outcome carries the list

#### Scenario: The browser

- **WHEN** a task with an open dependency is moved to done from its screen or the board
- **THEN** the toast says the task is done but still waits on the open dependency, in the reader's
  language

### Requirement: A transition that requires done dependencies refuses a task that still waits

A move across a transition that sets `requires_dependencies_done` SHALL be refused as a failed
precondition while the task depends on a task that is neither finished nor deleted, and nothing SHALL
be written. The same move across a transition without the rule SHALL behave as before.

#### Scenario: Refused with the rule

- **GIVEN** the `doing` to `done` transition requires done dependencies
- **AND** default-3, in doing, depends on default-2 in todo and default-5 in doing
- **WHEN** default-3 is moved to done
- **THEN** the move is refused with exit code 6 and
  `cannot move default-3 to "done": it still waits on default-2 (todo), default-5 (doing)`
- **AND** default-3 is still in doing

#### Scenario: Allowed without the rule

- **GIVEN** no transition requires done dependencies
- **WHEN** a task with an open dependency is moved to done
- **THEN** the move succeeds and answers `open_dependencies`

#### Scenario: Finished and deleted dependencies do not block

- **GIVEN** the transition to done requires done dependencies and the task depends only on a done task
  and a task in the trash
- **WHEN** the task is moved to done
- **THEN** the move succeeds

### Requirement: The refusal names only what the caller may read

The refusal SHALL name at most five open dependencies by reference and status, then count the rest.
An open dependency the caller may not read SHALL still block the move, and SHALL be counted as a task
the caller cannot see, never named.

#### Scenario: A dependency the caller cannot read

- **GIVEN** the transition to done requires done dependencies and default-3 depends on an open task in
  a project the caller cannot read
- **WHEN** the caller moves default-3 to done
- **THEN** the move is refused with `it still waits on 1 task you cannot see`, and the refusal holds
  neither the reference nor the title of that task

### Requirement: Every way of moving a task honours the rule

The rule SHALL be checked by every write that changes a task's status: a single move, each hop of a
route and its dry run, a bulk move, the web, the TUI, HTTP and MCP, a release naming a final status,
and CalDAV write-back. A bulk move SHALL report the refusal as that task's failed outcome and still move
the others. A dry run SHALL report the same refusal. CalDAV SHALL answer 403 with the sentence.

#### Scenario: Bulk move

- **GIVEN** the transition to done requires done dependencies, default-3 waits on open work and
  default-4 waits on nothing
- **WHEN** both are bulk moved to done
- **THEN** default-4 is moved and default-3's outcome is failed with the refusal

#### Scenario: Dry run

- **WHEN** a dry run moves a task that still waits across a transition requiring done dependencies
- **THEN** the dry run is refused with the same sentence

#### Scenario: The browser

- **WHEN** a task that still waits is moved across the rule from its screen
- **THEN** the page shows the refusal as an error and the task does not move
