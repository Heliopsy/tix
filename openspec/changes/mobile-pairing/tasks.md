# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `just spec` passes

## 2. Storage

- [x] 2.1 Migration adding `pairings`
- [x] 2.2 SQLite and PostgreSQL create, read and take a pairing, pruning expired rows

## 3. Contract and service

- [x] 3.1 `core.CreatePairingInput`, `core.IssuedPairing`, `core.PairingResult`, the link format
- [x] 3.2 `CreatePairing` with the token and sign-in rights, audit and event
- [x] 3.3 `RedeemPairing`: single use, expiry, uniform refusal, second factor, audit and event

## 4. Surfaces

- [x] 4.1 HTTP routes, sign-in throttle, refusal log reason, registry entries, `just openapi`
- [x] 4.2 CLI `tix pair` with the terminal QR code, the link and `-o json`
- [x] 4.3 Terminal interface: the mobile app in the account add form, locally and over SSH
- [x] 4.4 Browser: settings, actor screen and tokens screen, shown once to the creator
- [x] 4.5 Bulgarian strings
- [x] 4.6 Docs and the skill
