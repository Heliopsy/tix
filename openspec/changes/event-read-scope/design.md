# Design

## Redact, not drop

The event's subject is a task the subscriber may read, and the change is real for that task: a
dependency added to it makes it blocked, and a client keeping a mirror needs the signal to read it
again. Dropping the event would leave that mirror stale and would make the stream disagree with a
read of the task, which still says `blocked`. Removing the fields that name the far task matches
what a read answers (the task waits, on nothing named) and what `tix dep ls` already leaves out.

## Which fields

The far end of an event is decided by its type and payload, in `farEnds`:

| Event | Field removed | Names |
| --- | --- | --- |
| `dependency.added` | `depends_on` | the dependency's reference |
| `task.updated` with `removed` | `depends_on` | the removed dependency's reference |
| `task.updated` with `from_ref` (a move) | `ref`, `project` | where the task went |
| `task.created` with `copied_from` | `copied_from` | the source task's reference |
| `comment.added` with `copied_from` | `copied_from` | the source comment's ID |

A reference is resolved to the task it names now, aliases included, and is kept when that task is in
a project whose events the subscriber receives. A reference that resolves to nothing is removed.

## Where

At the delivery boundary in `internal/service`: `PollEvents` confines each page, `Subscribe` each
event it forwards, and the WebSocket hub calls the same functions for each replay batch and once per
live event, shared by every connection. The outbox, the audit log and webhooks are untouched;
webhooks already need `webhook:admin`, which a pinned token cannot hold, and the audit log refuses a
pinned token.

## Cost

Nothing for a subscriber who reads every project, and nothing for an event that names no second
record. Otherwise one read transaction per poll page, replay batch or live event, resolving each
distinct reference once; the live fan-out resolves an event once for every connection. There is no
cache across reads, so a task that moves later is never judged by where it used to be.
