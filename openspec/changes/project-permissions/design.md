# Design

## The model

A fixed ladder of project roles, each holding everything the one before it holds:

| Role | Adds |
| --- | --- |
| `none` | nothing: the project is hidden |
| `viewer` | `task:read`, `project:read`, `workflow:read`, `event:subscribe` |
| `member` | `task:write`, `task:transition`, `task:claim`, `comment:write`, `artifact:write`, `export` |
| `maintainer` | `task:delete`, `import` (task import into the project) |
| `manager` | `project:write` (the project, its fields, who may use it), `task:reclaim`, `task:approve` |

`viewer` and `member` hold exactly the project-level part of the tenant roles of the same name, so a
tenant role amounts to a project role without a table: viewer is `viewer`, member is `member`, admin
is never narrowed. The roles are scope sets rather than a new vocabulary, so the policy keeps
deciding by scope and every existing action needs no second mapping.

A project role, not an ACL: the owner asked for view, write, delete and manage, and a ladder of five
names covers them without a language to learn or to get wrong.

## Deciding the role

For an actor in a project, in order:

1. A tenant admin (by role, or by holding `tenant:admin`) is decided by its tenant authority alone.
2. A grant to the actor itself.
3. The highest grant to a group the actor is in.
4. `none` when the project is restricted.
5. Otherwise the tenant authority, unchanged.

A direct grant beats group grants so an admin can carve one person out of a group, in either
direction. Steps 2 to 4 are the only ones that read anything new; a tenant with no restricted project
and no grant reaches step 5 for everybody, which is today's behaviour.

## Tokens and other credentials

A session holds the role's scopes outright, so a grant raises a tenant viewer to member in one
project as well as narrowing a member to viewer.

A person's own token is narrowed today to what their tenant role grants. In a project a grant decides,
it holds the role's scopes that it was minted with, so a person's `*` token follows their grants and a
read-only token stays read-only. An agent's token, a token issued by somebody else, and a reader built
from a credential's ceiling (a calendar feed, an app password) are only ever narrowed: their authority
is what they were minted with, and a grant must not mint more.

A project-pinned token is still confined to its project first; a grant on its actor can only narrow
it further, and it may never change who may use a project (`project.grant` is not confinable).

## Where it is decided

`authz.Policy` stays stateless. The service reads an actor's standing (restricted projects, its
grants, its groups' grants) and the policy turns it into `core.ProjectScopes`: the scopes the actor
holds in each project a grant or restriction decides. `Can` consults it for every action a grant
decides (the project-confinable ones plus `project.grant`). Before a project is known, a confinable
action passes when the actor holds the scope somewhere, exactly as a pinned token already passes;
the service asks again with the project, as it must for pinned tokens.

The standing is read at `authorize`, the single enforcement point, and remembered per actor for five
seconds, like the second factor gate, so policy questions asked inside a transaction answer from
memory instead of waiting on a second connection. The memo is cleared in the process that changes a
grant, a restriction, a SCIM group or a sign-in's groups; another server of the installation catches
up within the five seconds. Helpers that only hold a transaction (`lookupProject`, the parent filter)
read the standing through it.

## Hiding

A hidden project answers like one that does not exist: `lookupProject` returns the store's own
not-found, a refused task becomes `task %q` not found, a refusal carries no project identifier.
Listings pass the hidden set to the store (`HiddenProjectIDs` on the task, project, template, stats,
inbox, audit and claim queries) so a page, its count and its cursor never hold or skip past a hidden
row. A root-only listing counts a task whose parent is hidden as a root, as for pinned tokens.

The event stream drops a hidden project's events and strips payload fields naming a hidden task. A
WebSocket's actor carries its project scopes; a `project.access_changed` event marks every connection
of its tenant to re-check the credential before writing its next event, and a changed set closes the
stream with a policy violation, so revocation reaches a live stream before any later event. The
direct subscription re-reads the standing when it sees the event.

## Audit entries

Audit entries had no project. They now record the project of the record they change, set where the
event already carried it, and the migration backfills tasks, comments, artifacts, projects, fields
and templates. An entry whose task was purged before the upgrade cannot be placed; it is marked `?`
and only a reader who sees every project reads it. This is the safe reading: the alternative leaks
the titles of purged tasks in a restricted project.

## Tenant-wide administration

A webhook or a sync source delivers every project's work, a snapshot import and a retention prune
write across every project, and reading the installation counts every project. None can be narrowed,
so an actor some project is hidden from is refused them. In practice only an agent token issued by an
admin can hit this; tenant admins are never narrowed. A tenant snapshot export, the bundle export and
the inbox are narrowed instead, since they can be.

Webhooks keep delivering every event: an endpoint is configured by a tenant admin and is not a person
reading.

## Single sign-on and SCIM groups

SCIM already stores groups and their members. Single sign-on read groups only to pick a tenant role
at sign-in. The groups a provider names are now stored per actor and provider at each sign-in
(`actor_sso_groups`), replacing the last set, so a grant to `group:eng` reaches SCIM members of eng
and people the provider put in eng. Like the role mapping, a change at the provider reaches tix at
the person's next sign-in through it. Group names match ignoring case.

## Who may manage access

`project.grant` needs `project:write` in the project: a tenant admin, or a `manager` grant. A manager
cannot delete the project (deletion still needs the tenant-wide `project:write`, which only admins
hold) and cannot narrow a tenant admin. Reading the grants needs the same authority, because grants
name people.

## Surfaces

- HTTP: `GET /api/v1/projects/{ref}/access`, `PUT /api/v1/projects/{ref}/restriction`,
  `PUT /api/v1/projects/{ref}/grants`, `DELETE /api/v1/projects/{ref}/grants/{subject}`. MCP derives
  its tools from them.
- CLI: `tix project access KEY`, `tix project grant KEY SUBJECT ROLE`, `tix project ungrant KEY
  SUBJECT`, `tix project restrict KEY` and `tix project unrestrict KEY`.
- Web: a People and access section on `/projects/{key}/settings`.
- TUI: hidden projects never reach it; the project view lists and changes grants.

## Alternatives not taken

- Filtering listings in memory: breaks keyset pages and cursors.
- Refusing the audit log to anybody some project is hidden from: simpler, but it tells them a hidden
  project exists.
- Putting the standing on the actor at authentication: every transport builds actors its own way,
  and a long-lived SSH session would keep a stale set.
