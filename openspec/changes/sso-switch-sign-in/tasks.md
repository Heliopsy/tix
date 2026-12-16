# Tasks

- [x] Service: `sso_session_confined` carries `tenant` and names the browser sign-in and `tix login --tenant`
- [x] Service: `served_elsewhere` with the `host` detail
- [x] Shared host: the `tix_signin_tenant` cookie picks the sign-in screen's tenant, ignored when stale
- [x] Web: a refused single sign-on switch signs out and lands on the target's sign-in, or its one provider
- [x] Web: `served_elsewhere` goes to the tenant's own sign-in page
- [x] Web: the sign-in screen's notice, in English, Bulgarian, German and French
- [x] Web: the scope hint only for a refusal naming a scope
- [x] Web: the switcher row single sign-on cannot switch to offers Sign in there, posting the switch
- [x] Tests that fail on the old code, each watched failing
- [x] `docs/sso.md`, `docs/tenancy.md`, `docs/web-ui.md`
