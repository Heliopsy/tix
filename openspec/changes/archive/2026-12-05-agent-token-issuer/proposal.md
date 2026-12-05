# Agent tokens answer to their issuer, and SSO and SCIM roles are capped

## Why

PR #410 held a person's token to that person's current role, but a token an admin minted for an agent kept
the scopes it was minted with. Removing or demoting the admin left every agent token they handed out at
full strength. Separately, a delegate holding `sso:admin` or `tenant:admin` without `*` could configure a
provider that creates or promotes admins, map a SCIM group to admin, or mint the SCIM token, all of which
grant a role the delegate does not hold.

## What changes

- A token records the person who minted it for another actor, `issued_by`. On every request such a token
  is narrowed to what the issuer's role grants now and refused once the issuer is no longer a member or is
  disabled. An agent minting a token passes on its own issuer; another admin rotating a token becomes its
  issuer. Existing tokens take their issuer from the audit entry that minted them.
- The tenant's SCIM token names no issuer and keeps working after the admin who enabled SCIM leaves.
- Creating or editing an SSO provider needs every scope of its default role and of each mapped role.
  Mapping a SCIM group needs every scope of the role, and minting the SCIM token needs the admin role.
