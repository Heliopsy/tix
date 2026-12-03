# SSH standing and terminal-safe output

## Why

The SSH listener resolved an enrolled key without asking whether its actor or account was disabled,
so a SCIM deactivation, which keeps the key, and an account disable made in another tenant, which
revokes keys only where it was made, left SSH access in place. An open board or watch was never
rechecked at all. A key whose member had been removed still opened a session with no role.

Connections that had not authenticated were bounded only by the 30-minute idle timeout, which any
byte refreshes, and nothing capped how many could wait at once.

Text written by one member, a task title for instance, reached another member's terminal unchanged
in tables, the event tail, errors and SSH hosted commands, control sequences included.

## What changes

- The SSH key lookup refuses a disabled actor or account, the same check tokens and sessions make,
  and refuses an actor with no membership in the tenant.
- An open terminal interface or watch over SSH resolves its key again every recheck interval and is
  closed when the standing changed, as a hosted command already was.
- Removing a member revokes the SSH keys the actor holds in that tenant.
- A connection that has not authenticated within 20 seconds is closed. At most 10 such connections
  per source address and 100 in all may wait at once; a slot is given back on authentication.
- Tables, event lines and the other human-readable command output render control characters in text
  from the data as visible escapes, and newlines as spaces. JSON, YAML, NDJSON and CSV are unchanged.
