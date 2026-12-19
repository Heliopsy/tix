# Fold runs of work in the API and the terminal

## Why

The web Activity screen folds back-to-back work by one actor into one counted row (`activity.Page.SameRun`
and `RunSentence`), but `GET /api/v1/audit?display=true` and the terminal Activity view do not. The mobile
app ports `SameRun` and the run sentences client-side to fold the same way, and the terminal shows every
entry of a burst of work on its own line, so twenty token creations push everything else off the screen.

## What Changes

- `GET /api/v1/audit` takes `fold=true` (`AuditFilter.Fold`, `tix audit ls --fold`), which implies
  `display`. Every entry of a run of two or more carries `display.run`: `count`, `first_seq`, `last_seq`
  and `summary`, the run's sentence in the web's words. The page stays a flat page of entries, so a client
  that ignores `run` is unchanged, and a listing without `fold` is unchanged.
- A run never crosses a day in the caller's timezone. A folded page reads up to 100 entries past its limit
  rather than end inside a run, and its cursor resumes after them.
- The run logic stays in `internal/activity`: `Page.Runs` splits a page into runs and `Page.Fold` marks
  them, both built on `SameRun` and `RunSentence`.
- The terminal Activity view reads with `fold`, draws a run as one row with the run's sentence and
  `N entries`, and `enter` shows its entries under it or folds them again.

## Impact

- Affected specs: audit-log, tui.
- Code: `internal/core` (`AuditFilter.Fold`, `AuditDisplay.Run`, `AuditRun`), `internal/activity`,
  `internal/service`, `internal/httpapi`, `internal/client`, `cmd` (`--fold`), `internal/tui`.
- API: `api/openapi.yaml` gains the `fold` parameter and the `run` object. No existing field changes.
- Docs: `docs/audit-log.md`, `docs/tui.md`.
- The mobile app can drop its `sameRun` and run-sentence port by asking for `fold=true`.
