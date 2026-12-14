# Leases in detail

The lease rules from SKILL.md that an agent needs only when a lease write fails or a worker dies.

## When a lease write is refused

Dropping the token is not a way round it. On a task that is still claimed,
omitting it is refused too, so there is no tokenless back door to the result
list:

```console
$ tix artifact put default-2 --kind result --payload '{"stale":true}'
error: lease_expired: task "default-2" is claimed; supply the lease token
```

When you are the holder and just forgot the token, the error says so and
names the flag. The token is the `lease_token` field of your claim's output:

```console
$ tix task mv default-2 doing
error: lease_expired: task "default-2" is claimed by you; pass the lease_token your claim printed (--lease-token TOKEN on the command line, lease_token over the API)
```

`task mv`'s `lease_expired` only fires when the target status is otherwise a
legal transition from the task's current state. If the transition itself
isn't legal you get the ordinary `precondition_failed`/exit `6` for an
illegal move instead. Check the error text, not just that `mv` failed.

## Crash recovery — why this is safe

Expiry is lazy. There is no sweeper in the path and nothing has to be running:
once `lease_expires_at` has passed, the queue reads the row as unclaimed, so a
crashed agent's task becomes claimable again on its own. Kill `-9` an agent
mid-work and another `claim next` picks the task up, with no cleanup step.

That is the whole durability argument, and it is why the unit of loss is one
task rather than a plan. [reference/recovery.md](recovery.md) has
the transcript.

**The trap: a crashed task is claimable again but its status has not moved.**
The row stays in `doing`. So a worker draining the queue with
`claim next -s todo` will **never see it again**: it answers
`no_task_available`, exit `3`, while the task sits there claimable in `doing`.
Verified against a killed agent.

`tix claim sweep` is what puts the status back: it reverts any state whose
workflow marks `revert_on_lease_expiry`, and the built-in workflow reverts
`doing` → `todo`. It runs from cron, or on a ticker inside `tix serve`. So:

- If something runs the sweep, `-s todo` is a safe filter.
- If nothing does, do not scope by status at all, or sweep yourself first:
  `tix claim sweep --dry-run` reports what it would revert, `tix claim sweep`
  does it, and `--limit` caps one run.
- `tix status` tells you which world you are in: it reports how many servers
  are attached and how many **leases have expired and are unswept**. A nonzero
  count there with no server attached means nothing is sweeping.

An operator holding `task:reclaim` can end a *live* lease without its token,
for a worker that died without releasing:

```sh
tix claim reclaim REF --reason 'agent host died'
```

That frees the lease and leaves the status alone: it does not apply
`revert_on_lease_expiry` and it does not reopen anything, because reopening
work is `tix task mv`, made as its own decision. A task holding no live lease
is `conflict`, exit `4`. A finished task cannot be reclaimed, and neither can
one whose lease already lapsed, since there is nothing left to take.
`task:reclaim` is a scope of its own and is not implied by `task:claim`.
