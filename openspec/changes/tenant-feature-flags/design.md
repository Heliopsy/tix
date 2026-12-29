# Design

## Declared, not configured

A flag exists only when the code declares it in `core.Features`. A later step adds one entry and a
`core.Feature` constant beside it, then asks the service whether it is on. A name typed into an API
call, a command or the configuration that the code does not declare is refused, so a typo is told
at the moment it is made rather than discovered as a feature that never turned on.

The service holds the registry as an option, `service.WithFeatureRegistry`, defaulting to
`core.Features`. Tests pass a registry of their own, so the product list never carries a flag that
exists only to be tested.

## Three layers

1. The declared default on the flag.
2. The instance default: `features.on` or `features.off` in the server configuration.
3. The tenant override, a row in `tenant_features`.

The effective value is the first of these that is set, reading from the bottom. `ListTenantFeatures`
answers all three for every declared flag, so an admin can see why a flag is on. Clearing the
override returns the tenant to the instance default; there is no way to pin a tenant to "whatever
the instance says" other than not overriding it.

A row whose name the code no longer declares is ignored when deciding and left out of the list.
Clearing it is still allowed, so it can be tidied away.

## Where the overrides live

`tenant_features (tenant_id, name, enabled, updated_by, updated_at)`, keyed on
`(tenant_id, name)`. It is tenant-scoped like every other table and carries row-level security on
PostgreSQL. A global admin setting a flag on another tenant reaches it the way the tenant user
routes do, standing in that tenant as its admin, so the row, the audit entry and the event land in
the tenant whose behaviour changes, naming the global admin who acted.

## One question for the rest of the service

`(*Local).featureOn(ctx, tx, name)` answers "is this flag on for the transaction's tenant", reading
the override inside the caller's transaction, so a mutation that branches on a flag and the write it
makes see the same answer. `(*Local).featuresOn` answers the whole set for `whoami`.

## Who may change them

`authz.ActionFeatureAdmin` (`feature.admin`) requires `tenant:admin`, so a tenant admin and a token
carrying that scope may list and change flags, and a project-pinned token may not. Members read the
effective set through `whoami` only.

## What clients see

`whoami` carries `features`: the sorted names of the flags on for the caller's tenant. It is the one
thing a client reads to decide whether to draw a feature; the admin list is for changing them.

## Not here

No flag is declared. Step 2 (task access levels) adds the first. Project-level flags, flags that
depend on each other and flags a member may set for themselves are left out until a step needs them.
