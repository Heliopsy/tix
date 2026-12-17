# Pair the tix mobile app by scanning a code

## Why

Connecting the tix mobile app means typing the server's address, the tenant and then a password or a
long API token on a phone keyboard. For a service account it means minting a token, copying it to
the phone somehow and pasting it. People do this by mailing the token to themselves, which leaves a
live credential in an inbox. A code shown on a screen the person already has open, scanned by the
app, removes the typing and the copy.

## What Changes

- A **pairing** is a one-time code for one actor in one tenant. It lives ten minutes, works once and
  is stored only as its SHA-256. It is drawn as a QR code holding a `tix://pair` link with the
  server's address, the tenant key and the code, and never a token or a password.
- Two kinds:
  - a **sign-in pairing** (no scopes) signs the caller's own person in on the app, as an app's
    password sign-in on the command line surface would, second factor included;
  - a **token pairing** (with scopes) mints an API token for an actor, the caller or a service
    account, with the scopes, project, expiry and claim requirement chosen when pairing. Creating
    one needs exactly the rights minting that token needs.
- The app redeems the code without a credential at `POST /api/v1/auth/pair`, throttled like a
  sign-in. A wrong, used or expired code all answer the same `401 invalid credentials`.
- Creating and redeeming write `pairing.create` and `pairing.redeem` audit entries. What the app
  receives is an ordinary session or token, listed and revoked as any other.
- Every surface: `tix pair` (QR on the terminal, the link as text, `-o json`), the mobile app in
  the terminal interface's account add form (locally and over SSH), the browser's settings screen ("Connect the
  mobile app"), a service account's actor screen and the tokens screen, the HTTP API and MCP.

## Impact

- `core.Service` gains `CreatePairing` and `RedeemPairing`; two registry entries.
- One migration adds `pairings`.
- `api/openapi.yaml` gains `POST /api/v1/pairings` and `POST /api/v1/auth/pair`.
- tix-mobile implements the scan and the redemption against the documented link and route.
