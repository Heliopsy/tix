# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `just spec` passes

## 2. Contract and storage

- [x] 2.1 `core.Feature`, `FeatureFlag`, `FeatureRegistry`, `core.Features` (empty), `TenantFeature`, `SetTenantFeatureInput`, `Actor.Features`
- [x] 2.2 Migration adding `tenant_features`; store methods on SQLite and PostgreSQL
- [x] 2.3 Configuration keys `features.on` and `features.off`, validated against the declared flags

## 3. Service and policy

- [x] 3.1 `authz.ActionFeatureAdmin` requiring `tenant:admin`
- [x] 3.2 `ListTenantFeatures`, `SetTenantFeature`, `UnsetTenantFeature`, own tenant or any tenant for a global admin
- [x] 3.3 `featureOn` and `featuresOn`; `WhoAmI` carries `features`
- [x] 3.4 Audit kind `feature_flag` with `feature_flag.set` and `feature_flag.unset`, worded in every catalog

## 4. Surfaces

- [x] 4.1 Capability registry entries, HTTP routes, client methods, regenerated OpenAPI
- [x] 4.2 CLI `tix tenant feature ls|set|unset`
- [x] 4.3 Web Feature flags screen under Manage
- [x] 4.4 Terminal interface exemption recorded

## 5. Docs and tests

- [x] 5.1 `docs/feature-flags.md`, configuration keys, API routes, commands
- [x] 5.2 Store tests on both engines, service, authz, config, HTTP, CLI and web tests
