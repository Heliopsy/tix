# Feature flags per tenant

## Why

The next access-control work (task access levels, agent visibility modes, an `access explain`
command, instance-level identity providers that tenants opt into) changes what people and agents
can see. Each piece has to reach a tenant only when its admins turn it on, and an operator has to be
able to keep it off, or on, across the whole installation. That needs one small switchboard that
every later step reads, rather than a new setting on the tenant row each time.

## What Changes

- A fixed list of feature flags declared in code (`core.Features`): a name, a description, a
  built-in default and a stage (`experimental`, `beta` or `stable`). The list ships empty; the
  later steps add their flags to it. There are no free-form names, no remote configuration and no
  percentage rollouts.
- An instance-wide default per flag in server configuration: `features.on` and `features.off`
  list flag names that override the built-in default. A name that is not declared, or that sits in
  both lists, is refused at start-up naming the key.
- A per-tenant override, set and cleared by a tenant admin, or by a global admin for any tenant.
  The effective value is the tenant's override when there is one, else the instance default.
- New `Service` methods `ListTenantFeatures`, `SetTenantFeature` and `UnsetTenantFeature`, served at
  `GET /api/v1/tenants/{ref}/features`, `PUT` and `DELETE /api/v1/tenants/{ref}/features/{name}`,
  as `tix tenant feature ls|set|unset`, and on a Feature flags screen under Manage.
- `whoami` carries `features`, the names of the flags on for the caller's tenant, so the web, the
  terminal interface and tix-mobile can hide what is off without asking an admin-only route.
- Every change is audited as `feature_flag.set` or `feature_flag.unset` on a new `feature_flag`
  subject kind, worded in every shipped language, and emits a `feature_flag.changed` event.
- A new authorization action `feature.admin`, requiring `tenant:admin`.

## Impact

- One migration adds the tenant-scoped `tenant_features` table (both engines).
- `core.Actor` gains `Features`. New core types `Feature`, `FeatureFlag`, `FeatureRegistry`,
  `TenantFeature`, `SetTenantFeatureInput`.
- Nothing changes for an existing tenant: with no declared flags every list is empty.
