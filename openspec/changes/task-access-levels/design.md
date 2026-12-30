# Design

## The scale

Four levels, ordered, fixed in code (`core.AccessLevels`):

| Level | Rank | Meant for |
| --- | --- | --- |
| `public` | 0 | anything anyone with the project may read, including later read-only shares |
| `internal` | 1 | ordinary work, the default for a new task |
| `confidential` | 2 | work kept from viewers and from agents held below it |
| `restricted` | 3 | work only tenant admins and explicit grants reach |

The store keeps the rank as an integer, so "at or below a ceiling" is one comparison in SQL on both
engines. The API speaks the names. A fixed scale rather than tenant-defined labels keeps the query term,
the ceilings and the comparison the same everywhere, and leaves labels for a later step if anybody asks.

Existing tasks get rank 0 (`public`), so turning the flag on hides nothing. A project's default level
for new tasks (`projects.default_level`) is `internal`. A task created while the flag is off is `public`,
the same as a migrated one, so a tenant that turns the flag on later finds nothing hidden that it could
see the day before. A task created while the flag is on gets the project default, lowered to the
creator's ceiling there, so nobody creates a task they could not read back.

## Ceilings

Every way of holding access to a project carries a ceiling, the highest level it reaches.

- **Tenant role.** `tenant_role_ceilings (tenant_id, role, ceiling)` holds a tenant's default ceiling for
  `viewer` and `member`. Without a row, `viewer` reaches `internal` and `member` reaches `confidential`.
  `admin` has no row and reaches every level.
- **Member.** `tenant_members.ceiling` overrides the role's default for one person or agent. Step 5's SSO
  and SCIM group mappings write here, the way they write the role today. -1 means unset.
- **Project grant.** `project_grants.ceiling`, for a grant to an actor or to a group. -1 means the grant
  changes the role only and the subject keeps the ceiling it would have without the grant.
- **Token.** `api_tokens.ceiling` caps everything the token reaches. -1 means no cap of its own.

## The combination rule

The ceiling that decides in a project is chosen exactly the way the role that decides there is chosen
(`authz.ProjectStanding.ProjectRole`), then narrowed:

1. A tenant admin reaches every level in every project. Grants never narrow an admin.
2. Otherwise, in a project where a grant to the actor itself decides the role, that grant's ceiling
   decides; else, where a grant to one of its groups decides, the highest ceiling among the group
   grants on that project decides (the same "highest group wins" rule roles follow).
3. A grant without a ceiling, and a project no grant decides, take the actor's tenant ceiling: its
   member ceiling when set, else its role's default ceiling in the tenant.
4. A token is then held to the people it answers to (its issuer and its agent's owner), project by
   project, keeping the lower of the two ceilings, as `NarrowProjects` keeps the scopes both hold. An
   agent therefore never reaches a level its owner does not.
5. Finally a token's own ceiling, when set, caps every project, admin tokens included.

A restricted project nobody granted the actor stays hidden as before; its ceiling is irrelevant.

The result is `core.LevelCeilings{Default, Projects}`: the ceiling for any project not listed, and the
exceptions. It is computed with the project scopes, read through the same memo, and carried on the actor
(`Actor.Levels`, never serialised). It is nil when nothing narrows the actor (the flag is off, a tenant
admin's session, the system), which keeps every fast path that exists today.

## One decision point

`authz.Resource` gains `Level`. `Policy.Can` refuses any action on a resource whose level is above the
actor's ceiling in its project, with the same "not visible" refusal a hidden project gets, and the
service's `unseenTask` turns that into the not-found an unknown reference gets. `Actor.ReadsEveryProject`
is false while any ceiling is below `restricted`, so every action that reaches every project at once
(webhook and sync administration, snapshot import, retention, installation status) is refused to such
an actor, and every short cut that skips filtering because the caller "sees everything" stops short
cutting.

Lists cannot ask the policy row by row, so the store applies the same rule in SQL:
`level <= CASE project_id WHEN ? THEN ? ... ELSE ? END`, built once by
`sqlb.Builder.WhereWithinCeilings`. Every filter that carried `HiddenProjectIDs` now also carries
`Ceilings`, set beside it by the service from the actor.

Row-level security on PostgreSQL stays what it is in this repository, tenant isolation. A ceiling is a
property of a request, per project, and the tenant-scoped builder is where every query is built; putting
the per-project ceilings into a session setting would have to be parsed by a policy on every row, and
SQLite would still need the builder path. Both engines therefore enforce levels in the one builder
predicate, and the new table gets tenant isolation like every other.

## Records that outlive their task's level

Audit entries and events are about a task but are read without it. Each now carries the level of its
task (`audit_entries.access_level`, `events.access_level` and `events.task_id`), written in the same
transaction as the change, and rewritten for every entry and event of a task when its level changes.
Readers filter on the stored column, so the audit log, its facets and folds, the poll and event replay
never join `tasks`, and an entry whose task was purged keeps the level it last had. Entries about no task
carry 0 and are decided by their project as before.

## Links leave the task out

A linked task above the caller's ceiling is dropped from the link (parent, dependency, waiting-on, copied-from,
recurrence next, children and the dependency graph), exactly as a task in a hidden project already is, rather
than drawn as a placeholder. The dependency graph's own comment records why: a placeholder still tells the
caller that a task is there and how many there are. A task that waits on a hidden one still reads as blocked,
since its own state is the caller's to see.

## The flag

`task-access-levels`, stage `experimental`, default off. While it is off for a tenant the ceilings are
nil, so no predicate is added and no refusal made; `level` is left off every task in every answer.
Stored levels and ceilings are never cleared, so turning the flag off and on again returns to exactly
the same visibility: nothing is lost, and because the off state shows everything it showed before the
feature existed, nothing is exposed that the tenant had not already exposed before turning it on.

## Read path inventory

Every reader-facing path that returns or counts tasks, or records about them, and how it is held to the
ceilings. "Policy" means the path already authorizes each task through `authorizeTask`, which now passes
the task's level; "filter" means the store query carries `Ceilings`.

| Category | Paths | Covered by |
| --- | --- | --- |
| Direct fetch | `GetTask`, edit, transition, claim, release, move, copy, star, snooze, delete, restore, by ID or ref | policy; refusal becomes not found |
| Listings and search | `ListTasks` (board, list, search, `q` and the query language), `SeekTask`, page numbers | filter on `TaskFilter` |
| Counts | `CountTasks`, `TallyTasks` (totals, tallies, blocked and held counts), trash count | filter |
| Claim-next | `ClaimNextTask` | filter on `ClaimNextRow` |
| Statistics | `TaskStats` | filter on `StatsQuery` |
| Facets | task filter facets come from the tally and listing; tag counts per project; audit facets via `ListAuditValues` | filter |
| Saved filters and views | resolve to a `TaskFilter` and run through `ListTasks`; view lanes the same | filter |
| Activity and audit | `/api/v1/audit`, the task history, display, fold and facets all read `ListAudit` / `ListAuditValues` | filter on `AuditFilter` over `audit_entries.access_level` |
| Live events | WebSocket and SSE hub (`MayReceiveEvent`), poll and replay (`ReadEvents` through `PollEvents`) | `events.access_level` against the subscriber's ceilings; a far-end task in a payload is removed when hidden |
| Webhooks | enqueue at write time | an endpoint records its owner; the event is queued only when that person may see it. An endpoint with no owner, registered before owners were recorded, is held to `public` while levels are on until a tenant admin assigns one (part b) |
| Exports and bundles | task export, transfer export, bundle export | read through `ListTasks` with the caller's filter, then the policy per task |
| Calendar feeds and CalDAV | feed render and DAV collections list tasks through `ListTasks` as the feed's or password's owner | filter |
| MCP | generated from the HTTP API over the service | inherits every row above |
| Sync | sync sources are every-project actions | refused unless the actor reads every level |
| Inbox and notifications | `ListInbox`, `CountUnreadInbox`; a notification is not written for a recipient who cannot see the task | filter joins the task's level; recipients checked at write |
| Mentions | the mention notifies through the inbox | as inbox |
| Comments, artifacts, reactions | read through the parent task | policy |
| Task links | parent, children, tree, dependencies and dependents, copied-from, recurrence next, waiting-on | `TaskHomes` returns the level; a hidden end is dropped from the link the same way one in a hidden project is |
| Leases and snoozes | expired-lease and due-snooze lists shown to a caller | `withinPin` checks the level |

Housekeeping, retention, recurrence and lease sweeps run as the system actor and see every level, as
they must to keep working on hidden tasks.

## Part b: the surfaces

- `SetTaskLevel` (`PUT /api/v1/tasks/{ref}/level`, `tix task level`) needs `task.level`, which carries the
  scope a project manager holds and is decided by grants like `project.grant`, so a pinned token may not. The
  level is held to the caller's ceiling in the project. An agent may lower and never raise; a token's actor
  reads as an agent whoever it was minted for, so the stored actor's kind decides.
- `SetMemberCeiling` (`PUT /api/v1/members/{actorID}/ceiling`, `tix member ceiling`) is tenant administration.
  Role ceilings ride on `UpdateTenant` (`role_ceilings`), a project's default level on `UpdateProject`
  (`default_level`, which also needs `task.level` there), a grant's ceiling on `PutProjectGrant`, a token's on
  `CreateToken` (kept across rotation), and SSO and SCIM mappings carry a ceiling per group that sign-in and
  provisioning write as the member ceiling, the highest of the person's mapped groups.
- Every one of them is refused while the flag is off, and none may exceed the caller's own ceiling.
- The fields are serialised now and blanked by the service while the flag is off: tasks in `present`, which
  every returned task passes through, and audit snapshots in `mutation.Audit`, so the log does not record them
  either. The `level` filter term is dropped while off rather than refused, so a saved filter survives the flag
  being turned off.
- `setUserRole` deletes and re-adds the member row, so it now carries the member ceiling across; `PutProjectGrant`
  keeps an existing grant's ceiling when the input names none and clears it on an empty one.
- Webhooks: `PutWebhook` keeps the owner on update and takes `owner` to assign one. The queue holds an ownerless
  endpoint to `public` while the flag is on, and the listing marks it with `ceiling: public`.

## Not here

Part b: the `task.level` authorization action and `SetTaskLevel` (project manager or tenant admin, never
above the caller's own ceiling, never raised by an agent, audited and worded in every catalog); a level on
create and edit; the `level:` query term and `--level` filter; ceilings on grants, role defaults, members,
tokens, SSO role-map entries and SCIM group mappings over the API, CLI, web and TUI; the level badge and
picker; `docs/access-levels.md`. Step 3 adds agent visibility modes on top of the same `LevelCeilings`;
step 4 explains a decision by walking the same combination rule; step 5 maps instance-level provider
groups onto member ceilings.
