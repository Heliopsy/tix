# Let people issue their own tokens and run their own agents

## Why

Every token path needs `token:admin`, which only the tenant admin role carries. A member who wants
the CLI on a second laptop, a script that reads their tasks, or an agent working a queue has to ask
an admin to mint the credential, and then receive its value from them. That puts every credential
through the one person who should hold the fewest of them, and it pushes people towards sharing an
admin's token instead. The ceiling that makes self-service safe already exists: a token never carries
a scope its issuer does not hold, and a person's tokens are narrowed to their role on every request.

Service accounts have the opposite problem. An agent actor can only be created by hand in the store,
and nothing records whose it is, so nobody but an admin can look after its credentials and nothing
ties it to the person it works for.

## What Changes

- **Your own tokens.** Any signed-in person, viewer, member or admin, standalone or single sign-on,
  may create, list, rotate and revoke the tokens that act as themselves. The ceiling is unchanged:
  scopes the caller holds, `account:read` only for their own account, `global:admin` only for a
  global admin, `scim:provision` only for a tenant admin. A token pinned to a project needs the
  caller to see that project.
- **Speaking for yourself.** Self-service is for a browser or terminal session and for a token that
  carries `account:read` (the one `tix login` stores). An agent's token, or a person's `*` token
  handed to a script, cannot mint, list or revoke the person's other credentials. It can still
  rotate itself, as before.
- **Agents with owners.** `tix actor create HANDLE` creates an agent (a service account). A member
  or admin may; a viewer may not. The creator owns it: they may mint, list, rotate and revoke its
  tokens and pair the mobile app as it, never above their own scopes. Existing agents stay unowned
  and admin-managed. An admin may hand an agent to another person or make it unowned with
  `tix actor transfer`.
- **Held to the owner at use time.** A token acting as an owned agent is narrowed on every request
  to what its owner's role grants now, and to the owner's project grants and restrictions, on top of
  the existing hold to its issuer. Demoting the owner narrows the agent; disabling or removing the
  owner stops it; transferring the agent moves the hold to the new owner at once.
- **Listings do not leak.** Without `token:admin` a reader lists only their own tokens and their
  agents'; naming another actor is refused, and revoking or rotating somebody else's token answers
  not found, the same as a token that does not exist.
- Every surface: HTTP (`POST /api/v1/actors`, `PUT /api/v1/actors/{id}/owner`), the CLI, MCP, the
  browser's Tokens screen, directory and actor screen, the terminal account view, docs, the skill and
  the Bulgarian strings.

## Impact

- `core.Service` gains `CreateAgent` and `SetAgentOwner`; `core.Actor` gains `owner_id`.
- One migration adds `actors.owner_id`.
- `authz` gains `CanManageToken`, `CanCreateAgent` and the action `agent.create`; `CanRotateToken`
  takes the token's holder and owner.
- `CreateToken`, `ListTokens` and `RevokeToken` no longer declare `token:admin` in the registry: the
  scope they need depends on whose token they are handed.
- tix-mobile can offer token creation to non-admins on servers with this version.
