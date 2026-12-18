# Design

## Name and shape

`create_in` sits beside `initial` in the definition: `initial` is where a task with no status starts,
`create_in` is where one may start at all. A list of state keys rather than a flag per state keeps the
rule in one place a reader can scan, and mirrors how `initial` names a key. Empty means "any", so the
field is additive and omitted from JSON and YAML when unset.

The list must include the initial state. Without it a plain create, which picks the initial state,
would be refused, and no create could succeed without a status.

## Where it is enforced

In `createTask` in `internal/service/task.go`, after the existing "is a state of this workflow" check.
Every interactive and API path reaches it: CLI `task add`, quick add (web, TUI, `--parse`, the API's
`parse`), HTTP and MCP (generated from the same route), web forms and column add fields, the TUI
prompt, CalDAV (`davwrite.create` calls `CreateTask` with no status and then applies the client's
status as a move, which goes through transition rules), templates (`UseTemplate` copies without
keeping status, so the copy starts in the initial state).

The refusal is `invalid` on field `status`, with `details.create_in` listing the allowed states, so a
client can offer them.

## Paths that keep the state, and why

- **Task move to another project** (`applyMove`). The task exists and already reached its state in
  its old project. Forcing it back to the initial state would rewrite history and drop finished work
  into the queue. It is a relocation, not a creation.
- **Snapshot import** (`transfer.go`) and **bundle import**. These restore existing tasks, often a
  backup of this very tenant. Refusing them would make a backup unrestorable after `create_in` is set.
- **Task import from another tracker** (`taskimport.go`). The rows are existing work with a history
  elsewhere, and the import already makes the reader map every status explicitly; it is an admin
  migration, not a way to add new work.
- **Sync** (`sync.go`). It mirrors records that live in another system; the state is that system's.
- **Recurrence**. The next occurrence always starts in the initial state, which the list includes.

## Copy with --keep-status

A copy is a new task in the target project, so the rule binds it. `--keep-status` already falls back
to the initial state when the target has no state of that name; a state the target does not start
tasks in falls back the same way. The command does not fail, because the user asked for a copy and
gets one, just not a shortcut past the flow.

## Surfaces

- CLI: `tix workflow get`/`ls` table gains CREATE IN (`any` when unset). JSON and YAML carry the
  field as stored.
- Web editor: one text input, comma or space separated. A post that leaves the field out entirely
  keeps the stored list, so an older form cannot erase it.
- Web board and grouped list: a column's add field is drawn only for projects whose workflow starts
  tasks in that state; a project whose workflow the screen could not read is kept and the service
  decides.
- Web quick add: the suggestion blob carries each startable state with the projects that allow it;
  `status:` completes from it, filtered by the line's `+project` or the box's project. The preview
  asks with the box's project and marks a refused status chip with the allowed states.
- TUI: the project view lists `new tasks in`, and the new-task prompt flags a refused status for the
  open project before it is sent.
