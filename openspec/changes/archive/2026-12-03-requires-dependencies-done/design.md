# Design

## Where it is checked

`applyTransition` already holds every move a person or agent makes, so the rule is checked there, after
the edge, comment and scope checks and before anything is written. A release that names a final status
does not go through it, so `releasableStatus` checks the same rule.

## What counts as open

The same as `open_dependencies`: a dependency that has no completion time and is not in the trash. A
cancelled dependency is finished, because a cancelled state is terminal.

## Dependencies the caller cannot read

They still block. The rule says the work must be finished, and whether it is does not depend on who is
moving the task: if an unreadable dependency did not count, a token confined to one project could finish
work a team gated simply by not being able to see what it waits on. The refusal does not name them. It
says `and 1 task you cannot see`, a count, which discloses no more than the `blocked` flag every read of
the task already carries.

## The sentence

References and statuses only, no titles, since the text travels in error messages and logs. Five are
named; the rest are counted (`and 3 more`), so one task waiting on fifty does not produce a page of
text. The error carries the readable references in its `waiting_on` detail for programs.

## Rule on any edge

The rule is allowed on any transition, not only those into a done state: "do not start until what this
waits on is done" is the same check on a `todo -> doing` edge, so the validator does not refuse it.
