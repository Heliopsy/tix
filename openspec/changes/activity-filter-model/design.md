# Design

## Where the filter is answered

The service is the only place an activity expression is read. `query.ParseActivity` parses it and
`ActivityFilter.AuditFilter` turns it into a `core.AuditFilter`; the service puts that into the request's
`And`, so the expression narrows whatever the structured fields selected and never widens them. References
are resolved inside the read transaction: a project key, a task reference, a handle or `me` becomes an ID,
and one that names nothing visible is a not-found error rather than an empty page. A task ID that is not
found is kept, because deleted tasks still have history.

The store applies one predicate builder, `sqlb.ApplyAuditFilter`, shared by both engines; the engines pass
only how a time is bound and which columns free text reads. Exclusions keep rows whose column is NULL, so
`-actor:ada` still lists the system's work.

## Free text

A word matches the record's text, and the service widens it to actors whose handle or name holds it and,
when it reads as a task reference, to that task's entries. Each word is one OR group, so words still AND.
Matching actors reads the directory once, capped at 2000 actors.

## task_id

Comments and artifacts used to be tied to their task only inside the snapshot JSON. A column, written by
`mutation.Audit` and backfilled with `->>` (portable between SQLite 3.38+ and PostgreSQL), makes
"everything about INFRA-5" an index lookup.

## Presentation

`internal/activity` turns entries into subjects and sentences with batched reads through a narrow
interface the service and the web handler both satisfy. The web keeps its HTML form (escaped names, links);
the API returns plain text. Links are web paths, asserted equal to the web routes by a test.

## Trade-offs

- Exclusions are only reachable through `filter`, as with tasks, rather than a second set of `not_`
  parameters.
- Dates in `since:` and `until:` are read in UTC; the browser's From and To boxes still read local time.
- The live terminal tail filters events, which carry no project, task or time window it can match, so it
  refuses those terms by name.
- Facets list at most 500 tokens and 500 actors, and carry no counts: counting every facet under a filter
  reads the whole filtered log on each request.
- A display reads tasks and projects under `audit:read`, within the caller's visible projects, rather than
  through the task and project scopes, because the snapshots already expose the same names to that scope.
