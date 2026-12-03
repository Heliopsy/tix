# Say which dependencies are still open when a task is marked done

## Why

Moving a task to done while it still waits on open work is allowed, and should stay allowed: the
dependency may have been done another way, or the edge may be stale. But nothing says so. `tix task mv
default-3 done` prints `ok` while default-3 still waits on default-2, and the edge is only noticed later,
if at all.

## What changes

- A transition into a state that completes work (terminal, category done) answers the task with an
  additive `open_dependencies` list: reference, title and status of every task it depends on that is
  neither finished nor deleted and that the caller may read. Moving to a cancelled state never sets it.
- The move still succeeds. Nothing is refused and no exit code changes.
- The CLI prints `default-3 is done but still waits on default-2 (todo)` on stderr, once per affected
  task, unless `--quiet`, and carries the list in `-o json|yaml|ndjson`. `task bulk move` and `task mv
  --hops` do the same.
- `BulkOutcome` gains the same optional list.
- The web task screen, list tick box, board and bulk move add the sentence to the toast in the reader's
  language. The TUI adds it to its status line.
- HTTP and MCP carry the field on the task they already answer; `api/openapi.yaml` is regenerated.
