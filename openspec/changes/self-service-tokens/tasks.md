# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `openspec validate self-service-tokens --strict` passes

## 2. Storage

- [ ] 2.1 Migration adding `actors.owner_id`
- [ ] 2.2 SQLite and PostgreSQL read and write an actor's owner

## 3. Policy and service

- [ ] 3.1 `authz.CanManageToken`, `CanCreateAgent`, the `agent.create` action, `CanRotateToken` taking the holder
- [ ] 3.2 `CreateToken`, `ListTokens`, `RevokeToken`, `RotateToken` and token pairings on the self-service rules, not found for a stranger's token
- [ ] 3.3 A pinned token needs `project:read` in its project
- [ ] 3.4 `CreateAgent` and `SetAgentOwner` with audit and events
- [ ] 3.5 `TokenStanding` holds an owned agent's token to its owner; project scopes intersect with the issuer's and the owner's
- [ ] 3.6 Service tests for every allow and deny, run under `-race`, guards watched failing

## 4. Surfaces

- [ ] 4.1 HTTP routes, registry entries, `just openapi`, HTTP tests for status codes and listings
- [ ] 4.2 CLI `tix actor create`, `tix actor transfer`; token commands for non-admins
- [ ] 4.3 Terminal account view offers self-service tokens; agent operations exempt with the reason
- [ ] 4.4 Browser: Tokens screen for everyone, New agent on the directory, owner and transfer on the actor screen, connect screen
- [ ] 4.5 Bulgarian strings
- [ ] 4.6 Docs, the skill, tix-mobile issue
