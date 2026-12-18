# The terminal Activity view reads the stored log

## Why

The terminal Activity view only ever showed the live tail of the session, at most 200 events, and its
filter ran over that tail alone. It refused `project:`, `task:`, `since:` and `until:`, so the one
question people bring to an activity screen, what happened on this project or this task, could not be
asked there at all. Its lines were the `tix watch` reduction rather than the sentences the web and the
API now return, and the filter bar gave no hint of what a key could take.

## What Changes

- For a reader who may read the audit log, Activity reads the newest page of the stored log with the
  expression in force, answered whole by the server (`ListAudit` with `filter` and `display`), and reads
  older pages by keyset cursor as the reader reaches the top.
- Live events no longer draw lines of their own there: an event the filter could select reads the newest
  page again and adds the new entries. Kind, channel, token and a listed project key are checked locally
  first; everything else is left to the server. Pause holds those reads back.
- Opening Activity from a board or project settings starts as `project:KEY`, from a task as `task:REF`.
  The start menu's Watch row sets `project:KEY` the same way.
- The filter is drawn above the rows as styled terms; a server refusal is drawn under it.
- Rows read like the web: time, actor, the server's sentence, project key in its colour, channel; the
  selected entry's detail is drawn below the rows; `^` copies the entry as JSON.
- The filter bar completes keys and then values from the audit vocabulary and `AuditFacets` (actors as
  `@handle`, tokens) plus the listed projects, with `tab`.
- `AuditFacets` gains its TUI binding on the activity view.
- A reader with `event:subscribe` and no `audit:read` keeps the live tail as before.

## Impact

- Affected specs: tui.
- Code: `internal/tui` (activity view, filter bar, help), `internal/capability/registry.go` (TUI binding).
- Docs: `docs/tui.md`.
- No HTTP or store change; the web screen is changed separately.
