# Tasks

## Spec

- [x] Proposal, design and delta specs

## Core and service

- [x] `create_in` on `WorkflowDefinition`, `CanCreateIn`, `CreateStates`, `NotCreatable`
- [x] Validation on workflow put, with tests
- [x] Task create refuses an unlisted status; copy with `keep_status` falls back to the initial state
- [x] Service tests: refusal, move, copy and task import exemptions
- [x] `just openapi`, HTTP test for the refusal and its details

## CLI and TUI

- [x] CREATE IN column in the workflow table; `task add --status` help and exit code
- [x] CLI test: straight to done exits 2
- [x] TUI project view lists `new tasks in`; the new-task prompt flags a refused status

## Web

- [x] Workflow editor field, kept when a post leaves it out
- [x] Column and group add fields only where a new task may start
- [x] Quick-add `status:` completion and preview chip, with node and Go tests
- [x] Bulgarian, German and French strings

## Docs

- [x] `docs/workflows.md` section with an example, `docs/features.md` quick-add table, the tix skill
