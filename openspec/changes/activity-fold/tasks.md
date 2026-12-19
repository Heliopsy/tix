# Tasks

## Spec

- [x] Proposal, design and delta specs

## API

- [x] `AuditFilter.Fold`, `AuditDisplay.Run` and `AuditRun` in `internal/core`
- [x] `Page.Runs` and `Page.Fold` in `internal/activity`, on `SameRun` and `RunSentence`
- [x] `ListAudit` folds in the caller's zone and reads ahead to finish the last run
- [x] `fold` query parameter, client and `tix audit ls --fold`
- [x] `api/openapi.yaml` regenerated, `docs/audit-log.md`

## Terminal interface

- [x] Read with `fold`, draw a run as one counted row, `enter` shows or folds its entries
- [x] Entries already held take a reread page's display
- [x] Help text and `docs/tui.md`

## Tests

- [x] `internal/activity`: runs break at the day and at `SameRun`, `Fold` marks runs of two or more
- [x] `internal/service`: a folded page finishes its run past the limit
- [x] `internal/httpapi`: `fold=true` marks runs
- [x] `internal/tui`: a run folds into one row and opens, a reread page grows a run
