# Tasks

## Spec

- [x] Proposal, design and delta spec

## Service

- [x] `core.OpenDependency`, `Task.OpenDependencies`, `BulkOutcome.OpenDependencies`
- [x] Computed in `applyTransition` for a state that completes work, filtered by read access
- [x] Service tests: done warns, cancelled does not, finished and deleted dependencies do not count, bulk

## Surfaces

- [x] CLI `task mv`, `task mv --hops`, `task bulk move`: stderr unless quiet, field in structured output
- [x] Web toast on the task screen, list, board and bulk move, strings in every language
- [x] TUI status line
- [x] `just openapi`
