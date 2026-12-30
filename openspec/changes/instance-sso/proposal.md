# Instance sign-in providers that tenants opt into

## Why

Single sign-on providers are configured per tenant. An installation that hosts many tenants for one
organisation, or a hosting operator who runs one Keycloak or Entra ID for every customer, has to paste the
same issuer, client and secret into each tenant, and rotate the secret in each one. The tenant admins should
not need the client secret at all; they need to decide whether their tenant trusts the provider and what its
groups mean there.

This is step 5 of the access-control roadmap. Steps 1 to 4 added feature flags, task access levels with
ceilings, agent visibility modes and `tix access explain`. Here the provider moves up to the instance and the
mapping of its groups stays with each tenant.

## What Changes

- An instance operator, a global admin, defines **instance providers** once: OIDC or GitHub, with the issuer,
  client id, a sealed client secret, scopes, claims (the groups claim among them), second factor values,
  allowed domains and organisations. `tix global-admin sso ls|show|add|edit|rm`,
  `/api/v1/instance/sso/providers`, and a section of the global admin screen.
- A tenant admin **opts the tenant in** to an instance provider and keeps the tenant's own mapping of its
  groups: to the tenant role (with a ceiling, as `--role-map` does today), to project grants
  (`GROUP=PROJECT:ROLE[:LEVEL]`, written as direct grants to the person), and the switches a tenant provider
  has (on or off, just-in-time creation, default role, trusting the provider's second factor, allowed
  domains). `tix tenant sso instance ls|opt-in|opt-out`, `/api/v1/sso/instance`, and a section of the Single
  sign-on screen. Grants to `group:NAME` reach the groups the provider names, as for a tenant provider.
- **Opting out** stops sign-ins through the provider in that tenant at once, removes the links and the groups
  it recorded, restores the roles its mapping set, clears the ceilings it wrote and deletes the project grants
  it wrote. Roles, ceilings and grants set by hand, or by SCIM or another provider, stay.
- A role and a direct project grant now remember what wrote them, as a member ceiling already does
  (`tenant_members.role_source`, `project_grants.source`), so opting out can tell mapped from hand-set.
- A sign-in through an instance provider is a sign-in to one tenant, chosen before the provider as today: the
  tenant's own address or sign-in screen, or `tix login --tenant`. Only that tenant's mapping is applied. A
  session switches to another tenant that opted in to the same provider, as it does between tenant providers
  of the same identity provider.
- `tix access explain` names an instance provider as the source of a group, a ceiling, a role or a grant.
- Behind the `instance-sso` flag, experimental and off by default. While it is off for a tenant, its opt-ins
  are not offered, signed in through or switched to, the groups they recorded reach no grant, and opting in
  or changing a mapping is refused. Opting out is allowed, so a tenant can tidy up.
- Every operator change is audited as `sso.instance.create|update|delete` in the operator's tenant, and every
  tenant change as `sso.instance.opt_in|mapping|opt_out` in that tenant, worded in every catalog.

## Impact

- One migration: the unscoped `instance_sso_providers` table, `sso_providers.instance_provider_id`,
  `tenant_members.role_source` and `role_base`, `project_grants.source`. Both engines.
- `core`: `InstanceSSOProvider`, its inputs, `SSOOptIn`, `SetSSOOptInInput`, `SSOOptOut`,
  `SSOProjectMapping`, `SSOProvider.Instance` and `ProjectMapping`, `ProjectGrant.Source`, the flag.
- Eight new `Service` methods with registry entries, HTTP routes, client methods and commands. The terminal
  interface records an exemption, as tenant provider configuration does.
- SAML instance providers, applying a target tenant's mapping on a switch, project mappings on tenant
  providers and a combination rule for ceilings written by both SSO and SCIM are left for later (see design).
