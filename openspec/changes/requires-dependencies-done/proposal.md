# Let a transition require its task's dependencies to be done

## Why

Dependencies are advisory: moving a task to done while it still waits on open work succeeds and only
warns (`open_dependencies`). Some teams want the opposite for some edges, such as a release that must
not ship before the work it depends on, and today they have no way to say so.

## What changes

- A workflow transition gains `requires_dependencies_done`, additive and off by default, next to
  `requires_comment` and `requires_scope`.
- A move across such a transition is refused as a precondition (exit 6) while the task depends on a
  task that is neither finished nor deleted. The refusal names each open dependency the caller may
  read by reference and status, at most five, then says how many more there are and how many the
  caller cannot see: `cannot move default-3 to "done": it still waits on default-2 (todo), default-5
  (doing)`.
- Without the rule nothing changes: a move to done still succeeds with the `open_dependencies` warning.
- Every write that moves a task goes through the same check: single moves, each hop of a route and its
  dry run, bulk moves (a per-task failed outcome), the web, the TUI, HTTP and MCP, a release that sets a
  final status, and CalDAV write-back, which answers 403 with the sentence.
- The web lanes lock a tick or status move that would cross the rule for a blocked task, the board
  compares the rule when deciding two workflows are one, and the TUI project view lists it.
