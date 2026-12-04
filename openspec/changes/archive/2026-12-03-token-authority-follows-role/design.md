# Design

## Where the narrowing happens

The credential lookup (`server.StoreCredentials.TokenByHash`, and the local connection's lookup) calls
`service.TokenStanding`, which reads the membership in the same view as the token. The narrowing rule
itself is `authz.Policy.TokenScopes`: each scope survives while the role carries it, `*` becomes the
role's own scopes, and scopes held only when named (`account:read`, `global:admin`, `caldav`,
`scim:provision`) are kept because each is decided where it is used. Tokens acting as an agent (an
actor with no account) are not narrowed: an agent has no role of its own.

Doing it at lookup rather than only revoking on demotion means a role change needs no token rewrite,
and a token minted before this change is covered at once. Removal also revokes, so re-adding a person
does not bring old tokens back.

## Role ceiling

`authz.Policy.CanGrantRole` admits a caller holding every scope a role carries, so only a `*` holder
reaches the admin role. It applies to the role granted and to the current role of the person acted on,
in create, update, delete, invite and member add and remove. A member's scopes plus `user:admin` still
manage members and viewers.

## Idempotency

Service methods that return a secret (tokens, rotations, app passwords, SCIM tokens, calendar feeds,
invites, webhook and channel secrets, TOTP seeds, recovery codes, sessions) mark the running claim. A
marked answer is not stored; a repeat sees the request as applied without a kept answer (409), the
same as an oversized answer. The fingerprint is bound to the token or session identifier, so another
credential of the same actor reusing a key is answered as a mismatch. Lease tokens from claims stay
replayable to the credential that took them, which is what retrying a claim needs.

## Password reset

An administrator setting somebody else's password ends that person's sessions and revokes their tokens
in this tenant. Setting your own through the same path leaves your credentials alone.

## Last admin

Removing, deleting or demoting an admin is refused with a conflict carrying `reason: last_admin` when no
other admin of the tenant is enabled. A global admin can still recover a tenant by adding an admin.

## Require-claim

The token-require-claim design left stars, snoozes, dependencies and trash restore or purge ungated on
purpose: none of them is a change a claim covers, and a trashed task cannot be claimed. This stays; the
docs now say so.
