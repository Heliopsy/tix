# Design: self-service sign-up

## Decisions

### Three modes, nothing more

`auth.signup.mode` is `off` (default), `open` or `domains`. `domains` accepts only addresses whose domain is
exactly one listed in `auth.signup.domains`, compared lowercased; a subdomain is not its parent. The list is
refused under `open`, so an operator who wrote one does not believe sign-up is narrower than it is, and
refused empty under `domains`. Approval queues, invite codes and per-tenant switches were left out: each
needs storage and screens, and invites already cover the closed case.

### One tenant, named by the operator

New accounts join the tenant `auth.signup.tenant` names, and nowhere else. A key is required when the mode is
not `off`: there is no default, because on a server hosting several tenants the default tenant is often the
operator's own, and opening it by accident is the failure worth designing out. A request resolved to any
other tenant is answered as if sign-up did not exist. On a shared host the tenant is the one the request
resolves to, the same way a sign-in's is (host, then `X-Tix-Tenant`).

### Viewer by default, never admin

The role is `auth.signup.role`, `viewer` unless set to `member`. `admin` is refused when configuration is
read, and the service refuses anything but viewer or member again before writing, so a policy built by hand
cannot grant it either. Nothing in the input names a role: a forged `role` field is ignored. The account is
never a global admin. A tenant administrator can raise the role later as for anyone.

### Unavailable means not found, everywhere

With the mode `off`, on another tenant, or on a tenant whose password sign-in is turned off (an SSO-only
tenant), every surface answers not found: the web route is a 404 page, the API a 404 envelope, the CLI exit
code 3, and the sign-in screen draws no link. The check runs before the input is read, so a disabled server
does not even validate. Sign-in options carry `sign_up` only when it is offered.

### The same answer whether the address was free

Users are global and an address is unique across the installation. If sign-up said "taken", anyone could test
which addresses hold accounts here, including accounts of other tenants. So a well formed request that passes
the domain check always gets the same answer, `200` with `{"email": ..., "message": ...}` telling the person
to sign in. A taken address creates nothing and changes nothing: the existing account is not given a
membership, its password is not touched, and the tenant's audit log records nothing, because recording the
address there would tell this tenant's admins about an account that may belong to another tenant. The
operator's request log names it as `signup_address_taken`.

The password is hashed before the address is looked up, so both paths pay the argon2 cost; the remaining
difference is one small transaction. A race where two requests take the same address or handle at once ends
in a store conflict, which is answered the same way.

A handle that is taken in the tenant is replaced by the next free one (`ada`, `ada-2`, ...), as single sign-on
does, rather than refused, so handles cannot be probed either. The person sees their handle after signing in.
A handle that is malformed (anything outside `a-z 0-9 . _ -`, longer than 32 characters, or not starting with
a letter or digit) is refused under its field, because that says nothing about anyone else.

What is not uniform, deliberately: malformed input and an address outside the allowed domains are refused
under their field, since neither depends on what accounts exist.

### No automatic sign-in

The account is not signed in by the sign-up request. Minting a session only when the address was free would
undo the uniform answer. The person signs in on the next screen, which also takes them through the tenant's
second factor enrolment when the tenant requires one.

### No email verification

tix sends no email (invites are links an administrator passes on), so ownership of the address is not proven.
Anyone can register an address they do not own, and the domain list restricts the spelling of an address, not
who holds it. The real owner of such an address cannot sign up and needs an administrator to remove or reset
the account. This is documented as a limit; a deployment that needs proof of ownership uses invites or single
sign-on. Verification is left out of scope until tix has outgoing mail.

### Password policy is the administrator's

The password must be at least `core.MinPasswordLength` (12) characters, the rule `tix user create` applies,
and is required. The address is checked by `core.ValidateEmail`.

### Throttle

Sign-up posts, `POST /api/v1/auth/signup` and the browser's `POST /signup`, have their own per-address token
bucket: a burst of 5, then one every 10 minutes, answered 429 with `Retry-After`. It is separate from the
sign-in throttle so that creating accounts cannot spend a sign-in allowance and the other way round, and much
tighter, because a sign-up writes rows. The browser form carries the CSRF token like every other post.

### Audit

A created account writes `user.signup` (subject `user`, event `user.signed_up`) in the configured tenant,
recorded by the system actor because no one is signed in, with the address, handle, role and `via: signup`,
and the account log's `account.created` with `via: signup`. No password or hash is recorded.

### Surfaces

The operation is public in the capability registry with CLI (`tix signup`), HTTP and web bindings; the
terminal interface and SSH are exempt for the reason sign-in is: both open on a session that already exists.
Administrators see the setting in `tix config`, in sign-in options (`tix login` reads them, and the API serves
them), and as a note on the People screen of the tenant sign-up joins.

### Not on SSH, not in the terminal interface

An SSH key that no account holds is refused as before; sign-up never creates an account from an SSH
connection, whatever the mode. Accepting a key from a stranger would make the key the whole identity with no
password, no address and no throttle beyond the SSH listener's, which is a different feature from the one
asked for. The terminal interface opens on a session that already exists, so it has nothing to offer either.
Both are recorded as exemptions in the capability registry.

### An operator setting

The keys are server configuration, read by `tix serve` from flags, environment or file. They are not tenant
settings and no tenant administrator can change them at run time: opening a tenant to the public is a
decision about the whole server. Operators read the effective value and its source with `tix config show
--sources`.
