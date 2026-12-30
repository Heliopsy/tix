# Feature flags

Some parts of tix are switched on per tenant. A feature flag decides whether one of them is on for a tenant,
so an operator can roll a newer part of tix out to the tenants that want it and keep it away from the rest.

This version declares three flags:

| Flag | Stage | Default | Turns on |
| --- | --- | --- | --- |
| `task-access-levels` | experimental | off | task access levels and the ceilings that keep a task above them out of sight |
| `agent-visibility` | experimental | off | visibility modes that hold an agent or a token to the tasks it could claim, or to those assigned to it |
| `instance-sso` | experimental | off | instance sign-in providers a tenant opts in to, mapping their groups to its own roles, ceilings and project grants |

With `task-access-levels` off a tenant behaves exactly as before: levels stored on its tasks are ignored and
never shown. Turning it off again keeps every level and ceiling, so turning it back on returns the same
visibility. [access-levels.md](access-levels.md) covers the levels, the ceilings and the commands that set
them.

With `agent-visibility` off every agent and token sees what its grants and ceilings allow, whatever mode is
stored on it. [agents.md](agents.md#visibility-modes) covers the modes.

With `instance-sso` off a tenant's opt-ins to instance providers are not offered, signed in through or switched
to, and the groups they recorded reach no grant. Roles, ceilings and grants their mappings already wrote stay
until the tenant opts out. [sso.md](sso.md#instance-providers) covers them.

## Where a value comes from

A flag has three layers, and the nearest one that says something wins:

1. **The tenant.** A tenant admin, or a global admin for any tenant, turns the flag on or off for the tenant.
2. **The server.** `features.on` and `features.off` in the server configuration set the default for every
   tenant without a setting of its own. See [configuration.md](configuration.md#feature-flags).
3. **The flag.** Each flag is declared in the code with a default, a description and a stage: `experimental`,
   `beta` or `stable`.

Clearing a tenant's setting hands the tenant back to the server's default. Flags are declared in the code,
so there are no free-form names: setting a name this version does not declare is refused as invalid, and the
server refuses to start with one in `features.on` or `features.off`.

## Who may change them

Listing and changing a tenant's flags needs `tenant:admin`, which a tenant admin holds. A token pinned to a
project is refused. A global admin may name any tenant; the change is recorded in that tenant's audit log,
naming the global admin.

Every change writes one audit entry, `feature_flag.set` or `feature_flag.unset`, on the `feature_flag` subject
kind with the flag's name as its subject, and one `feature_flag.changed` event. A subscriber needs
`tenant:admin` as well as `event:subscribe` to receive the event.

## From the command line

```sh
tix tenant feature ls ~                       # every flag for the tenant you are in
tix tenant feature set ~ NAME on              # turn a flag on for this tenant
tix tenant feature set acme NAME off          # a global admin, for another tenant
tix tenant feature unset ~ NAME               # follow the server's default again
```

`~` names the tenant you are in. `features`, `flag` and `flags` are aliases of `feature`. `ls` shows each
flag's stage, whether it is on, where that comes from (`default`, `instance` or `tenant`) and the server's
default. A value other than `on` or `off`, or a flag this version does not declare, exits 2.

## Over the API

| Route | Does |
| --- | --- |
| `GET /api/v1/tenants/REF/features` | Lists every declared flag as it stands for the tenant |
| `PUT /api/v1/tenants/REF/features/NAME` | Takes `{"enabled": true}` or `false` and answers with the flag |
| `DELETE /api/v1/tenants/REF/features/NAME` | Clears the tenant's setting, 204 even when it had none |

`REF` is a tenant key or identifier, or `~` for the caller's own tenant. Each flag carries `name`,
`description`, `stage`, `default`, `instance_default`, `enabled`, `source`, and `override`, `updated_by` and
`updated_at` while the tenant has a setting of its own.

## What clients read

`GET /api/v1/whoami` carries `features`: the sorted names of the flags on for the caller's tenant. Any
signed-in caller gets it, so the web interface, the terminal interface and the mobile app hide a feature
that is off without calling an admin route. A field that is absent means no flag is on.

## The feature flags screen

Manage, then Feature flags (`/admin/features`), lists every declared flag with its description, stage, the
server's default and its value for the tenant. Each row turns the flag on or off, and a flag the tenant set
for itself offers Use the server default.

## Adding a flag

A change that puts a feature behind a flag declares it in `internal/core/feature.go`: a `core.Feature`
constant and an entry in `core.Features`. The service asks `featureOn(ctx, tx, name)` inside the transaction
that acts on the answer. Tests pass a registry of their own with `service.WithFeatureRegistry`, so the
product list never carries a flag that exists only for a test.
