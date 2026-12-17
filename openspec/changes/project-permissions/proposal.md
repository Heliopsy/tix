# Per-project permissions

## Why

A tenant role decides what a person may do in every project at once. A team that shares one tenant
cannot keep a project to the people working on it, cannot let a viewer write in the one project they
help with, and cannot stop a member deleting work in a project they only watch. Single sign-on and
SCIM already sort people into groups, but a group can only decide a tenant role.

## What Changes

- A project can be **restricted**: only tenant admins and the subjects of its grants see it.
  Everybody else is told it, its tasks and its events do not exist, the same way a project-pinned
  token is told about another project.
- A **grant** gives one actor (a person or an agent, by handle) or one group (`group:NAME`, matching
  SCIM groups and the groups a single sign-on provider names at sign-in) a fixed **project role** in
  one project: `none`, `viewer`, `member`, `maintainer` or `manager`. The role replaces what the
  tenant role gives in that project, upwards or downwards.
- A grant to an actor wins over its groups' grants; the highest group grant wins over the tenant
  role. Tenant admins are never narrowed. A project nobody restricted or granted anything on is
  decided by the tenant role alone, so existing tenants behave exactly as before.
- The decision lives in `internal/authz` and is reached through the service's single
  `authorize`, so the web, the HTTP API and MCP, the CLI, the terminal over SSH, the event stream,
  calendar feeds and CalDAV all follow it. Listings, counts, search, statistics, tags, templates,
  the trash count, the inbox, the audit log, exports and next-page cursors leave hidden projects out.
- A change to who may use a project takes effect on the subject's next request and closes their
  live event streams, which reconnect under what they may see now.
- New operations `GetProjectAccess`, `PutProjectGrant`, `RemoveProjectGrant` and
  `SetProjectRestricted`, on every surface: HTTP routes, MCP tools, `tix project access`,
  a People and access section on the project settings screen, and the terminal's project view.
  Each change is audited and announced as `project.access_changed`.
- A project read carries `restricted` and the reader's own `your_role`.

## Capabilities

### New Capabilities

- `project-permissions`: project roles, restriction, grants to actors and groups, how the
  effective role is decided, what hiding means, and how changes take effect.

### Modified Capabilities

- `auth`: the policy decides with project grants as well as scopes; tenant-wide administration that
  reaches every project is refused to an actor some project is hidden from.
- `http-api`: the access routes and the two new project fields.
- `cli`: `tix project access`.
- `web-ui`: People and access on the project settings screen, and affordances that follow the
  reader's project role.
- `tui`: hidden projects stay out of the terminal and its project view manages access.
- `event-stream`: hidden projects' events are withheld and a grant change closes affected streams.
- `audit-log`: entries record their project and are withheld with it.

## Impact

- `internal/core` (`ProjectRole`, `ProjectGrant`, `ProjectAccess`, `Actor.Projects`, four
  `ProjectService` methods, `Project.Restricted` and `Project.YourRole`), `internal/authz`,
  `internal/service`, both stores, one migration, `internal/httpapi`, `internal/client`,
  `internal/capability`, `api/openapi.yaml`, `cmd/`, `internal/web`, `internal/tui`, docs, the skill.
- One migration: `projects.restricted`, `project_grants`, `actor_sso_groups`, and
  `audit_entries.project_id` with a backfill.
