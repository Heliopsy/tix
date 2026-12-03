# Design

`account:read` is already the marker of a token that speaks for its owner's whole account: it is named
only, `*` does not imply it, and it is minted only for the minting caller's own actor. `tix login --tenant`
stores such a token, so the remote CLI keeps managing its factor. Requiring the current code for removal
and regeneration would also stop a leaked account token, but it changes three signatures across every
surface; it is left for a separate change.

The invite checks reuse `memberElsewhere`. Re-issuing an expired invite stays allowed: with the check
repeated at re-issue and at acceptance, a revived link can no longer reach an account that joined another
tenant, and re-issuing is how an administrator answers an expired link.

The SSH sign-in audience is decided in the transport, which already took it from the Host header. A host
is accepted when it is the host of `server.public_url`, a domain a tenant claims, or a loopback name. A
relay has to name its own host to get past the client's namespace check, and no such host is any of these.
A server reached by an unclaimed name without `server.public_url` loses SSH key sign-in until the key is set.

The throttle is a token bucket per client address in `internal/ratelimit`, in the HTTP middleware chain
after the forwarded headers are resolved, so the browser's sign-in posts on the same mux are counted too.
Per-account limiting is left out: argon2's concurrency bound already paces guesses against one account, and
a per-account bucket would let anyone lock a person out.
