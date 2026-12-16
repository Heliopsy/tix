# Tasks

## Service

- [x] `ssoSwitch`: find the target's enabled provider of the same protocol, issuer and client that admits the account
- [x] `SwitchTenant`: allow such a switch, keep an `sso:` method on the new session, record method `switch`
- [x] Carry the second factor only when the target provider would accept the same proof
- [x] `WhoAmI` marks memberships a single sign-on session cannot switch to
- [x] Tests: same issuer and client, other issuer, other client, provider disabled, domain excluded,
  second factor policy, password sign-in off, a conflicting link, a second switch

## Surfaces

- [x] Web switcher and Choose a tenant draw no Switch for a refused tenant, with the reason, in every language
- [x] `docs/sso.md` security notes and `docs/tenancy.md` Switching tenant
