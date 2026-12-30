# Tasks

## 1. Spec

- [x] 1.1 Proposal, design with the mode definitions and the enforcement inventory, delta specs

## 2. Part a: model, storage and enforcement

- [x] 2.1 `core.VisibilityMode`, `core.Sight`, `core.SightFacts`, the `agent-visibility` flag, `Actor.Sight`, `authz.Resource.Facts`
- [x] 2.2 Migration: agent and token modes, the source of a member ceiling
- [x] 2.3 Store methods, `SightPredicate`, `ClaimableCondition` and `TaskFacts` on SQLite and PostgreSQL
- [x] 2.4 Sight computed with project scopes and ceilings, memoised with them, judged at request time
- [x] 2.5 Enforcement: policy, filters, claim-next, stats, trash, inbox, audit, events, hub, webhooks, exports, links
- [x] 2.6 Mapped member ceilings follow current groups at SSO sign-in and SCIM changes
- [x] 2.7 Tests on both engines, the listing, the facts and the loaded task held together

## 3. Part b: surfaces

- [ ] 3.1 `SetAgentVisibility` (owner or tenant admin), audited and worded in every catalog
- [ ] 3.2 `visibility` on `CreateTokenInput`, kept on rotation, a narrowed token mints only its own mode
- [ ] 3.3 API and openapi, CLI `--visibility` on agent create and edit and token create, whoami
- [ ] 3.4 Web agent and token screens, TUI
- [ ] 3.5 `docs/agents.md`, `docs/access-levels.md`, the skill
