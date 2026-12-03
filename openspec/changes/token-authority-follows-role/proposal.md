# Token authority follows the owner's role

## Why

A person's API token kept the scopes it was minted with after the person was demoted or removed from
the tenant, while sessions and app passwords re-read the role on every request. A delegate holding
`user:admin` without `*` could grant the admin role or reset an admin's password. Idempotency records
kept minted secrets for their whole window and replayed them to any credential of the same actor. An
admin password reset left the person's sessions and tokens working, a pinned token could create
projects, and nothing stopped a tenant losing its last admin.

## What changes

- A person's token is narrowed on every request to the scopes their current role grants, and refused
  when they are no longer a member. Removing a member also ends their sessions and revokes their
  tokens in that tenant.
- Granting a role, or changing, resetting, removing or deleting somebody holding one, needs every
  scope that role carries.
- An answer carrying a minted secret is not kept for replay, and a kept answer replays only to the
  credential that sent the request.
- An administrator's password reset ends the person's sessions and revokes their tokens in the tenant.
- A project-pinned token cannot create projects.
- The tenant's last enabled admin cannot be removed, deleted or demoted.
- The require-claim documentation lists the task changes it does not gate.
