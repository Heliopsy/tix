# Design

## Where it is computed

`applyTransition` is the one write every status change goes through: `TransitionTask`, each hop of
`TransitionRoute` and its dry run, bulk moves, the web board and forms, the TUI, and CalDAV write-back,
which walks a route. The list is read there, in the same transaction, from the task's dependency edges,
after the move, so a dry run reports what the real move would.

The task's own `Blocked` and `WaitingOn` cannot be reused: a finished task waits on nothing by
definition, so both are empty on exactly the answer that needs them.

## Shape

`TransitionTask` returns `*Task` and the service interface is frozen, so the list is an optional field
on `Task`, set only on the answer to a move, the way `web_url` is set only on reads. It is filled after
the audit entry and event are written, so neither carries it, and no read, listing or export sets it.

Each entry is reference, title and status. No identifiers: the field exists to be read by a person or
quoted back in a message.

Dependencies the caller may not read are left out, as `ListDependencies` leaves them out, so the field
discloses nothing a listing would not.

## What does not warn

- A cancelled state: abandoning work that waits on other work is the normal way to drop it.
- Imports set the status directly rather than transitioning, so they never warn, and a batch import
  would otherwise bury its own summary.
- CalDAV computes the field, but a PUT response has no place for it, so a calendar client sees nothing.
