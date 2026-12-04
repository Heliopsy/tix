# Design

## Release signature

GoReleaser runs `cosign sign-blob --bundle` on `checksums.txt`, keyless, from `.github/workflows/release.yaml`.
cosign v3 writes a v0.3 Sigstore bundle holding the Fulcio certificate, the signature, and a Rekor v1
`hashedrekord` entry with its signed entry timestamp.

sigstore-go would verify it, but it brings protobuf, TUF, the Rekor OpenAPI client and their trees, roughly
doubling the module graph of a binary that needs one narrow check. The check is written against the standard
library instead:

- the leaf signature over SHA-256 of `checksums.txt`;
- the certificate's SAN is the release workflow on `refs/heads/main` (the release-please dispatch) or a `v` tag
  (a hand-pushed tag), and its OIDC issuer extension is GitHub Actions;
- the Rekor signed entry timestamp over the canonical entry, with a pinned Rekor key, and the entry's digest,
  signature and certificate equal the bundle's;
- the chain to the pinned Fulcio root, at the logged time.

The roots are pinned from `sigstore/root-signing` `targets/trusted_root.json` rather than fetched over TUF. The
trade-off is that a release signed through a log this binary does not know (a Rekor v2 shard, once Sigstore's
signing config lists one) is refused until the pins are updated; the refusal names the log and the docs give the
manual `cosign verify-blob` path. A test verifies the real v0.71.3 bundle against the pins so a format drift in
cosign's output fails CI.

## Cookie security in the image

Defaulting the image to `cookie_security: always` would make the documented `podman run -p 127.0.0.1:8080:8080`
quickstart, and any plain-HTTP LAN trial, fail sign-in silently, because browsers refuse a `Secure` cookie over
`http://` outside the `localhost` exception, which not all of them make. The image keeps `auto`; the server
logs the misconfiguration the default leaves open instead, once per process.

## Event stream re-check

Checking on every event would cost a credential lookup per event. A one-second floor keeps a busy stream at one
lookup a second at most, and a quiet one at one per ping, while bounding delivery after revocation to a second.
