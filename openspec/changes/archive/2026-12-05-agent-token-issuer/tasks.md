# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `just spec` passes

## 2. Store and service

- [x] 2.1 `api_tokens.issued_by` migration with audit backfill, both engines
- [x] 2.2 Issuer recorded on create and rotation, passed on by agents, none on the SCIM token
- [x] 2.3 `TokenStanding` holds a token to its issuer; `authz.Policy.IssuedScopes`
- [x] 2.4 Role ceiling on SSO provider create and update, SCIM group mapping and SCIM token mint

## 3. Docs and tests

- [x] 3.1 Agents, tenancy, SSO and SCIM docs; `just openapi`
- [x] 3.2 Service and store tests, each watched failing on the old code
