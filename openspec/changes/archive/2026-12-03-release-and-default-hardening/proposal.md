# Harden release verification and a few defaults

## Why

`tix update` checked the downloaded archive against `checksums.txt` from the same host, so it trusted that host
for both. Releases already carry a keyless cosign signature over `checksums.txt`, made by the release workflow,
and nothing checked it. A few defaults were also looser than they need to be: a new SQLite database took the
driver's 0644, `tix demo seed` gave every demo store the same published password, an event stream kept
delivering for up to a ping interval after its credential was revoked, and a TLS proxy missing from
`server.trusted_proxies` left session cookies without `Secure` and nothing in the log said so.

## What changes

- `tix update` verifies the Sigstore bundle of `checksums.txt` against the release workflow's identity and
  pinned Fulcio and Rekor roots, in pure Go, and refuses a release whose bundle is missing or does not verify.
- A SQLite database tix creates is created `0600`; its WAL and shared-memory files follow. Existing files keep
  their mode.
- `tix demo seed` makes up a password per seed when `--password` is not given, and prints it as before.
- The event stream re-checks its credential before writing an event when the last check is over a second old,
  besides the check on each ping.
- The server logs once when a peer outside `server.trusted_proxies` reports `X-Forwarded-Proto: https` while
  cookie security is `auto`. The container image keeps `auto`, since `always` would break plain-HTTP trials.
