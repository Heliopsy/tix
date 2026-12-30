# Design

## Who is the operator

The instance operator is a global admin, the one installation-wide privilege tix already has
(`authorizeGlobal`, `users.global_admin`). No new role is added. A global admin's own changes to the
catalog are audited in the global admin's own tenant, as `global_admin.grant` already is.

The catalog itself is not behind the flag: an instance provider reaches no tenant until that tenant has
`instance-sso` on and opts in, so keeping a list of them changes nothing anybody sees.

## Two tables, one provider row per opted-in tenant

- `instance_sso_providers` is unscoped, like `users`: it belongs to the installation. It holds what the
  operator owns: key, kind, button name, switched on or off, allowed domains, and the protocol settings
  (issuer, client id, scopes, claims, second factor values, GitHub organisations and Enterprise
  addresses) as the same JSON a tenant provider keeps, and the sealed secret. The secret is sealed bound
  to the instance provider (`sso-instance-provider\0ID`), so it opens for no tenant row.
- Opting in writes an ordinary `sso_providers` row in the tenant, with `instance_provider_id` naming the
  instance provider. The row holds only what the tenant owns: switched on or off, just-in-time creation,
  default role, trusting the second factor, the tenant's own allowed domains, and the mapping (role,
  ceiling and project mappings). Its key is the instance provider's key.

The store fills every opt-in row it reads with the instance provider's settings (`SSOProvider.Instance`
names the provider), so everything that reads a tenant's providers (sign-in options, begin, callback,
the switch, the app hand-off, explain) sees one provider with nothing new to learn. Every table that
hangs off a provider row (`user_identities`, `actor_sso_groups`, `sso_handoffs`, `sso_assertions`) keeps
its foreign key and cascade, so opting out removes the links, the recorded groups and pending codes with
the row.

An opt-in row is switched on only while both the operator's and the tenant's switch are on.

### Keys

The opt-in row takes the instance provider's key, so `/login/sso/KEY`, `tix login --sso=KEY` and the
session method `sso:KEY` work unchanged. `UNIQUE (tenant_id, key)` already holds: opting in to a key the
tenant's own provider uses is refused as a conflict, and so is adding a tenant provider with the key of an
opt-in. An operator may create an instance provider whose key some tenant uses; that tenant simply cannot
opt in to it.

### Ids

Mapped values record their source as `sso:<provider row id>`, the same string step 3 writes for ceilings.
For an instance provider that id is the tenant's opt-in row, never the instance provider's id. So:

- a source names exactly one tenant's opt-in, and a query by source can only ever match that tenant's
  members, even if it were somehow run elsewhere;
- a tenant provider and an instance opt-in can never share a source, since both are rows of one table with
  one primary key, and nothing ever writes the instance provider's own id into a tenant table;
- explain reads the row the source names and says "instance provider KEY" when it carries `Instance`.

## What a mapping writes, and what it remembers

A tenant mapping maps a group to:

- a tenant role, as `--role-map GROUP=ROLE[:LEVEL]` does for a tenant provider, with the same rule
  (highest mapped role wins, nothing mapped keeps the role);
- a ceiling, through the same `followMapping` step 3 uses;
- project grants, `GROUP=PROJECT:ROLE[:LEVEL]`, written at sign-in as direct grants to the person. Where
  several groups map one project the highest role and the highest ceiling win, as group grants do. A
  project the person's groups stop mapping loses the grant at the next sign-in;
- plain group membership: the groups are recorded as for any provider, so a grant to `group:NAME`
  reaches them.

To tell mapped from hand-set, roles and grants now carry a source the way ceilings do:

- `tenant_members.role_source` is `sso:<row id>` when a mapping set the role, with `role_base` the role
  the member held before any mapping took it over. Any other role change (an admin, SCIM, an invitation)
  goes through `setUserRole`, which writes the member row afresh and clears both, so a hand change always
  wins and is never undone by an opt-out.
- `project_grants.source` is `sso:<row id>` for a grant a mapping wrote, empty for every grant put by
  hand. A mapping never overwrites a grant put by hand on the same project, and putting a grant by hand
  over a mapped one makes it hand-set.

Mapped project grants exist only on instance opt-ins in this step; the code that applies them reads any
provider row, so tenant providers can take them later with a field and a flag.

## Opting out

`DeleteSSOOptIn` runs in one transaction in the tenant:

1. Refuse when password sign-in is off and this is the tenant's last enabled provider (as deleting a
   tenant provider does), and when restoring roles would leave the tenant without an admin.
2. Every member whose role source is the row gets `role_base` back; every member whose ceiling source is
   the row has the ceiling cleared, handing them back to their role default or another mapping.
3. Every grant whose source is the row is deleted.
4. The row is deleted, cascading its identities, recorded groups, hand-off codes and assertions.
5. One `sso.instance.opt_out` entry records the counts, and the answer reports them.

Removing an instance provider opts every tenant out first, each in its own transaction standing in that
tenant as the global admin (`inTenant`), so each tenant's audit log records its own opt-out and the
operator's log the removal. A tenant whose opt-out is refused stops the removal and is named; the tenants
already done stay opted out, and the removal can be run again.

Turning an opt-in off, by the tenant or the operator, keeps everything: it only stops sign-ins.

## Choosing the tenant

A sign-in is a sign-in to one tenant, chosen before the provider exactly as for a tenant provider: the
tenant's own address, its sign-in screen on a shared host, or `tix login --tenant KEY`. The sealed flow
carries that tenant, the callback refuses a flow from another, and only that tenant's opt-in row is read,
so only its mapping is applied and only its membership is written. Someone in three opted-in tenants signs
in to whichever one they started from.

From there the session switches to another tenant the way an SSO session already does
(`sameIdentityProvider`): two opt-ins of the same instance provider are the same identity provider by
construction, GitHub included, so the switch goes through when the target has opted in, has the opt-in
switched on, admits the account's domain and links no other subject. The switch links the identity in the
target. It does not apply the target's mapping: the groups were asserted to the origin tenant, and the
target's mapping applies at the next sign-in made there. Carrying the groups across is deferred.

## Isolation

- No new tenant-scoped table. The opt-in rows are `sso_providers` rows and the new columns sit on
  `sso_providers`, `tenant_members` and `project_grants`, all already under tenant isolation on
  PostgreSQL.
- The tenant catalog lists the instance providers that are switched on, and for each only this tenant's
  own opt-in. Nothing answers which other tenants opted in or what they map. The operator's listing shows
  the instance settings and no opt-ins.
- `instance_sso_providers` holds nothing about any tenant. It is listed in the builder's unscoped tables
  with its reason.

## The flag

`instance-sso`, experimental, off by default. While it is off for a tenant:

- its opt-ins are left out of the sign-in options, refused at begin and callback, and never a switch
  target or origin;
- the groups they recorded reach no group grant (the access computation asks the store to leave them out);
- listing the catalog, opting in and changing a mapping are refused; opting out is allowed.

Roles, ceilings and grants a mapping already wrote stay as written while the flag is off, as they are part
of the member's standing; opting out clears them. Turning the flag back on restores sign-ins and groups as
they were.

## Explain

The group factor names "instance provider KEY" for a group an opt-in recorded, the ceiling factor names it
for a ceiling it wrote, the role factor names a mapped role's source, and a direct grant a mapping wrote is
named as mapped from that provider.

## SSO and SCIM writing one ceiling

Today a member ceiling written by SCIM and one written by a provider replace each other, the last writer
winning. The natural rule is that the lowest of what every mapping currently gives wins, with a hand-set
ceiling above them all. It needs each source's value kept apart (one row per member and source), and
recomputing the minimum whenever any source changes, which is a table and a rewrite of `followMapping`
rather than a small change. Deferred, and proposed here.

## Not here

- SAML instance providers: their IdP metadata refresh writes the provider row, and an instance one would
  refresh once for every tenant. Refused for now with a clear message.
- Applying the target tenant's mapping on a switch.
- Project mappings on tenant providers.
- An operator choosing which tenants may opt in. Every tenant with the flag on sees every provider that is
  switched on.
- The lowest-wins ceiling rule above.
