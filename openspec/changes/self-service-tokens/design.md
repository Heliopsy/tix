# Design: self-service tokens and owned agents

## Who may manage which token

The service resolves the token's holder (the actor it acts as) and, for an agent, its owner, and asks
`authz.Policy.CanManageToken(actor, TokenHolder{ActorID, OwnerID, ProjectID})`:

1. `token:admin` decides as before: every token of the tenant, refused to a project-pinned caller.
2. Otherwise the caller has to be speaking for themselves: a session (browser, terminal, SSH key,
   `tix login`'s session token is a token, see below), or a token that names `account:read` and is
   not pinned to a project. That is `CanManageSessions`' rule. The token `tix login` stores carries
   `account:read`; an agent's `*` token does not, so a script holding one cannot mint itself a wider
   or longer-lived sibling, nor revoke the person's sign-in.
3. And the holder has to be the caller itself, or an agent whose owner is the caller.

Rotation keeps one rule of its own: a token may rotate itself, pinned or not, and a signed-in person
their own tokens. Anything else, a script's token rotating a sibling of the same person included, goes
through `CanManageToken`. A rotation by a token without `token:admin` of any token but itself is capped
at the rotating token's expiry, as minting is (`withinMinter`); otherwise a one-hour login token could
rotate an immortal token into another immortal one. A token rotating itself keeps its lifetime.

The ceiling on scopes is `checkMintScopes`/`checkMintTarget`, unchanged: every scope held by the
caller, `global:admin` only for a global admin holder, `account:read` only for the caller's own
person, `scim:provision` only from a tenant admin. A pinned token additionally needs the project to be
visible to the caller once its pin, grants and restrictions are applied (a hidden one is not found),
so a member cannot mint a token for a restricted project they cannot see.

### Not found, not forbidden

Without `token:admin`, revoking or rotating a token that is not the caller's or their agent's
answers `not found`, exactly as an identifier that names nothing. A forbidden answer would confirm
that the identifier, or for rotation the name, belongs to somebody. Listing another person's tokens
stays `forbidden`: the actor is public in the directory, so there is nothing to hide about it, and the
refusal names `token:admin`.

Token names are unique per actor, not per tenant (migration `token_name_per_actor` swaps the partial
index). Tenant-wide names made every name a probe once viewers could mint ("is there a token called
deploy?") and let a viewer squat a name an admin wanted. Revocation is by identifier, and the admin
listing names each token's owner, so the original reason for tenant-wide names is gone. Rotation by
name resolves among the tokens the caller may manage: its own first, then its agents', every token for
`token:admin`. A name several of those carry is refused asking for the identifier or `--actor`. Every
miss reads the same `api token "REF" not found`, whether nothing holds the reference or somebody else
does, with or without `--actor`.

### Reserved handles and squatting

`local`, `visitor`, `system` and `scim` name the actors tix creates for itself, and the bootstraps find
them by handle. `core.ReservedHandle` lists them and `handleFree` refuses them on every path that names
a new actor: agents, people, invites, tenant admins, sync placeholders, and the sign-in pickers skip
them. The local and sandbox bootstraps also refuse an actor under their handle that is not one they
could have made (a user kind with no account and no owner, `core.BuiltInActor`), so a database that
already holds a squatter fails loudly instead of running the operator as it.

A person without `token:admin` owns at most 20 agents, so one member cannot hold a long run of
handles. The SSO, sign-up and SCIM pickers try the name, then its first 20 numbers, then a random
8-character suffix, so a person signing in is never refused because their name was taken.

## Agents

An agent is an actor of kind `agent` with no account. Until now the product had no way to create
one; demos and tests wrote the row directly. `CreateAgent` adds one:

- **Who.** `authz.Policy.CanCreateAgent`: the caller speaks for themselves (rule 2 above), and holds
  `task:write` tenant-wide (action `agent.create`), which is the member role and above. A viewer may
  not: an agent exists to do work the viewer could not. `token:admin` may as well.
- **Owner.** The creating person, when they are a member of the tenant. A caller with no membership
  (the shell holding the database, a global admin visiting) creates an unowned agent.
- **Role.** None. An agent has no membership; what it may do is its token's scopes. So an owner
  cannot give their agent a role at all, let alone one above their own. A project grant to an agent
  only ever narrows its token, as before.

`SetAgentOwner` needs `token:admin`. The new owner has to be a person who is a member of the tenant
and not disabled; an empty owner makes the agent unowned again (admin-managed). Both write an audit
entry (`agent.create`, `agent.owner`) and an event (`agent.created`, `agent.owner_changed`) on the
`actor` subject, which only `user:admin` subscribers receive.

`owner_id` is a plain column without a foreign key on purpose. A foreign key would need `ON DELETE
SET NULL` or a cascade; setting it null when the owner is deleted would turn an owned agent into an
admin-managed one whose tokens nobody holds back. A dangling owner reads as withdrawn instead, so the
agent's tokens stop until an admin transfers it.

## Held at use time

`TokenStanding` already narrows every token on every request:

- a person's own token to the person's current tenant role, stopped when they leave or are disabled;
- a token issued for another actor to the issuer's current role, stopped when the issuer leaves or is
  disabled.

It now also holds a token acting as an owned agent to the owner the same way, whoever issued it.
An admin minting for somebody's agent is therefore still capped by the owner, and a transfer moves the
cap with no token rewritten.

Project grants and restrictions were applied to the actor a token acts as, which for a person's own
token is the person, and for an agent is the agent. The person behind an agent token was not
consulted, so an owner held to `viewer` in project OPS by a grant could still write there through
their agent. `projectScopesIn` now intersects the agent's own project scopes with those of each
person the token answers to (its issuer and its owner), read as that person's session would hold
them. A tenant admin behind it narrows nothing. A project hidden from the owner is hidden from the
agent.

The rest of the hold is unchanged and tested rather than rebuilt: a project-pinned token whose
person cannot see the project reads it as missing, because the pinned project is narrowed like any
other.

## Surfaces

- HTTP: `POST /api/v1/actors` creates an agent, `PUT /api/v1/actors/{id}/owner` sets or clears its
  owner. `GET /api/v1/tokens?actor_id=` lists an owned agent's tokens to its owner. MCP picks them up
  from `api/openapi.yaml`.
- CLI: `tix actor create HANDLE [--display-name]`, `tix actor transfer HANDLE --owner PERSON|--none`.
  `tix token create/ls/rm/rotate` and `tix pair --actor` work for non-admins on the rules above.
- Browser: the Tokens screen (`/admin/tokens`) is reachable from Settings for everyone and lists the
  reader's tokens and their agents'. The directory has a New agent button for a reader who may create
  one; the actor screen names the owner, offers the owner the credential links and pairing, and offers
  a tenant admin the transfer.
- Terminal: the account view already lists, issues, rotates and revokes the reader's own tokens; it
  is now offered to non-admins who speak for themselves. Creating and transferring agents is exempt,
  with the reason recorded in the registry: the terminal has no directory view to do it from.
