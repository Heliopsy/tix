# Tasks

## 1. Spec

- [x] 1.1 Proposal, design with the combination rule and the read path inventory, delta specs

## 2. Part a: model, storage and enforcement

- [x] 2.1 `core.AccessLevel`, `core.LevelCeilings`, the `task-access-levels` flag, `Actor.Levels`, `authz.Resource.Level`
- [x] 2.2 Migration: task level, project default, grant, member and token ceilings, role ceilings table, levels on audit entries and events, webhook creator
- [x] 2.3 Store methods and the `CeilingsPredicate` builder on SQLite and PostgreSQL
- [x] 2.4 Ceilings computed with project scopes and memoised with them; tokens narrowed by the people they answer to
- [x] 2.5 Enforcement: policy, task filters, claim-next, statistics, trash, inbox, audit, events, webhooks, exports, links, move and copy
- [x] 2.6 Tests on both engines for every category in the inventory

## 3. Part b: surfaces

- [x] 3.1 `authz.ActionTaskLevel` and `SetTaskLevel`, audited and worded in every catalog
- [x] 3.2 `level` on tasks in the API while the flag is on; level on create; `--level` and `level:` query term
- [x] 3.3 Ceilings on grants, role defaults, members, tokens, SSO role-map entries and SCIM group mappings
- [x] 3.3a Re-granting keeps a grant's ceiling; a role change keeps the member's ceiling
- [x] 3.3b Webhook owners: kept across updates, assignable by a tenant admin; an ownerless endpoint is held to public while levels are on
- [x] 3.4 Web badge and picker, admin ceiling fields, TUI editing
- [x] 3.5 `docs/access-levels.md` and the tenancy, SSO, SCIM and agents docs
