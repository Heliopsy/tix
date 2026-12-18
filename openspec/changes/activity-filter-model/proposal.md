# One activity filter, answered by the server

## Why

Filtering the activity log behaved differently on every surface. The CLI parsed an expression, pushed
part of it to the store and scanned up to eight pages on the client for the rest; the API took only
structured parameters with no negation, no project, no task and no action prefix; the browser and
tix-mobile each kept their own list of kinds and their own way of turning an entry into a sentence. The
kind list missed most of what the service records, so whole classes of entries could not be picked.
A task's comments and artifacts could not be found from the task. Any client wanting a readable row had
to copy the web package's verb and field tables.

## What Changes

- `internal/core` holds the one list of audit kinds, with label, noun and the actions each records. A
  test parses the service and fails when it records a kind or action the list lacks.
- `audit_entries` gains `task_id`, backfilled for tasks, comments and artifacts, and indexes on it and on
  the token name. Every entry carries `task_id` on the wire.
- `core.AuditFilter` gains `subject_types`, `project_ids`, `task_ids`, `filter` (the expression), an
  exclusion block, action prefixes (`task.*`) and `display`. The store answers all of it in one query.
- The activity expression gains `project:`, `task:`, `since:`, `until:`, action prefixes and negation of
  every term; the server parses and resolves it (keys, refs, handles, `me`) and answers it whole.
- `GET /api/v1/audit` takes `filter`, repeatable `subject_type`, `project`, `task`, handles in
  `actor_id`, and `display=true`.
- `GET /api/v1/audit/facets` (`tix audit facets`) lists kinds, every action with a label, channels,
  surfaces, token names and actors.
- The row presentation moves from `internal/web` to `internal/activity` and is returned as
  `display` on each entry, with the task, project and actor named under `audit:read` alone.
- CLI: `tix audit ls` sends the expression to the server and reads one page; new `--project`, `--task`,
  `--display`, repeatable `--subject-type`.
- Web: Activity carries `filter=` in its links and suggests tokens and actions from the facets.

## Impact

- Affected specs: audit-log, http-api.
- Migration `20261218094101_audit_task.sql`.
- Clients: tix-mobile can drop its own kind list and sentences in favour of facets and `display`.
