# Task access levels

## Why

Project grants decide who sees a project, but inside one project everybody who can read it reads every
task. Teams want a security incident, a personnel matter or a customer escalation in the same project as
the rest of the work without every member, every viewer and every agent reading it. Agents in particular
should be able to work a project's ordinary tasks without seeing the sensitive ones next to them.

This is step 2 of the access-control roadmap. Step 1 added per-tenant feature flags; this is the first
feature behind one. Later steps (agent visibility modes, `tix access explain`, instance-level identity
providers mapping groups to roles and ceilings) build on the ceilings introduced here.

## What Changes

- A fixed, ordered scale of task access levels: `public` < `internal` < `confidential` < `restricted`.
  Every task carries one. Existing tasks become `public`, the lowest, so nothing disappears when the
  feature is turned on. A project has a default level for new tasks, `internal` unless changed.
- Every way of holding access to a project carries a ceiling, the highest level it reaches: the tenant
  role (a per-tenant default ceiling for `viewer` and `member`; admins reach every level), a member's own
  ceiling, a project grant (to an actor or a group), and an API token. An agent's or token's ceiling never
  exceeds the person it answers to.
- A task above the caller's ceiling in its project is missing for that caller everywhere: direct fetch,
  listings, search, counts, tallies, statistics, claim-next, trash, the inbox, the audit log and its facets
  and folds, the event stream and its replay, webhooks, exports, calendar feeds, CalDAV, MCP, sync, links
  between tasks, comments and artifacts. A linked task the caller cannot see is left out of the link the
  same way a task in a hidden project already is.
- All of it sits behind the `task-access-levels` feature flag (stage `experimental`, default off). With the
  flag off the levels stored are ignored and never shown; turning it off and on again neither loses nor
  leaks a level.
- This change (part a) ships the model, the storage, the ceiling computation and the enforcement in the
  read path, with tests on both engines. Part b ships the surfaces that set levels and ceilings (the
  `task.level` action, API, CLI, query term, web, TUI, SSO and SCIM mapping ceilings).

## Impact

- One migration on both engines: `tasks.access_level`, `projects.default_level`, `project_grants.ceiling`,
  `tenant_members.ceiling`, `api_tokens.ceiling`, a `tenant_role_ceilings` table, and `access_level` plus
  `task_id` on `events`, `access_level` on `audit_entries`, `created_by` on `webhook_endpoints`.
- `core.Task` gains a level, not serialised until part b shows it while the flag is on. `core.Actor` carries its ceilings, never
  serialised. `authz.Resource` gains `Level`.
- Nothing changes for a tenant with the flag off, and nothing becomes hidden when it is turned on until a
  task is raised above somebody's ceiling.
