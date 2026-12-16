# Design: mobile pairing

## What the code carries

The QR code holds one link:

```text
tix://pair?v=1&server=https%3A%2F%2Ftix.example.com&tenant=acme&code=CODE
```

- `v` is the payload version. A reader refuses a version it does not know rather than guessing.
- `server` is the server root the app talks to, without `/api/v1`: `server.public_url`, rehosted to
  the tenant's own domain when it has one, or the address the request that created the pairing
  arrived at, the same address invite links and the Connect screen use. Where no address is known
  (a local store with no `server.public_url`) the link is empty and `tix pair --server URL` names one.
- `tenant` is the tenant key, sent back as `X-Tix-Tenant` when redeeming.
- `code` is 32 random bytes, base64url without padding (43 characters).

The `tix://` scheme is the one the app already registers for its own links, so a phone's camera
opens the app directly, and nothing in the link reaches a web server's access log. No API token,
session or password is ever in the link: screens get photographed, and terminal scrollback and SSH
session logs persist. What a leaked code gives is bounded by its ten minutes and its single use.

## Storage

`pairings` holds the code's SHA-256 (`code_hash`, unique per tenant), the kind, the actor, the
account for a sign-in pairing, who created it, the sign-in method to record, and for a token
pairing the token's name, scopes, project, expiry, claim requirement and issuer. A row is deleted
when it is redeemed; every write prunes the tenant's expired rows, so the table only holds the last
ten minutes. Taking a row is a delete that must remove it, so of two redemptions racing on one code
only one wins, on both engines and across replicas.

## Rights

- A token pairing runs `CreateToken`'s checks at creation: `token:admin` (with the project the token
  is pinned to), every scope held by the caller, `global:admin` and `account:read` only where a token
  could carry them, and a free token name. A member without `token:admin` cannot pair any actor's
  token, and so cannot pair somebody else's service account. The token is minted at redemption with
  the issuer computed at creation, so it answers to the person who paired it exactly as a token
  minted by them does: it never holds more than their role grants now.
- A sign-in pairing pairs only the caller's own person. A token cannot create one: a scoped token
  would otherwise turn into a full session. A browser session, a command line session, an SSH key
  session and the shell holding the database may.
- Both are refused while the tenant's second-factor policy holds the caller back.

## Second factor and single sign-on

A sign-in pairing is redeemed as an app's password sign-in on the `cli` surface would be, with the
code standing in for the password: when the tenant requires a second factor there, or the person
has one enrolled, the redemption answers a `code` (or `enrol`) challenge and mints nothing. The app
completes it at `POST /api/v1/auth/login` with the ticket, the code and `surface: cli`. A photo of
the QR code is therefore not enough for an account with a second factor. This is stricter than
carrying over the second factor the creating session passed, which was considered and rejected:
the device scanning is not the device that passed it.

The session records sign-in method `pair`, except that a pairing created from a session that
signed in through single sign-on records that session's `sso:KEY` method, so the paired session is
held to every rule for single sign-on sessions, such as staying in its tenant, as the session it
was paired from is. Sessions on the
app are "keep me signed in" sessions, as an app's single sign-on exchange mints.

## Redemption answers

`POST /api/v1/auth/pair` with `{"code": "..."}` answers `200` with `kind`, the tenant and actor, and
one of `token` (an issued token, shown once), `session` or `challenge`. Unknown, used and expired
codes all answer `401` with `invalid credentials`, the same as a wrong password, and are logged as
`pairing_code_invalid`. The route is on the sign-in throttle (`429` with `Retry-After`).

## Not done

- No way to list or cancel pending pairings: one lives ten minutes and holds no credential.
- No `https://HOST/pair` fallback page. A browser cannot do anything with the code, and the app's
  scanner reads the `tix://` link whatever the camera does with it.
