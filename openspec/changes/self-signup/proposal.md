# Self-service sign-up, off by default

## Why

Every account today is made by an administrator (`tix user create`, the People screen, an invite link), by a
global admin creating a tenant, by SCIM, or by a single sign-on provider's just-in-time creation. An operator
running tix for an open community, a class or a public demo has to hand out every account by hand. They asked
for a way to let people create their own, without making that the default for anyone else.

## What Changes

- New operator keys under `auth.signup`: `mode` (`off`, the default, `open` or `domains`), `tenant` (the one
  tenant new accounts join, required when the mode is not `off`), `role` (`viewer`, the default, or `member`;
  `admin` is refused) and `domains` (the email domains `domains` mode accepts). Each has its generated
  `TIX_AUTH_SIGNUP_*` variable and a `tix serve` flag.
- A public `SignUp` service operation: `POST /api/v1/auth/signup`, `tix signup`, and a `/signup` page linked
  from the sign-in screen. It creates an account with a password, an actor in the configured tenant and a
  membership at the configured role, in one transaction with its audit entry (`user.signup`), event and
  account log entry.
- Sign-up is unavailable, answered as not found everywhere and linked from nowhere, while the mode is `off`,
  on any tenant other than the configured one, and on a tenant whose password sign-in is turned off.
- The answer is the same whether the address was free or not, and a taken handle is replaced by the next free
  one, so sign-up does not tell anyone which addresses or handles exist. Nothing signs the person in: they
  sign in afterwards like anyone else, so the tenant's second factor policy applies unchanged.
- Sign-up posts are throttled per client address, separately from and more tightly than sign-in.
- Sign-in options gain `sign_up` (the role and accepted domains) when sign-up is offered on the tenant, which
  is how the web, the CLI and the API learn about it. The People screen tells administrators it is on.
- The request log names a sign-up for a taken address as `signup_address_taken`.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `auth`: self-service sign-up, its availability, its uniform answer, its role ceiling and its throttle.
- `configuration`: the `auth.signup.*` keys and their validation.
- `web-ui`: the sign-up page and its link from the sign-in screen, and the note on the People screen.
- `http-api`: `POST /api/v1/auth/signup` and `sign_up` in sign-in options.
- `audit-log`: the `user.signup` entry.
- `cli`: `tix signup`.
- `multi-tenancy`: sign-up joins exactly one configured tenant.

## Impact

`internal/config`, `internal/core`, `internal/service`, `internal/httpapi`, `internal/client`,
`internal/wire`, `internal/web` (templates, i18n), `internal/i18n`, `internal/capability`, `cmd`, generated
`api/openapi.yaml` and docs. No migration: sign-up writes the same rows an administrator's create does.
