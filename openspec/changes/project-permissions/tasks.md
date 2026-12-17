# Tasks

## 1. Model and policy

- [x] 1.1 `core.ProjectRole`, `ProjectGrant`, `ProjectAccess`, `ProjectScopes`, `Actor.Projects`
- [x] 1.2 `authz`: `project.grant`, project scopes in `Can`, `ProjectScopes`, every-project actions
- [x] 1.3 Policy tests: role ladder, matrix, admin override, tokens narrowed or raised

## 2. Store

- [x] 2.1 Migration: `projects.restricted`, `project_grants`, `actor_sso_groups`, `audit_entries.project_id`
- [x] 2.2 SQLite and PostgreSQL grants, standing, hidden filters on every listing
- [x] 2.3 Migration test over existing rows

## 3. Service

- [x] 3.1 Standing read at `authorize`, memo, `lookupProject` and `unseenTask` hide
- [x] 3.2 Listings, stats, tags, trash, templates, inbox, audit, exports, claim-next
- [x] 3.3 Event poll, direct subscription, WebSocket re-check
- [x] 3.4 `GetProjectAccess`, `PutProjectGrant`, `RemoveProjectGrant`, `SetProjectRestricted`
- [x] 3.5 SSO groups recorded at sign-in, SCIM groups
- [x] 3.6 Service tests: matrix, leaks, admin, revocation, SSO, backward compatibility

## 4. Transports

- [x] 4.1 HTTP routes, client, registry entries, `just openapi`
- [x] 4.2 HTTP tests
- [x] 4.3 CLI `tix project access|grant|ungrant|restrict|unrestrict` and tests
- [x] 4.4 Web People and access section, affordances, i18n, tests
- [x] 4.5 TUI access view and tests

## 5. Docs

- [x] 5.1 `docs/`, CLI docs, README, the skill
