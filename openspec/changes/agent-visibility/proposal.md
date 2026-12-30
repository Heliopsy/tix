# Agent visibility modes

## Why

Ceilings decide how sensitive a task may be before an actor stops seeing it. They do not let a tenant say
"this agent works the queue and nothing else" or "this agent only ever sees what it was handed". An agent
reading every ordinary task of a project is more context than most automated workers need, and every task
it reads is one a prompt injection or a leaked token can reach.

This is step 3 of the access-control roadmap. Step 1 added per-tenant feature flags and step 2 task access
levels with ceilings. Step 4 (`tix access explain`) explains a decision by walking the same rules; step 5
adds instance-level SSO providers.

## What Changes

- A visibility mode on agents and on API tokens, people's tokens included: `grant` (what grants and ceilings
  allow, as today), `claimable` (tasks open to a claim right now) and `assigned` (tasks assigned to the
  actor). Under both narrow modes the actor also sees the tasks it holds a live claim on and the tasks it
  created. An agent's mode and its token's mode both apply, so a token never widens its agent.
- The mode is enforced where step 2 enforces ceilings: the policy decision for one task, and a store
  predicate beside the ceilings predicate on every listing, count, facet, audit, event, webhook, export,
  inbox and link path. A task outside the mode answers exactly as an unknown reference. Claim-next only
  offers what the mode allows.
- Everything sits behind a new `agent-visibility` flag, experimental, off by default.
- Part a (this change's first pull request): the model, storage, the sight computation and enforcement,
  and a fix to step 2: a member ceiling written by an SSO or SCIM mapping now follows the person's current
  groups, recomputed at every sign-in and every SCIM group change, while a ceiling a tenant admin set by
  hand stays as set.
- Part b: the surfaces. Setting an agent's mode (its owner or a tenant admin), a token's at mint, kept on
  rotation; API, CLI, web, TUI and `whoami` reporting the caller's effective mode; audit entries worded in
  every catalog; docs.

## Impact

- One migration on both engines: `actors.visibility`, `api_tokens.visibility`,
  `tenant_members.ceiling_source`.
- `core.Actor` carries a `Sight`, never serialised. `authz.Resource` gains `Facts`. Task, audit and inbox
  filters, the claim-next row and the statistics query gain a `Sight`.
- Nothing changes for a tenant with the flag off, nor for an agent or token whose mode is `grant`.
