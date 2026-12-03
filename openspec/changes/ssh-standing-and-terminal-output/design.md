# Design

## Standing

`service.StandingWithdrawn` is what tokens and sessions already ask on every request. The SSH lookup
calls it inside the same tenant-scoped read that loads the actor and its role, so the first
connection and every recheck answer the same question. Keys are not revoked on an account disable
in other tenants: like tokens, they stop working while the mark stands and work again if it is
lifted.

Live interfaces reuse the hosted command's recheck (`stillStanding`) from the keepalive watchdog,
on its own ticker at `RecheckInterval`. A change of actor, tenant or role closes the session with a
line on standard error, as an administrator ending a connection does.

Removing a member revokes the actor's keys in that tenant in the same transaction. Put back later,
the person enrols a key again, as after `user rm`. The empty-role refusal covers keys left from
before this change.

## Unauthenticated connections

The ssh package's `HandshakeTimeout` bounds accept-to-authentication. A `ConnCallback` takes a slot
per source address and overall, refusing the connection before it is greeted when either cap is
full; `AuthLogCallback` gives the slot back on successful authentication, and closing the
connection gives it back otherwise. Signed-in sessions never count, so people behind one NAT are
limited only while handshaking. A PROXY protocol header is awaited for no longer than the
handshake deadline. The limits are listener options with defaults, not configuration keys.

## Terminal output

`output.ForDisplay` copies a value with every string passed through `Sanitize` before the table
formatter and the event line render it, so the painter's own colours are untouched and the data
cannot add escapes of its own. The caller's value is not changed and the machine formats never see
the copy. The few command reports written with `fmt` (stats, whoami, import, task link, errors) go
through the same functions.

The terminal interface is not changed here: its renderer already drops every sequence but SGR.
