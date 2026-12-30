# Design

## The modes

A mode narrows what an actor sees inside what its grants and ceilings already allow. It never widens
anything. Three modes, fixed in code (`core.VisibilityModes`):

| Mode | Sees |
| --- | --- |
| `grant` | whatever grants and ceilings allow, as before this change; the stored default |
| `claimable` | tasks open to a claim right now, the tasks it holds a live claim on, and the tasks it created |
| `assigned` | tasks assigned to it, the tasks it holds a live claim on, and the tasks it created |

Precise definitions, all read from the task row and nothing else:

- **Holds a live claim**: `claimed_by_actor_id` is the actor and `lease_expires_at` is after now. A claim
  taken on the actor's behalf (`tix claim next --actor`, `claim task --actor`, the "hand to an agent" flow)
  makes the actor the holder, which is what "delegated to it" means in this model. A lapsed lease holds
  nothing, exactly as `Task.ClaimedAtTime` reads it.
- **Created**: `creator_actor_id` is the actor. This is the read-back rule: an agent under any mode may
  still create tasks when its scopes allow, and always reads back what it made, including a subtask it
  splits off or a follow-up it files. The alternative (visible only if assigned to it) would answer a create
  with a task the creator can never fetch again, and break every client that creates and then reads.
- **Assigned**: `assignee_actor_id` is the actor.
- **Open to a claim**: the task is live (`deleted_at` empty), not finished (`completed_at` empty), held by
  no live lease, not snoozed (`snoozed_until` empty or past), and waits on no dependency that is itself live
  and unfinished. These are the columns `is:blocked`, `is:open` and the lease predicate already read. It is a
  property of the task, not of the caller: whether this caller may claim it is still its scopes' and grants'
  decision, so a read-only token under `claimable` sees the queue and cannot take from it.

`claim next` judges finished states by each workflow's terminal states, the claim's own rule, and the mode
by `completed_at`. The claim query applies both, so claim-next never hands out a task the mode hides, and a
task whose workflow changed under it is at worst not offered.

## Combining modes

An agent's own mode and the mode of the token it authenticated with both apply: the sight is the
intersection. `claimable` and `assigned` are not ordered (an assigned task may be blocked; a claimable one may
be unassigned), so "the narrower of the two" has no answer, and taking either one alone would let a token
see tasks its agent's mode hides. With both, the actor sees what it holds or created, and the assigned tasks
that are open to a claim. `whoami` reports that as `claimable+assigned`.

A person has no mode of their own; their tokens may carry one. A session, an SSH key and the database shell
are never narrowed by a token mode. The system actor is never narrowed.

The result is `core.Sight{TenantID, ActorID, Claimable, Assigned, Now}`, computed with the project scopes and
ceilings, read through the same memo (`accessIn`), carried on the actor (`Actor.Sight`, never serialised) and
nil when nothing narrows. `Now` is stamped each time the sight is attached to a request's actor, so a lease
or a snooze is judged at request time rather than when the memo was filled. A narrowed sight makes
`ReadsEveryProject` false, so every every-project action refuses a narrowed actor and every short cut that
skips filtering for an actor who "sees everything" stops short cutting, as ceilings do.

## One rule, two readers

The rule lives in one place per reader:

- `sqlb.SightPredicate(idCol, sight, timeArg, optional)` for SQL: `idCol IN (SELECT st.id FROM tasks st WHERE
  st.tenant_id = ? AND (held OR created OR (modes)))`, built from `sqlb.HeldCondition` and
  `sqlb.ClaimableCondition`. It is a subquery on the task's id, so the same predicate filters tasks, audit
  entries, inbox items and a parent link alike; with `optional` a row about no task passes and is decided by
  its project, as before. The dependency check nests `EXISTS` inside `EXISTS` so both engines drive it from
  `task_deps` by its index.
- `core.Sight.Admits(core.SightFacts)` for one task in Go. The facts come from `core.FactsOf(task, now)` for a
  task already loaded, or from `store.TaskFacts(ids)`, which reads the holder and the claimable flag through
  the same `HeldCondition`/`ClaimableCondition` fragments.

The store tests on both engines build a task in every state (open, assigned, held by the actor, held by
another, lapsed, snoozed, woken, finished, trashed, blocked, waiting on a finished task, created by the
actor) and require the listing, `TaskFacts` + `Admits`, and `FactsOf(GetTask)` + `Admits` to agree for each
mode and their combination.

## Enforcement points

The same places step 2 uses for ceilings:

- **Policy.** `authz.Resource.Facts`; `Policy.Can` refuses an action on a task its sight does not admit with
  the same "not visible" refusal, and `unseenTask` turns it into the not-found an unknown reference gets.
  `authorizeTask`, claim and reclaim fill the facts. Creating a task names no task resource and is allowed by
  scopes as before.
- **Filters.** `TaskFilter.Sight`, `AuditFilter.Sight`, `InboxFilter.Sight`, `StatsQuery.Sight`,
  `ClaimNextRow.Sight`, and a `sight` beside `ceilings` on `CountTrashed`, `CountUnreadInbox` and
  `ListAuditValues`. Each is set by the service from the actor beside the ceilings.

The step 2 read path inventory, with how each row is held to the sight:

| Category | Covered by |
| --- | --- |
| Direct fetch and every action on one task | policy; refusal becomes not found |
| Listings, search, page numbers, saved filters, views | `TaskFilter.Sight` |
| Counts, tallies, trash count | `TaskFilter.Sight`, `CountTrashed` |
| Claim-next | `ClaimNextRow.Sight` |
| Statistics | `StatsQuery.Sight` |
| Audit log, task history, folds and facets | `AuditFilter.Sight` on `audit_entries.task_id`, `ListAuditValues` |
| Poll, replay and in-process subscriptions | `eventsInSight` reads `TaskFacts` for each batch |
| Live WebSocket and SSE hub | `TaskFactsReader` on the hub's reader, once per task event, then `Admits` per connection |
| Webhooks | the endpoint owner's own mode, when the owner is an agent; facts read in the writing transaction |
| Exports and bundles | `ListTasks` with the sight, and the export scope checks `AdmitsTask` |
| Calendar feeds, CalDAV, MCP | through `ListTasks` and the policy |
| Inbox and its unread count | `InboxFilter.Sight`, `CountUnreadInbox`, and an item fetched by id |
| Task links (parent, deps, waiting-on, copies, recurrence, tree) | `rootOnly` on the parent, `sightKeeps` in `hideUnreadableNames`, `AdmitsTask` in `readableTree` |
| Parent term of a filter, audit task terms | `AdmitsTask` beside the ceiling check |

Audit entries and events are judged by their task as it stands now, not as it stood when they were written.
That is the point of a mode: once a task leaves an agent's queue, its history leaves with it, and when a
task is assigned to the agent its history arrives with it. A purged task admits nothing to a narrowed actor.

Webhooks carry no token, so only an agent owner's own mode applies. The facts are read inside the writing
transaction, so they see the change being made.

## The flag

`agent-visibility`, stage `experimental`, default off. While it is off the sight is nil for everyone and the
stored modes are ignored. Modes are never cleared, so turning the flag off and on again restores exactly the
same narrowing. The flag is independent of `task-access-levels`.

## Who sets a mode (part b)

- An agent's mode: its owner, or a tenant admin (`token:admin` holders who are not the owner cannot). Audited
  as `agent.visibility`. A person cannot be given a mode; their tokens can.
- A token's mode: chosen at mint (`CreateTokenInput.Visibility`), kept on rotation, never edited. A token held
  to a mode other than `grant` mints only tokens held to the same mode, so a narrowed credential cannot mint a
  wider one for its own actor.
- `whoami` carries `visibility`, the caller's effective mode, while the flag is on.

## Mapped ceilings follow groups

Step 2 wrote the highest mapped ceiling as the member ceiling at sign-in and SCIM change, and never lowered or
cleared it. `tenant_members.ceiling_source` now records what wrote a member's ceiling: empty for a tenant
admin by hand, `scim` for SCIM group mappings, `sso:<provider id>` for a provider's ceiling mapping.
`followMapping` decides each recomputation:

1. A ceiling set by hand stays as set. Clearing it by hand hands the member back to the mappings.
2. Otherwise the mapped ceiling, when the person's current groups map one, replaces whatever a mapping wrote.
3. When their groups map none, a ceiling written by this same source is cleared; one another source wrote is
   left to that source.

It runs at every SSO sign-in (from that provider's mapping, even when the provider maps no ceiling any more,
so removing a mapping drains what it gave) and at every SCIM change that touches a member's groups or the
mappings. A role change keeps the ceiling and its source. Ceilings mapped before this change have no source
and read as set by hand, since nothing records which were mapped; a tenant admin clears them once with
`tix member ceiling ACTOR none` to hand them back to the mappings.

## Not here

Explaining a decision (step 4) and instance-level providers (step 5). Modes on SSH keys and sessions: a person
narrows a credential by minting a token with a mode. A per-project mode: a token pinned to a project already
narrows by project.
