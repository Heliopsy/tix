# Close three gaps left by self-service tokens

## Why

Review of `self-service-tokens` found three low-severity gaps.

- An admin rotating a token by name could be blocked by any member minting a token of the same name,
  because every token the admin may manage counted the same, so the rotation was refused as ambiguous.
- The local and sandbox bootstraps now refuse to run as a person who holds `local` or `visitor`, and tell
  the operator to rename them, but nothing could rename a handle.
- An import treated any account-less actor whose handle starts `ext-` as its own placeholder and matched
  every actor by handle, agents included, so a member could have an import hand work to their agent.

## What Changes

- **Rotation by name follows precedence.** The caller's own token first, then its agents', then those of
  unowned agents. Another person's token, or one of an agent somebody else owns, is chosen by name only
  with `--actor`. Two tokens of the same rank are still refused as ambiguous.
- **Renaming a handle.** `RenameActor` gives a person or an agent a new handle and keeps its identifier.
  It needs `user:admin`, records `actor.rename` and an `actor.renamed` event, and refuses a handle in use,
  a reserved one, one starting `ext-`, and tix's own actors. Surfaces: `PUT /api/v1/actors/{id}/handle`,
  `tix actor rename OLD NEW` and `tix user rename OLD NEW`, Rename on the actor screen, and the handle field
  of the terminal's people edit form, so it works over SSH too. An agent has no terminal screen, which the
  registry records as a limitation. The local and sandbox refusals name the command.
- **Imports keep off people's agents.** An agent with an owner is never matched by handle, email or name,
  nor taken for a placeholder. Only a person-kind actor without an account counts as a placeholder.
- **`ext-` is reserved.** Every path that names a new actor refuses a handle starting `ext-`, except the
  import creating its own placeholder. The sign-in pickers move such a name to `ext_`.

## Impact

- `internal/service` (`token.go`, `rename.go`, `agent.go`, `ssolink.go`, `syncusers.go`), the store's
  `SetActorHandle`, a route, two commands, the actor screen and its strings.
- Text that quoted an old handle, a comment's `@mention` or a saved filter, is not rewritten. Everything
  stored points at the actor's identifier.
