# Dependency graph around a task

## Why

The task screen lists only what a task waits on, one step away. Nothing shows what waits on the task, or
how far a chain of dependencies runs in either direction, so finding out why a release is held up means
opening tasks one by one.

## What changes

- New service operation `DependencyGraph(ref)`: every task the task waits on and every task that waits on
  it, each followed transitively, as nodes (ref, title, status, category, finished, waiting, layer) and the
  edges between them. Capped at 200 tasks and reported truncated past that.
- Tasks the caller cannot read and deleted tasks are left out, and the walk does not pass through them.
- A store query for the edges arriving at a task, in both engines.
- `GET /v1/tasks/REF/deps/graph`, so MCP gains a tool too, and `tix dep graph REF`.
- The task screen gets a small Graph button beside the Dependencies heading, opening
  `/tasks/REF/deps/graph`: a layered SVG drawn on the server, upstream to the left, the task in the middle,
  downstream to the right, with a text list of every edge.
