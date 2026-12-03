# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `just spec` passes

## 2. Service and policy

- [x] 2.1 `authz.Policy.TokenScopes` and `service.TokenStanding`, used by both token lookups
- [x] 2.2 Member removal ends sessions and revokes tokens
- [x] 2.3 `authz.Policy.CanGrantRole` on create, update, delete, invite, member add and remove
- [x] 2.4 Secret-bearing answers are not kept; idempotency fingerprints bound to the credential
- [x] 2.5 Admin password reset ends sessions and tokens
- [x] 2.6 `project.create` action, not confinable to a project
- [x] 2.7 Last admin guard

## 3. Docs and tests

- [x] 3.1 Docs for tokens, users, idempotency and require-claim
- [x] 3.2 Server and service tests, each watched failing on the old code
