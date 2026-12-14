# `tix claim exec` — the loop in one command

The claim, renew and release loop as one command around a child process.

Claims, runs a child process while renewing the lease on a ticker, then
releases with the child's exit status recorded as the result. Prefer it
whenever the work is a command, because the renewal is handled for you and a
kill takes the renewal with it:

```sh
tix claim exec --ref default-2 --on-start doing -- make test
tix claim exec -p default -s todo --on-start doing --on-failure blocked -- ./worker.sh
```

| Flag | Effect |
| --- | --- |
| `--ref` | claim this task instead of the next eligible one |
| `--on-start` | move here as the task is claimed (often required, see below) |
| `--on-success` | release status on exit 0 (default `done`) |
| `--on-failure` | release status on nonzero exit |
| `-p / -s / -l / --ttl / --actor` | same as `claim next` |

It prints `claimed REF until <deadline>` to stderr before starting the
child; `-q` suppresses that.

Both the start and the release status must be reachable from the status the
task is in at the time. The built-in workflow has no `todo`→`done` edge, so
skipping `--on-start doing` means the release fails **after the child already
ran**: the child's side effects land, then

```console
error: invalid: workflow "default" has no transition from "todo" to "done"
```

and the process exits `2`, not the child's status. The task is left claimed
under a lease nobody is renewing, so it comes back when the lease lapses.
Always set `--on-start` unless you know the workflow allows a direct edge.

`--on-start` is the claim's own `--start-status`: the move happens in the
same write as the claim. A task already in that status stays put. A status the
task cannot reach in one step is refused, **nothing is claimed**, and the
child never runs:

```console
$ tix claim exec --ref default-2 --on-start done -- true
error: precondition_failed: cannot move task "default-2" from "todo" to "done"; allowed targets are doing, blocked, cancelled
```

That is exit `6` (exit `2` for a status the workflow lacks), which is not in
exec's table below, so a child exiting `6` and a refused `--on-start` look
alike; read the message.

Exec's exit codes are not the normal table, because the child's own exit
status is threaded through:

| Exit | Meaning |
| --- | --- |
| `3` | no eligible task; the child never started |
| `4` | the lease was lost mid-run |
| `2` | the release was illegal (see above); the child may already have run |
| anything else | the child's own exit status |

2, 3 and 4 can collide with a real child exit code. If that distinction
matters, claim explicitly with `claim next`/`claim task` instead, or check
whether the child produced its expected output.

If `claim exec` itself is killed, renewal stops with it and the lease just
expires on schedule, with no cleanup step needed.
