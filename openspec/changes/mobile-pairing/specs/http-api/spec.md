## ADDED Requirements

### Requirement: Pairing routes

`POST /api/v1/pairings` SHALL create a pairing and answer `201` with the code, the server address
and the `tix://pair` link, once. `POST /api/v1/auth/pair` SHALL redeem a code without a credential,
in the tenant `X-Tix-Tenant` names, and SHALL be throttled with the sign-in routes.

#### Scenario: The link is built on the request's address

- **WHEN** a pairing is created over the API on a server with no `server.public_url`
- **THEN** `server` is the scheme and host the request arrived at and `link` carries it

#### Scenario: Redemption is throttled

- **WHEN** one address sends more redemptions than the sign-in allowance
- **THEN** the next answers `429` with `Retry-After`
