# Design

## Origin check

`httpapi.SameOrigin` is the one rule both surfaces use. A safe method passes. `Sec-Fetch-Site` decides
when a browser sends it (`same-origin` and `none` pass). Without it, `Origin` decides: its host must be
the request's Host or the configured public URL's, so a proxy that rewrites Host still works. A request
with neither header is not from a browser and passes; that keeps the CLI, the mobile app and scripts
working with a session cookie. On the API the check runs only when the request carries a session
cookie and no `Authorization` header, so bearer tokens are untouched. SAML's cross-site POST is a
`CrossSite` web route and is exempt as before.

## Cookie names

`__Host-` cookies must be Secure, Path=/ and carry no Domain, and a browser rejects one set otherwise,
so the prefix is only used when the cookie is Secure. The session reader prefers `__Host-tix_session`
and falls back to `tix_session`: the wire name stays for clients, and existing browser sessions keep
working until they end. A plain cookie planted beside a `__Host-` one is never read. A logged-out
browser over HTTPS can still be handed a plain session cookie by a sibling host; the origin check and
the bound CSRF value do not stop that, which is the residual risk of keeping the client name.

## Bound CSRF value

The form value is `mask(HMAC-SHA256(secret, "tix-csrf-session" || 0 || session))`, or `mask(secret)`
before sign-in. No server-side key is needed: the secret is per browser and HttpOnly, and the session
token is never on a page. Rotating the secret at sign-in and sign-out means a secret known beforehand,
by planting or reading, is worth nothing afterwards.

## Undo

The undo signature is an HMAC under the request's bound CSRF value over the task reference and the undo,
added by `withUndo` where the server builds the redirect. Another browser, another session, or a forged
address gets no Undo form. The toast text itself is still read from the address, escaped; it carries no
action.

## Headers

Defaults are set before the handler runs, so a handler that needs caching (assets, icons, calendar
feeds) or its own policy (icons, imported bytes) replaces them with `Set`. A full Content Security
Policy waits on nonces for the inline scripts in `layout.html` (ROADMAP).
