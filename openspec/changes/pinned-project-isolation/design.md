# Design

## Not found rather than forbidden

`authorizeTask` turns a forbidden for a task outside the caller's pin into the not-found a missing
reference gets. Only task references change: a project key named by a pinned token is still refused as
forbidden, which is what every project route answers, and a project key is already visible in a task
reference.

## Blocked stays as read

A pinned token still sees `blocked` on its task when an open dependency sits in a project it cannot
read. This was decided with the dependency read scope: the task is held, and hiding that would only
make the next transition fail with no reason given. Nothing is named.

## Tags

The tag vocabulary is tenant-wide, so a pinned token sees only the tags its own project uses. This
needs one store query, `ListProjectTags`, in both engines. Bundle export for a pinned token carries
the same set.

## Sweep and wake

Both still read up to `limit` due rows tenant-wide and then keep the pinned project's. A pinned caller
can therefore clear fewer than it could, while the server's own sweeper clears the rest; it never
touches another project.

## Comments

The rule lives in `authz.Policy.CanReviseComment`. A pinned token with tenant:admin does not moderate:
moderation reaches every project's threads.
