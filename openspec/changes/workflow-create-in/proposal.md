# Let a workflow say which states a new task may start in

## Why

A task can be created in any state of its workflow. `tix task add --status done`, a quick-add
`status:done` word or a POST with `"status": "done"` records finished work that never passed through
the flow, and it skips every rule a transition carries (`requires_comment`, `requires_scope`,
`requires_dependencies_done`). A team that wants work to go through review has no way to stop it.

## What Changes

- A workflow definition gains `create_in`, an optional list of state keys. Absent or empty keeps
  today's behaviour, so every existing workflow is unaffected.
- When set it must name defined states, each once, and include the initial state; `workflow put`
  refuses anything else and lists the states.
- Creating a task in a state the list does not name is refused as invalid (exit 2), naming the
  allowed states and suggesting `tix task mv REF STATE --hops`. The check lives in the service, so
  the CLI, quick add, HTTP, MCP, web, TUI and CalDAV all obey it.
- `tix task copy --keep-status` keeps the source's state only where the target starts tasks;
  otherwise the copy starts in the initial state.
- Moving a task between projects, snapshot and bundle import, task import from another tracker and
  sync keep the state the work already reached.
- The list is shown by `tix workflow get` (a CREATE IN column), edited in the browser's workflow
  editor, and listed in the TUI's project view. The web board drops the add field from columns a new
  task cannot start in, the quick-add box completes `status:` with only the allowed states, and its
  preview flags a refused one; the TUI's new-task prompt flags it too.

## Capabilities

### Modified Capabilities

- `workflows`: the `create_in` field and its validation.
- `task-management`: creating a task honours `create_in`.
- `web-tasks`: column add fields, quick-add completion and preview follow `create_in`.

## Impact

`internal/core` (field, `CanCreateIn`, `CreateStates`, `NotCreatable`, validation),
`internal/service` (task create, copy), `api/openapi.yaml`, `internal/output`, `cmd/task.go`,
`internal/web` (workflow editor, groups, quick add, `decide.js`, `filterbar.js`, `forms.js`),
`internal/tui`, `internal/i18n` (bg, de, fr), `docs/workflows.md`, `docs/features.md`, the tix skill.
tix-mobile needs no change to stay correct, since the server refuses the create and the app shows the
message; offering only allowed states in its status picker is a follow-up there.
