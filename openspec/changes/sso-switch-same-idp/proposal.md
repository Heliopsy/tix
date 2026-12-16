# A single sign-on session switches within one identity provider

## Why

A session signed in through single sign-on cannot switch tenant at all, because whoever administers a provider
can assert any email and so must not reach another tenant through it. That also stops the plain case: one
organisation keeps restricted projects in a second tenant on the same shared host, both tenants sign people in
through the same OIDC client, and a person in both has to sign out and back in to move between them.

When the target tenant has its own enabled provider for the same identity provider and client, and that provider
would let the person in, a switch proves no less than a fresh sign-in there. The switch can be allowed in that
case without widening what a provider's administrator can reach.

## What Changes

- A switch from a session signed in through provider P is allowed when the target tenant has an enabled
  provider of the same protocol, issuer (OIDC issuer, SAML IdP entity id) and client (OIDC client id, SAML
  service provider entity id) as P, whose allowed domains admit the account's email, and whose links do not
  tie the person's subject to another account or the account to another subject. A global admin or disabled
  account is never let through, as single sign-on already refuses them.
- The switch is recorded in the target as `user.login` with method `switch`, as now. The new session keeps
  an `sso:` method naming the target's provider, so it stays confined by the same rule, and the target's
  password policy does not apply to it.
- A second factor carried from the origin session counts only when it cannot have come from the identity
  provider's assertion alone, or the target provider trusts the same assertion. Otherwise the target's second
  factor policy asks for a code as it does for any switch.
- Every other switch from a single sign-on session is refused with reason `sso_session_confined`, as now.
- The browser's switcher and Choose a tenant screen offer no Switch button for a tenant the session would be
  refused, and say why instead.

## Capabilities

### Modified Capabilities

- `auth`: a single sign-on session may switch to a tenant that trusts the same identity provider and client.
- `web-ui`: the switcher does not offer a switch the session would be refused.

## Impact

`internal/core` (`SessionOrigin.Switched`, `AccountMembership.SwitchRefused`, neither serialised),
`internal/service` (switch, whoami), `internal/web` (switcher, i18n), `docs/sso.md`, `docs/tenancy.md`. No
migration: a session's method already names its provider's key, and the provider is read from its tenant. No
HTTP shape changes.
