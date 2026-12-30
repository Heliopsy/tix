# Tasks

## 1. Spec

- [x] 1.1 Proposal, design, delta specs; `just spec` passes

## 2. Model and storage

- [x] 2.1 The `instance-sso` flag; `core.InstanceSSOProvider`, inputs, `SSOOptIn`, `SSOOptOut`, `SSOProjectMapping`, `SSOProvider.Instance`, `ProjectGrant.Source`
- [x] 2.2 Migration: `instance_sso_providers`, `sso_providers.instance_provider_id`, `tenant_members.role_source` and `role_base`, `project_grants.source`
- [x] 2.3 Store on SQLite and PostgreSQL: the instance table, opt-in rows filled from it, sourced roles and grants, leaving instance groups out

## 3. Service

- [x] 3.1 Operator CRUD for global admins, secret sealed to the instance provider, audited in the operator's tenant
- [x] 3.2 Tenant catalog, opt-in and mapping changes, opt-out clearing what the mapping wrote
- [x] 3.3 Sign-in applies the tenant's role, ceiling and project mapping with sources; switch between opt-ins of one provider
- [x] 3.4 The flag: offers, sign-in, switch and group grants
- [x] 3.5 Removing an instance provider opts every tenant out, each audited in its tenant
- [x] 3.6 Explain names an instance provider as the source of a group, ceiling, role or grant
- [x] 3.7 Audit actions worded in bg, de and fr

## 4. Surfaces

- [x] 4.1 Registry entries, HTTP routes, client methods, openapi
- [x] 4.2 CLI `tix global-admin sso` and `tix tenant sso instance`
- [ ] 4.3 Web: global admin section and Single sign-on section
- [x] 4.4 Terminal exemption recorded

## 5. Docs and tests

- [ ] 5.1 docs/sso.md, access-explain, feature flags, the skill
- [x] 5.2 Store and service tests on both engines: opt-in, opt-out, per-tenant mapping, cross-tenant isolation, the flag
