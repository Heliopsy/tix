# Tasks

## 1. Spec

- [x] 1.1 Proposal, design and delta specs; `openspec validate self-service-tokens --strict` passes

## 2. Storage

- [x] 2.1 Migration adding `actors.owner_id`
- [x] 2.2 SQLite and PostgreSQL read and write an actor's owner

## 3. Policy and service

- [x] 3.1 `authz.CanManageToken`, `CanCreateAgent`, the `agent.create` action, `CanRotateToken` taking the holder
- [x] 3.2 `CreateToken`, `ListTokens`, `RevokeToken`, `RotateToken` and token pairings on the self-service rules, not found for a stranger's token
- [x] 3.3 A pinned token needs its project to be visible to the caller
- [x] 3.4 `CreateAgent` and `SetAgentOwner` with audit and events
- [x] 3.5 `TokenStanding` holds an owned agent's token to its owner; project scopes intersect with the issuer's and the owner's
- [x] 3.6 Service tests for every allow and deny, run under `-race`, guards watched failing

## 4. Surfaces

- [x] 4.1 HTTP routes, registry entries, `just openapi`, HTTP tests for status codes and listings
- [x] 4.2 CLI `tix actor create`, `tix actor transfer`; token commands and `tix login --tenant` for non-admins
- [x] 4.3 Terminal account view offers self-service tokens; agent operations exempt with the reason
- [x] 4.4 Browser: Tokens screen for everyone, New agent on the directory, owner and transfer on the actor screen, connect screen
- [x] 4.5 Bulgarian strings
- [x] 4.6 Docs, the skill, tix-mobile issue

## 5. Security review

- [x] 5.1 Reserved built-in handles on every creation path; local and sandbox bootstraps refuse squatters
- [x] 5.2 Rotation capped at the rotating token's expiry; a token rotates only itself unless it speaks for the person
- [x] 5.3 Token names unique per actor; identical not-found answers when rotating
- [x] 5.4 At most 20 agents per person without token:admin; handle pickers fall back to a random suffix
