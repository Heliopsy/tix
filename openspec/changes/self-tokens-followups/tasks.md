# Tasks

## 1. Spec

- [x] 1.1 Proposal and delta specs; `openspec validate self-tokens-followups --strict` passes

## 2. Rotation by name

- [x] 2.1 Rotation by name resolves by precedence: own, owned agents, unowned agents, others only with `--actor`
- [x] 2.2 Tests: a squatted name resolves to the admin's token, `--actor` reaches the member's, same-rank ambiguity refused

## 3. Renaming a handle

- [x] 3.1 `RenameActor` with audit and event, `SetActorHandle` on both engines
- [x] 3.2 HTTP route, registry entry, `just openapi`, MCP picks it up
- [x] 3.3 `tix actor rename` and `tix user rename`; the handle field on the terminal people edit form, with agents recorded as a limitation
- [x] 3.4 Rename on the actor screen, Bulgarian, German and French strings
- [x] 3.5 The local and sandbox refusals name the command
- [x] 3.6 Tests: service, HTTP, browser, and a person on `local` renamed then the command line working

## 4. Imports

- [x] 4.1 Owned agents never matched nor taken for placeholders
- [x] 4.2 `ext-` reserved on every creation path but the placeholder creator; pickers move it to `ext_`
- [x] 4.3 Tests for both

## 5. Docs

- [x] 5.1 docs/agents.md, docs/tenancy.md, docs/web-ui.md, docs/migrating.md, the skill and its plugin copy
