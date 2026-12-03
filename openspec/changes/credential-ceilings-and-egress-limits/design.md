# Design

## Minted credentials

The rule that a token cannot hand on authority it lacks is `Policy.CanDelegate` in `internal/authz`. A session
is the person and passes; a token passes only for scopes it carries. The service caps the expiry of an app
password or feed at the minting token's own (`withinMinter`). Refusing a writing password, rather than quietly
issuing a read-only one, keeps the answer explicit: the caller asks again with `read_only`.

Feeds gain a nullable `expires_at`. Only a token-minted feed sets it. An expired feed answers `404` like a
revoked one, and creating a feed over an expired one revokes it first, since one live feed per person is a
unique index. A default expiry for every feed was rejected: calendar apps have no way to be told about a new
address, so every subscription would silently stop.

## Identity provider answers

`egress.LimitBodies` wraps the transport and counts the bytes the caller reads, which are the decompressed
bytes when the transport negotiated gzip. The SSO client applies it to every request it makes, so discovery,
the key set, the token and userinfo endpoints, GitHub and SAML metadata share one cap, sized to the largest of
them (SAML metadata, 2 MiB). Discovery runs once per issuer at a time; callers arriving meanwhile wait on it.

## Connection deadlines

A server-wide `ReadTimeout` or `WriteTimeout` would cut the WebSocket event stream and cancel long requests
through the server's background read. The deadline is set per request instead, through
`http.ResponseController`, in the middleware that already applies the request timeout and already exempts the
event stream. `IdleTimeout` is server-wide, since it only applies between requests.

## Sealed signing secrets

Sealing lives in the store, so the dispatcher, the service and bundles keep handling plaintext. A sealed value
is stored in the same column with a `$tix-sealed$v1$` prefix, so no schema change is needed and a plaintext
value from before still reads. The additional data is the purpose, tenant and row, so a ciphertext moved to
another row, table or tenant does not open. Without a key, secrets are stored as given, as before; refusing
webhooks on servers without a key would break working setups. The existing rows are sealed by a sweep over
every tenant when `tix serve` starts, since the key is not available to SQL migrations.
