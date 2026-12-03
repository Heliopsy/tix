# Tighten second factor self-service, invites and sign-in endpoints

## Why

Changing the second factor needed only an actor with an account behind it, so any token of the person's,
whatever its scopes, could replace the factor, strip it or mint new recovery codes. A token a tenant
administrator minted for a person who also belongs to another tenant reached the same calls, which the
administrative clear refuses for such a person. Starting an enrolment overwrote a confirmed one.

The rule that an invite never sets the password of an account belonging to another tenant was checked only
when the invite was written, not when it was accepted or re-issued. Accepting an invite also skipped the
tenant's "password sign-in disabled" setting. The SSH key sign-in bound its signature to whatever host the
request named, and the HTTP sign-in routes had no throttle of their own.

## What changes

- A token changes or proves its owner's second factor only when it carries `account:read`.
- Starting an enrolment over a confirmed factor is refused; remove it first.
- Accepting and re-issuing an invite repeat the other-tenant check; accepting honours password sign-in
  disabled.
- An SSH key sign-in challenge is issued and verified only for a host the server answers as.
- Sign-in posts are throttled per client address and may answer 429.
