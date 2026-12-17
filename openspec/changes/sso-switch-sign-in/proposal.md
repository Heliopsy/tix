# A refused single sign-on switch leads to the target's sign-in

## Why

A session signed in through single sign-on stays in its tenant, because whoever administers a provider can
assert any email. That rule stays. But the browser answered the refusal with a dead end: a Not permitted
screen that told the reader to "sign in to the tenant on its own sign-in screen" without a way to get there,
and under it the generic hint to ask an administrator for a scope, which no scope fixes. On a host serving
several tenants there was in fact no way to get there: a browser cannot send `X-Tix-Tenant`, so the sign-in
screen always drew the host's own tenant.

## What Changes

- The refusal (`403`, reason `sso_session_confined`) also carries the target's key as detail `tenant`, and its
  message names the browser sign-in screen and `tix login --tenant KEY`. A refused switch to a tenant served at
  its own address carries reason `served_elsewhere` and the address as detail `host`.
- On the web, Switch answers `sso_session_confined` by signing the browser out, as a switch would end the
  session, and sending it to the target's sign-in screen with a notice saying why. A target with exactly one
  provider sends it straight on to that provider, so a live IdP session comes back signed in. `served_elsewhere`
  sends it to that address's sign-in page. Nothing is minted for the target: the reader signs in there afresh.
- A browser names the tenant to sign in to on a shared host with the `tix_signin_tenant` cookie, scoped to
  `/login` and set only by a refused switch. It is the browser's form of `X-Tix-Tenant` for the sign-in screens
  and is ignored, not refused, when it names no tenant this host serves.
- A switcher row that has no Switch button because single sign-on cannot switch there (the same identity
  provider rule) offers Sign in there, which posts the same switch and so lands on that tenant's sign-in.
- The error screen's "Ask an administrator of this tenant for the scope the message names" is drawn only for a
  refusal that names a scope.

## Capabilities

### Modified Capabilities

- `auth`: the single sign-on switch refusal names the target and how to sign in to it.
- `multi-tenancy`: a browser can pick the tenant it signs in to on a shared host.
- `web-ui`: a refused single sign-on switch lands on the target's sign-in; the scope hint only for scope refusals.

## Impact

`internal/service` (switch refusals), `internal/auth` (the sign-in tenant cookie), `internal/httpapi` (tenant
resolution on a shared host), `internal/web` (switch, sign-in screen, error hint), i18n, `docs/sso.md`,
`docs/tenancy.md`, `docs/web-ui.md`. No migration and no change to an HTTP route's shape. The command line and
the terminal interface do not switch a session (a token stays in its tenant), so they have nothing to answer.
