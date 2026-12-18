# Tasks

## Spec

- [x] Proposal, design and delta specs

## Core and store

- [x] Canonical audit kind list with labels, nouns and actions, guarded by a test over the service source
- [x] `task_id` column, backfill and indexes
- [x] `AuditFilter` subject types, projects, tasks, action prefixes, exclusions, expression, display
- [x] Shared predicate builder for both engines, with store tests

## Service and API

- [x] Parse, resolve and answer the expression in the service
- [x] `GET /api/v1/audit` parameters and `display`
- [x] `AuditFacets` and `GET /api/v1/audit/facets`
- [x] Presentation in `internal/activity`, returned as `display`

## Surfaces

- [x] CLI `tix audit ls` sends the filter whole; `--project`, `--task`, `--display`; `tix audit facets`
- [x] Web Activity carries `filter=` and suggests from facets
- [x] Bulgarian, German and French labels
- [x] Docs: audit-log, filtering, web-ui, skill
- [x] `just openapi`
