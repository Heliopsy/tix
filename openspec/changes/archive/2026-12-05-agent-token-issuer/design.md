# Design

## Recording the issuer

`api_tokens.issued_by` holds the person actor who minted a token for somebody else. It is set when the caller
is a person with a membership in the tenant. The shell holding the database and a global admin standing in a
tenant are not members, so their tokens name no issuer and keep what they were minted with, as before. An
agent minting with its own token passes on that token's issuer, so a chain of agents ends at a person.

`service.TokenStanding` already narrows a person's token. It now also reads the issuer: withdrawn or not a
member refuses the token, otherwise `authz.Policy.IssuedScopes` intersects the scopes with the issuer's
current role. Scopes held only when named are kept, except `scim:provision`, which also needs an issuer who
is still a tenant admin.

The check is at verify time rather than a revocation on removal, so demotion narrows and re-promotion
restores, the same as a person's own token.

## The SCIM token

The token `tix tenant scim enable` mints belongs to the tenant's `scim` agent and is documented to survive
the admin who set it up. That admin is often among the people the provider later deprovisions, and killing
the token mid-run would stop provisioning. It names no issuer. Minting it now needs the whole admin role
instead.

## Backfill

The migration sets `issued_by` from the `token.create` or `token.rotate_other` audit entry of each token when
that entry names a person of the same tenant other than the token's actor, skipping the SCIM agent's tokens.
A token minted by an admin who has since left stops working on upgrade, which is the intent.

## Role ceilings for SSO and SCIM

A provider with `auto_create` grants its default role to whoever its identity provider vouches for, and a
group mapping grants or raises roles at every sign-in. Configuring either is granting the role, so the same
`CanGrantRole` ceiling as user creation applies to the provider as it would be stored, on create and on
every edit. The default role stays `member` unless set.
