# Bound minted credentials, provider answers, connections and stored signing secrets

## Why

- An API token that may only read tasks could mint a CalDAV app password that writes, and that password, like
  a calendar feed the token minted, outlived the token.
- An OpenID Connect issuer's discovery document and key set were read with no size limit, after transparent
  decompression, and a failed discovery was fetched again on every sign-in attempt.
- The HTTP server bounded only how long the request headers may take. A body that stopped arriving, or an idle
  kept-alive connection, held its connection open indefinitely.
- Webhook and personal channel signing secrets were stored in plaintext, while SSO and sync secrets are sealed.

## What changes

- An app password minted with an API token writes only when the token carries `task:write` and
  `task:transition`, and expires no later than the token. A calendar feed minted with an expiring token
  expires with it. Sessions, and the never-expiring `*` token `tix login` stores, are unaffected.
- Calendar feeds still do not expire by default: a subscribed calendar cannot be handed a new address.
- Every answer from an identity provider is capped at 2 MiB after decompression. One discovery fetch runs per
  issuer at a time, and a failed one is remembered for 30 seconds.
- A request's connection is held to twice the request timeout for reading and writing, the event stream
  excepted, and an idle kept-alive connection is closed after 120 seconds.
- With `auth.totp_key` set, webhook and channel signing secrets are sealed at rest, bound to their purpose,
  tenant and row. `tix serve` seals the plaintext ones it finds when it starts, on both engines.
