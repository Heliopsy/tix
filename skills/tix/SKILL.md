---
name: tix
description: Drive tix, a task tracker built as one shared queue for humans and AI agents, entirely from its `tix` CLI. Use this whenever a task says to use tix, whenever you need durable task state that survives your own process dying, whenever you need to claim and work a queue of tasks under a lease, or whenever you see `tix` referenced in a repo, CI job, or agent instructions. `tix mcp` serves the same API as MCP tools for a client that wants them, but this skill drives the CLI, which reaches everything. Covers writing your own plan down as tasks before starting, claiming with a short lease and renewing it as you work, the claim/lease/release loop, posting progress comments on bigger tasks, `tix claim exec`, crash recovery, exit codes, machine-readable output, comments and artifacts, dependencies and subtasks, and `tix status`.
license: AGPL-3.0-or-later
metadata:
  version: "26"
  verified-against: tix f12f12fe (2026-11-11)
---

# tix

One queue, shared by people and agents. This file is the whole hot path: the
loop you run constantly. Four reference files sit beside it for the things you
need once in a while:

- [reference/queries.md](reference/queries.md): the filter language, deadlines,
  sorting and paging, the actor directory, `tix stats`, `tix watch`.
- [reference/setup.md](reference/setup.md): targets and contexts, API tokens
  and scopes, app passwords for CalDAV (`tix dav`), `tix serve`, `tix mcp`,
  workflows and custom fields, the audit log, import/export, sync, webhooks,
  bundles, retention.
- [reference/ssh.md](reference/ssh.md): serving the terminal interface over
  SSH, running tix commands over SSH with only a key, enrolling keys, and
  `tix login --ssh-key`.
- [reference/recovery.md](reference/recovery.md): the worked crash transcript
  this skill's claims were verified against.

If the person you are helping is new to tix and has nothing set up yet, use
the getting-started skill first
([tix-getting-started](https://github.com/heliopsy/tix/blob/main/skills/tix-getting-started/SKILL.md)):
it asks how they want to use tix and walks the setup. This one assumes tix is
already reachable.

The commit this file was checked against is the `verified-against` field above,
and nowhere else. `cmd/skill_test.go` reads that field and fails if it names a
commit that is not an ancestor of HEAD, or if any file in this skill names a
command or flag the CLI does not have. Run `tix version` against the build you
are driving; if it is much newer than that commit, trust `tix <command> --help`
where the two disagree.

## First: check where you are writing

Before any other tix command, find out where your commands go:

```sh
tix whoami
```

It prints four lines. `target` is either `server URL` or
`local database PATH`; `token` says whether an API token is presented and
where it came from.

- **The person expects a server and `target` says `local database`:** stop.
  Do not add, move or claim anything; it would land on this machine and nobody
  on the server would see it. Ask for the server URL and an API token (the
  server's `/connect` page prints the whole line), then run:

  ```sh
  tix ctx add work --server https://tix.example.com --token "$TOKEN" --use
  tix whoami
  ```

  and carry on only once `target` names the server and `token` says `yes`.
  The context keeps the token and every command presents it; do not export
  `TIX_TOKEN` as a workaround. `tix login` alone prints a browser session, not a
  token for the command line. `tix login --tenant KEY --context NAME` against a
  server does store one: it signs in to that tenant, mints a token for the
  person's actor there and writes it to the context. That is for a person; an
  agent is handed a token. On a tenant that signs in through single sign-on,
  add `--sso` in place of `--email` and `--password`; it opens the browser. A
  SAML provider signs in only in the browser, so there the person creates a
  token on the Connect screen instead.
- **One person, several tenants:** each context holds one tenant's token.
  `tix tenant ls` lists the person's tenants with the role held in each and the
  context holding a token for it; `tix tenant use KEY` makes that context
  current, and with none it writes nothing and names
  `tix login --tenant KEY` (exit `6`); `--force` skips every check and is only
  for a tenant that does not exist yet. Do not reuse one tenant's token for
  another: it works in its own tenant only.
- **`tix whoami` fails with exit `6`:** nothing is configured, and tix will not
  create a local database on its own. Ask which one the person wants: the
  `tix ctx add` line above for a server, or `tix init` for a local database.
- **Exit `5` naming "needs an API token":** the server is set but no token is.
  Add one with `tix ctx add ... --token`, as above.
- **Exit `5` naming "this token requires a claim on REF":** your token was
  minted with `--require-claim`, so you change a task (move, edit, tag,
  project move, delete) only while you hold a live claim on it. Run the
  command the message names, `tix claim task REF --start`, then retry with the
  lease token. Do not ask for a token without the setting to get around it.
- **Exit `5` with reason `second_factor_enrollment_required`:** the tenant's
  second factor policy is on and the person your token belongs to has no
  second factor. Nothing but enrolment works until they add one
  (`tix user totp enrol` on a terminal, or `/settings/totp` in the browser);
  the same token works again afterwards. Do not retry, tell the person. A token
  of an agent actor is never refused this way. See
  [reference/setup.md](reference/setup.md#the-second-factor-policy).
- **Asked to rotate your own token:** `tix token rotate NAME --grace 10m -o json`
  prints the new value once; put it in your context before the ten minutes are
  up. No `token:admin` is needed for the token you run on. See
  [reference/setup.md](reference/setup.md).

While the default local database is in use, every command also prints
`using local database PATH (no server configured; ...)` on standard error,
even under `-q`. If you see that line and expected a server, stop the same way.

## Write your plan down before you start

This is the point of using tix as an agent, and it is the step you are most
likely to skip.

If you are handed an assignment, **decompose it into tix tasks first, then
work them one at a time.** A plan that lives only in your context is lost
completely when your process dies. A plan recorded as tasks costs you one
task's work, because every other task is still sitting in the queue where you
or another agent can pick it up.

```sh
# 1. the assignment, as one parent task
tix task add "ship the retry fix" -p default --priority high -q -o json

# 2. the steps, as subtasks of it, with the ordering and a lease where the default does not fit
tix task add "reproduce the flake" --parent default-1 --lease 15m -q
tix task add "patch and test" --parent default-1 --depends-on default-2 -q
tix task add "update the changelog" --parent default-1 --depends-on default-3 --lease 10m -q

# 3. read back what you committed to
tix task tree default-1
```

A table or a line of text shows a reference with its project key upper case,
as `DEFAULT-1`; JSON, YAML and NDJSON keep the stored `default-1`, so parse
those. Every argument, `-p` value and `project:` filter takes a key or a ref in
any case.

**To add N tasks, call `task add` N times** (or `POST /api/v1/tasks`, or the
MCP task create tool). Do not reach for an import and a mapping file for tasks
you are making up. A plan already written as a list reads in one call with no
mapping, one task per line in quick-add syntax, all lines or none:
`printf 'step one ^default-1\nstep two !high\n' | tix import tasks -p default --lines -`.
`tix import tasks FILE` is for files another tool wrote; see
[reference/setup.md](reference/setup.md).

**Subtasks and dependencies are deliberately different things, and you want
both.**

- `--parent` is **containment**: this work belongs to that work. It groups the
  plan so a reader (or your replacement) sees the shape of it, and it stops the
  parent being deleted out from under the children: `task rm` on a task with
  subtasks is exit `6` unless you pass `--cascade`.
- `--depends-on` is **ordering**: this cannot start until that is finished. It
  is what the queue enforces. A task with an unfinished dependency reports
  `"blocked": true` and `tix claim next` will not hand it out at all.

So `--parent` is for whoever reads the plan; `--depends-on` is for whoever
works it. A plan with only parents lets you claim step three before step one.

Write the steps at the granularity you are willing to lose. One task per unit
of work you could redo from its description alone.

**Keep leases short and renew them; do not front-load a long one.** The lease
is how long a claim holds without a `--ttl`, and it is also how long a step
sits locked after you crash, so every minute you add "to be safe" is a minute
nobody can pick the work up. Agents consistently overestimate here. Size a
step's `--lease` to the stretch of work you expect before you next touch tix,
not to the whole step's worst case: 10m or 15m for a quick edit, nothing at
all (the 30m default) for most steps, and more than an hour only for one
unattended command, which `tix claim exec` renews for you anyway. If a step
runs over, renew (`tix claim renew`, see "Leases") rather than having guessed
long up front. Over the maximum is exit `2` and nothing is created.

Then take them one at a time, leaving a trail as you go, including a comment
for every block and every significant decision (see "Comments, artifacts and
results"). An assignment you split like this is a bigger task, so post its
plan, milestones and final summary as comments on the parent (see "Post
progress on bigger tasks"):

```sh
tix comment add default-2 "reproduced on the third run; it is a race in TestRetry"
tix artifact put default-2 --kind log --file ./test-output.txt --content-type text/plain
```

(Once you have *claimed* default-2, `artifact put` also needs
`--lease-token "$token"`; see "Leases" below. `comment add` never does.)

A file has to fit the tenant's artifact limits, 1 MiB and common document,
data and image types unless the operator or tenant changed them.
`tix artifact limits` prints the ones in force; a refusal names them too.
Without `--content-type` the type comes from the file's extension.

For small steps that do not each deserve a task, a checklist in the
description is enough. A description is Markdown, and `- [ ]` lines are items:

```sh
tix task add "rotate the keys" -p default --body $'- [ ] revoke the old pair\n- [ ] issue the new one' -q
tix task check default-4 1            # tick item 1; `tix task uncheck` clears it
tix task show default-4 -o json | jq .checklist   # {"done":1,"total":2}
```

Items count from 1 in reading order, nested ones included. Pass `--version`
when you read the task first, so a description somebody changed since is a
version conflict, exit `4`, rather than a tick on the wrong line.

When you discover work you did not plan for, add it as a task instead of
doing it silently. An unrecorded detour is lost with your context, for the
same reason an unrecorded plan is.

## The loop

```sh
claim=$(tix claim next -p default -s todo --start -o json -q) || exit $?
ref=$(jq -r .task.ref <<<"$claim")
token=$(jq -r .lease_token <<<"$claim")

# ... do the work; the task is already in doing ...
tix claim release "$ref" --token "$token" --status done \
  --result exit_code=0 --comment "what happened"
```

That is two calls. `--start` moves the task to its first in-progress state
(`doing` on the default workflow) in the same write as the claim, and the
release moves it to `done` and gives the lease up. If you would rather finish
with `task mv`, `tix task mv "$ref" done --lease-token "$token"` also releases
your lease, because the task is finished; there is no release to run after it.

- `tix claim next` picks the highest-priority unblocked, unclaimed,
  **non-terminal** task matching the filter and claims it atomically. No
  filter still excludes `done`/`cancelled` tasks; it does not exclude other
  non-terminal statuses like `blocked`, so scope with `-s todo` if that
  matters, but read the trap under "Crash recovery" before you rely on
  `-s todo` to drain a queue.
- Empty queue (or nothing eligible) is exit `3` with code `no_task_available`,
  not an empty success. Treat it as "nothing to do right now", not an error.
- **Exit `3` is two different answers. Read the code, not just the number.** A
  queue filter naming something this tenant does not have is exit `3` with
  code `not_found`, and sleeping will not fix it: the queue is not empty, the
  question was wrong. `-p nosuchproject` and `-s nosuchstatus` both fail that
  way, before the queue is looked at. If you get `not_found`, fix the filter
  or stop; do not poll. A tag is the one exception: `-l nosuchtag` is an
  ordinary empty queue, not `not_found`.
  [reference/queries.md](reference/queries.md) has the rest, including which
  terms are matched without regard to case.
- `tix claim task REF` claims one named task instead of the next eligible
  one. Exit `4` if it's already held. Unlike `claim next` it does **not**
  screen for `blocked`: it will hand you a task with an unfinished
  dependency. Check `"blocked"` yourself if you claimed by ref.
- A **snoozed** task is invisible to the queue: `claim next` skips it and
  `claim task REF` refuses it with exit `6` (`precondition`) naming the wake
  time, until it wakes on its own or somebody runs `tix task unsnooze REF`.
- A plain claim does **not** transition the task. Pass `--start` to `claim
  next` or `claim task` to move it to the first in-progress state in the same
  write, or `--start-status STATE` to name the state. A task already in
  progress stays where it is. If the move is refused (exit `2` for a state the
  workflow lacks, exit `6` for no edge to it), **nothing is claimed**. `claim
  exec --on-start STATE` starts the task the same way. `--start` is opt-in on
  purpose: a script that claims and then runs `task mv REF doing` itself keeps
  working.
- There is no `tix claim` subcommand that lists leases. To see what is
  currently held (which is how you tell whether another agent is already on
  the queue), ask the task listing: `tix task ls --filter 'claimed:yes'`.
- Without `--ttl` the lease length comes from the task (`tix task edit REF
  --lease 4h`), then the project (`tix project edit KEY --lease-default 2h`),
  then an authored workflow, the tenant and the server, then 30m. The claim's
  `lease` object says which (`"source": "project"`), and `tix task show` prints
  `claims last 2h, from the project`. A `--ttl` above the maximum is exit `2`.
  Renew at a third of the length you were actually granted, not the one you
  assumed.
- Claim with the length you were given, or a `--ttl` close to the time the
  next piece of work really takes, never one sized to cover the whole job.
  Release the moment you finish or stop: a lease held while you do something
  else keeps the task from everybody.

## Leases

A claim mints a `lease_token` and an absolute `lease_expires_at` (UTC, not a
duration, so no clock-drift math). That token is required on every write to the
task's **status or its results**:

- `tix claim renew REF --token T --ttl 15m`: resets the deadline to
  now+ttl (not "extend by").
- `tix claim release REF --token T [--status S]`
- `tix task mv REF STATUS --lease-token T`: required whenever the task is
  currently claimed, **including by you**. The token, not your account, proves
  the claim: two workers can share one account, and a worker whose lease
  lapsed is still logged in. Moving into a finished state (`done`,
  `cancelled`) with your token also releases the lease.
- `tix artifact put REF --lease-token T`: required whenever the task is
  currently claimed. `claim release --result` and `claim exec` already carry
  results under the token, so reach for this one when you are recording
  something mid-run rather than at the end.

**Omit `--ttl` unless you know the default is too short for the next stretch,
and then ask for that stretch, not the whole job.** Without one the length
comes from the task, the project, the workflow, the tenant and the deployment,
30m when none sets it. A long lease is not safety: it is how long the task
stays locked if you die. Renew as you go instead; a renewal with no `--ttl`
resets to the length you were granted:

```sh
tix claim renew "$ref" --token "$token" -q                # another full lease from now
tix claim renew "$ref" --token "$token" --ttl 20m -q      # or the time the next step needs
```

A ttl you do pass is capped at whatever the operator set, 24h at most, and
over that is refused: exit `2`, nothing renewed, old deadline still running:

```console
$ tix claim renew infra-8 --token "$token" --ttl 48h
error: invalid: lease ttl 48h0m0s exceeds the maximum of 24h0m0s
```

Renew again with a shorter ttl, not the same one.

**Keep the token in a variable for the whole run.** Both `task mv` and
`artifact put` need it, and `claim` is the only thing that ever tells you what
it is.

On `claim renew` and `claim release`, `--token` is the *lease* token and
shadows the global API `--token`. Elsewhere `--token` is the API token.

**If your token goes stale (because you didn't renew in time, or someone
reclaimed the task, or someone else claimed it), every such write with that
token fails with exit `4` and error code `lease_expired`:**

```console
$ tix claim renew default-1 --token stale-token --ttl 15m
error: lease_expired: the lease on task "default-1" is no longer held under that token; claim it again

$ tix task mv default-2 done --lease-token agent-a-stale-token
error: lease_expired: the lease on task "default-2" is not held by this token
```

`artifact put` fails the same way with the same message.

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

**Do not retry the write with a fresh guess at the token, and do not force
it.** The right response to exit `4` is: stop, re-`claim next` or `claim
task`, and re-evaluate: the new holder may already be doing the work, or
the task may need to be re-picked up from scratch.

### What the lease covers, and what it deliberately does not

Your **results are yours while you hold the task.** An agent whose lease
expired without noticing can neither move your task nor write over your
result, with its dead token or without one, so you do not have to defend
against it.

Two writes deliberately take **no** token, on a claimed task or any other. Do
not pass one and do not expect a refusal:

- **`tix comment add`.** Comments are discussion, and append-only: nothing
  replaces another. This is how a human talks to you about work you are
  holding, so it has to keep working; it is also the only channel someone in
  the browser has on a task you hold, since a browser session holds no lease.
- **`tix task edit`.** Field edits are shared triage: a human re-prioritising
  or re-assigning live work is the queue doing its job. If you care about a
  concurrent edit, that is what `--version` is for, not the lease. A token
  minted with `--require-claim` is the exception: it edits only tasks its
  actor has claimed, though still without passing the lease token.

`tix comment react ID EMOJI` (and `--remove`) leaves an emoji reaction on a
comment. It notifies nobody, so it is an acknowledgement, never a substitute
for a reply someone is waiting on.

So treat a **comment** as evidence, never a lock: two agents can write
contradictory ones. The **artifact** is what the lease protects, so keep your
token to hand.

Still prefer `claim release --comment` and `--result key=value` when you are
closing the task anyway: one lease-guarded write instead of three, and no token
to pass by hand.

## Crash recovery — why this is safe

Expiry is lazy. There is no sweeper in the path and nothing has to be running:
once `lease_expires_at` has passed, the queue reads the row as unclaimed, so a
crashed agent's task becomes claimable again on its own. Kill `-9` an agent
mid-work and another `claim next` picks the task up, with no cleanup step.

That is the whole durability argument, and it is why the unit of loss is one
task rather than a plan. [reference/recovery.md](reference/recovery.md) has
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

## `tix claim exec` — the loop in one command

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

## Statuses, categories and terminal states

Do not hard-code the five built-in statuses. A tenant can define any workflow,
so **read the states before you move a task**:

```sh
tix workflow get default -o json      # states, transitions, and default_lease
```

Every state carries a `category`, and there are six: `todo`, `in_progress`,
`blocked`, `waiting`, `done`, `cancelled`. The category is how you reason
about a status you have never seen: a state in `waiting` is parked on
something outside the queue, so it is not work you can push forward by
claiming it, and a state in `done` or `cancelled` is `terminal`, which is what
releases a dependency.

The built-in workflow's terminal states are `done` and `cancelled`. **Use
`cancelled` when you abandon work** instead of leaving the task in `doing`
or marking it `done`: it is terminal, so dependants unblock, and it records
that the work did not happen.

`tix task mv REF STATUS --hops` reaches a status the workflow only gets to
through another state: it prints the route, then applies one ordinary
transition per hop, so the audit trail records every state the task passed
through. With `--dry-run` it prints the route, makes every check the real
hops would, and writes nothing. When two
routes are equally short it refuses rather than guessing, and asks you to name
one, written `doing>done`.

## When the work needs a decision you are not entitled to make

Some tasks cannot be finished by trying harder. The requirement is
ambiguous, or the choice belongs to somebody with authority you do not have:
what the retention period should be, which of two behaviours is wanted, whether
an external service may be called at all.

**Do not guess, and do not stall.** Guessing produces work that has to be
redone and a `done` that is not true. Stalling holds a lease on a task nobody
else can take, until it expires and another agent repeats your confusion.

Park it, ask, and release it:

```sh
tix comment add REF "Blocked: should an expired link return 404 or 410? \
I can implement either, and the choice changes the client contract."
tix claim release REF --token "$LEASE" --status blocked
```

The comment is the question and belongs on the task, where whoever answers is
already looking. The status change is what takes the task out of the queue, so
`claim next` stops offering it and no other agent spends a second on it.

This is the right move, not a failure, for three reasons:

- The question is durable. It outlives your process, so it is still there when
  somebody reads the board tomorrow.
- The task is visible as blocked, which is a count on the board rather than
  silence.
- Answering is one comment and one `tix task mv REF todo`, and the work is back
  in the queue for whoever is free, not for you specifically.

Use a state in the `blocked` category for a decision you are waiting on, and
one in `waiting` for something outside the queue that will arrive on its own,
such as a build or a third party. Both keep the task out of `claim next`; they
say different things to the person reading the board.

If the whole task turns out to be wrong rather than merely undecided, use
`cancelled` with a comment saying why. It is terminal, so dependants unblock.

## Exit codes

Same table for every command except `claim exec` (see above). Each
subcommand's `--help` names the codes that command can return; the root
`tix --help` does not print the table.

| Exit | Meaning |
| --- | --- |
| 0 | success |
| 1 | error |
| 2 | usage: invalid flag, bad value, illegal input |
| 3 | not found: a filter term naming nothing, or an empty/no-match queue |
| 4 | conflict: held task, lost lease, version clash, duplicate name |
| 5 | permission denied |
| 6 | precondition failed: illegal transition, task has subtasks, project still holds tasks |
| 7 | upstream failed: a system tix called, such as a sync source, answered badly |

Exit `6` is for things a legal *value* still can't do right now (no edge from
the current status, subtasks blocking a delete); exit `2` is for the value
itself being wrong (unknown status name, self-dependency, a cycle). A
dependency cycle is exit `2` (`invalid`), not `6`.

Never ignore exit `4`. It means your write did not happen and the state you
think you're in is not the state that's actually there.

## Machine-readable output

`-o json`, `-o yaml`, `-o ndjson` (default is `table`), and `-o csv` on
`tix task ls` only. `tix task ls`
streams so large listings never buffer. Machine formats **never** carry
colour escapes, even with `--color` forced. `-q` suppresses diagnostics (not
errors, which still go to stderr with a nonzero exit), and it does not
suppress the command's own result table.

Timestamps in `json`, `yaml`, `ndjson` and `csv` are always RFC 3339 in UTC.
Only the `table` format follows a date preference (the person's own from
`tix user time`, the tenant's default, or the deployment's
`output.time_format`), so never parse a date out of a table.

```console
$ tix claim next -p default -s todo -o json -q
{
  "task": {"ref": "default-1", "status": "todo", "priority": 2, ...},
  "lease_token": "M3eGR7ubYpHzHaUJ3nl-weTlTY1DL2q577Nqk2aHp8M",
  "lease_expires_at": "2026-09-22T10:23:38.942529676Z"
}
```

`priority` is numeric: 1 highest … 5 lowest, 3 is `normal`. `--priority
high` on `task add` maps to `2`.

**A failed listing writes nothing usable to stdout:** a listing that fails
part way through leaves its JSON array *unterminated* on purpose, so a
consumer gets a syntax error rather than a short listing it would believe.
Check the exit status; never infer success from parseable output.

Reading one task or a few:

```sh
tix task show default-1 -o json      # one task
tix task tree default-1              # a task and its descendants
tix task link default-1 --as markdown   # its web address as a Markdown link, for a PR or a chat
tix task ls -s todo --unclaimed -o json
tix task ls --blocked                # only tasks blocked by a dependency
tix task ls --starred                # only tasks you starred
tix task ls --filter 'deploy api' --limit 10 -o json   # find by words, as the browser's ctrl+k palette does
tix task ls --snoozed                # only snoozed tasks, hidden by default
tix task ls --include-snoozed        # snoozed tasks beside the rest
tix task copy default-1 --to work --with-subtasks --link   # a fresh copy in another project
tix task move default-1 --to work    # the same task in another project, under a new number
tix project ls -o json               # the project keys, if you do not know them
tix project ls --starred             # only the projects you starred (tix project star KEY)
```

When the server sets `server.public_url`, every task in `-o json` output (and
in the API and MCP) carries `web_url`, the address a person opens it at. Hand
that to a human instead of building a link yourself; it is absent when the
server knows no public address, and then `tix task link` needs `--base` or a
remote context. `tix task link` also runs over the SSH listener.

`tix project rm KEY` exits 6 while the project holds tasks. Say what happens
to them: `--move-tasks-to OTHER` (renumbered there, statuses mapped onto its
workflow) or `--delete-tasks` (permanent). `--dry-run` shows the mapping first.
In JSON, `deleted` is how many tasks went and a dry run says `would_delete`.

A project's key can change (`tix project edit infra --key ops`). Every
reference changes with it, so `infra-8` becomes `ops-8`, but the old key stays
an alias: an old reference you hold still resolves, and the JSON you get back
carries the new `ref`. Store the `id` if you need a handle that never changes,
and write the `ref` from the latest response rather than the one you started
with.

A fresh database seeds four projects (`default`, `work`, `homelab`, `house`),
so `task ls` with no `-p` spans all of them, while `task add` with no `-p`
lands in `default`. `--limit` (default 25) sizes a page, `--cursor` continues
one, `--all` follows them for you. Tasks the caller starred (`tix task star
REF`) list first under every sort; a star is per actor, so another worker's
stars never reorder your queue, and a token that stars nothing sees the plain
order. Projects take a star the same way (`tix project star KEY`, `tix project
unstar KEY`): yours alone, it lists the project first for you and sets
`starred` in its JSON. The whole filter language, deadlines and sorting are in
[reference/queries.md](reference/queries.md).

A project's JSON may carry an icon as one of `icon` (an emoji or monogram),
`icon_name` (a built-in symbol such as `rocket`) or `icon_image` (the digest of
an uploaded image, fetched with `tix project icon KEY --out FILE`). Set one with
`tix project edit KEY --icon`, `--icon-name` or `--icon-file`; it replaces the
others. None of it affects how tasks are listed or claimed. A tenant carries
the same three fields, set with `tix tenant edit REF --icon`, `--icon-name` or
`--icon-file` and fetched with `tix tenant icon REF --out FILE`.

**Titles are literal unless you pass `--parse`.** `tix task add` stores the
title you give it, `#`, `@` and `!` included, so pass issue titles and commit
subjects as they are. `--parse` reads quick-add syntax out of the line instead:
`tix task add --parse 'Fix login !high #auth @raj due:fri +web ^infra-3'`.
Prefer explicit flags in scripts; `--parse` is for a line a person wrote. A
`due:` date there is read in the order the caller's date format writes dates
(`due:06.11.2026` under `dotted`); `YYYY-MM-DD` reads the same everywhere and is
what to write. Over HTTP the same switch is `"parse": true` on `POST /v1/tasks`,
which reads `YYYY-MM-DD` only.

**A recurring task makes its own successor.** A task whose JSON carries
`recurrence` (set with `tix task add --repeat 'every week'`, changed with
`tix task edit --repeat` or removed with `--no-repeat`) creates the next
occurrence itself when you move it to a done state, in the same write, and
records it as `recurrence_next_id`. Do not create the next one yourself, or
there will be two. Moving it to `cancelled` ends the series instead.

**Columns and lanes are arranged per reader.** `tix view set board done
--hidden`, `tix view set lanes homelab --starred`, `tix view set board doing
--collapsed` (each flag takes `=false` to undo it), `tix view order lanes work
homelab` and `tix view reset board` change how the caller's own boards and
lanes are drawn (views `board`, `lanes`, `lanes:assignee`, `lanes:priority`,
`lanes:tag`, `lanes:due`, `mine`, `project:KEY`), and `tix view ls
board -o json` lists it. It reorders no listing and changes nothing another
actor sees, so an agent has no reason to touch it unless asked to.

**Your own work is `assignee:me`.** In any filter, `me` in `assignee:`,
`creator:` or `claimed-by:` is the caller, so `tix task ls --mine` (the same
as `--filter assignee:me`) lists what is assigned to you and
`--filter claimed-by:me` what you hold. In the browser the same list is My
work, grouped by deadline. `@HANDLE` is short for `assignee:HANDLE`, so
`--filter '@lena tag:ops'` is lena's ops work.

**Saved filters are named filters a person keeps.** `tix filter save NAME
--filter EXPR [--view list|board|lanes] [--sort FIELD] [--shared]` keeps one,
`tix filter ls -o json` lists yours and the shared ones, `tix filter set`,
`tix filter rename`, `tix filter order` and `tix filter rm` change them, and
`tix task ls --saved NAME` lists what one selects, with its sort. A shared
filter is listed for the whole tenant and only its owner or an admin may
change it. They belong to the person who saved them; do not create or rename
one unless asked to.

**Due dates in a calendar app.** `tix calendar create` (or `--filter EXPR`)
prints a private iCalendar address, once, that Google Calendar, Apple Calendar
or Outlook subscribes to; each task with a due date becomes an all-day event.
`tix calendar show` reports the feed without the address, `tix calendar filter
EXPR` changes what it lists (no expression restores "assigned to me, not
finished"), `tix calendar rotate` issues a new address and stops the old one,
and `tix calendar revoke` stops it. Only do this when a person asks: the
address reads their tasks without signing in.

**Your inbox says what concerns you.** `tix inbox ls --unread -o json` lists
items written when somebody mentions you as `@handle`, assigns you a task,
comments on a task you are assigned to or starred, or moves a task assigned to
you; each names the task (`task_ref`), who (`actor_handle`) and the `kind`
(`mention`, `assigned`, `comment`, `status`); `--kind mention,assigned` lists
only those. `tix inbox count -o json` is the
unread count, `tix inbox read ID` and `tix inbox read-all` mark them, and
`tix inbox prefs --mute comment` stops a kind. `tix inbox channel add NAME URL
--format slack|discord|ntfy|generic --kinds mention` sends your items to an
endpoint of your own (`--off` adds it turned off); its secret is printed once, `tix inbox channel test ID`
tries it and `tix inbox channel deliveries ID` shows how it answered. Write `@handle` in a comment to
get a person's attention; your own changes never reach your own inbox.

**Copy rather than retype.** `tix task copy REF` makes a new task with a fresh
reference, in the same project or another (`--to`), keeping the title (or
`--title`), description, priority, tags, assignee, due date, repeat rule and
the custom fields the target defines. It starts in the target workflow's
initial state unless `--keep-status` finds a state of the same name.
`--with-subtasks`, `--with-comments` and `--with-deps` bring those along, and
`--link` records the original as `copied_from_id`. It never copies a lease, so
a copy of a task you hold is unclaimed. Exit `3` on an unknown project.

**Move when it is in the wrong project.** `tix task move REF... --to KEY` moves
the task itself: same id, comments, artifacts, history and links, the next
number in the target. The old reference keeps resolving, so mentions you wrote
still work; use the new `ref` from the answer from then on. The status is kept
when the target workflow has it (`status_kept`), custom fields the target lacks
are listed in `dropped_fields`. A task somebody else holds is exit `4`; your
own claim moves with it.

**Many tasks in one request.** `tix task bulk ACTION REF...` applies `move
--to S`, `priority --priority P`, `tag-add`/`tag-remove --tag T`, `assign
--assignee H` (empty clears), `star`, `unstar`, `copy --project K`, `delete`
or `restore` to up to 500 tasks (`-` reads references from stdin). Each task
is changed on its own, so read every outcome: the exit status is non-zero when
any was refused, and the others still changed. `tix task edit`, `tix task
copy`, `tix tag rm REF... TAG` and `tix tag add REF,REF TAG` take many
references too, one request per task.

`tix task ls -o csv` prints `ref, project, title, status, priority, assignee,
tags, due, created, updated` for a human's spreadsheet; parse `-o json` or
`-o ndjson` yourself, since a CSV cell that looks like a formula is prefixed
with `'`.

**Recurring shapes of work live in templates.** `tix template ls` lists them,
`tix template use NAME` creates a task (and the subtasks the template holds) in
the template's project or `--project`, with `--title` and `--due-in 3d` to
override (`--no-due` for no due date whatever the template says), and prints
the new task. `tix template save REF --name NAME
[--with-subtasks] [--tenant-wide]` keeps a task's shape, `tix template show`,
`edit` and `rm` manage them. A template is not a task: it never appears in a
listing and cannot be claimed. Titles may carry `{N}`, `{DATE}` and `{PROJECT}`
in any case, filled in at each use.

**Do not poll `tix task ls` in a loop.** `tix watch` subscribes to the event
stream instead; see [reference/queries.md](reference/queries.md).
Where a WebSocket cannot stay up, `tix events --since N --wait 25s -o json`
reads the same events once over plain HTTP; resume from its `next_seq`.

## Comments, artifacts and results

Leave a trail a human can read without re-running your work:

```sh
tix comment add default-1 "reproduced: race in TestRetry, fixed with a mutex"
tix artifact put default-1 --kind result --payload '{"tests_run":42,"fixed":true}' --lease-token "$token"
tix artifact put default-1 --kind log --file build.log --content-type text/plain --lease-token "$token"
```

**Comment whenever you are blocked and whenever you make a significant
decision.** Blocked: say so on the task, then follow "When the work needs a
decision you are not entitled to make". A decision is choosing one approach
over another, changing scope, skipping something, or an assumption others will
build on. Write what you decided and why, in one or two lines, so a reviewer or
your replacement does not have to rediscover it:

```sh
tix comment add default-3 "Decided: retry in the client, not the server; the server fix needs a migration"
tix comment add default-3 "Skipped the Windows path: no Windows runner in CI to test it"
```

`artifact put --kind` is `result|log|file|metric` (default `result`), and
`--name` labels it on the task. `--payload -` / `--file -` read stdin.

**`artifact put` needs `--lease-token` while you hold the task; `comment add`
never does**; see "What the lease covers" above. Drop `--lease-token` only
when the task is genuinely unclaimed; on a claimed one it is exit `4`.
`claim release --comment "..."` and `--result key=value` (repeatable) are the
fast path when you're closing the task anyway, and need no token of their own.

Every mutating command takes `--dry-run`, which reports what it would do and
writes nothing. Use it when you are unsure a transition or a delete is legal.
`task mv --dry-run` runs every check the move runs (the state, the edge, a
required comment or scope, the lease token, `--version`) and fails with the
same error and exit code. A state the workflow lacks is exit `2`, and the
message lists the workflow's states, so you do not need `workflow get`.

### Post progress on bigger tasks

A task is bigger when any of these holds: you split it into subtasks, it
takes more than about three distinct steps, you expect it to run past one
default lease (30m) or need a renewal, or it touches more than a couple of
files or systems. On a bigger task **you must post progress as comments on
the task**, so a person watching the board knows where it stands without
asking, and whoever replaces you after a crash knows where to pick up:

- **When you start:** the plan in two to five lines.
- **At each meaningful milestone, and whenever you are blocked:** a subtask
  done, the tests green, a pull request opened, an approach abandoned. One or
  two lines each.
- **When you finish:** a short summary of what changed and the results, with
  links (pull request, commit, artifact, `web_url`). `claim release --comment`
  carries it on the closing write.

```sh
tix comment add default-1 "Plan: reproduce the flake, patch the retry loop, add a regression test, update the changelog"
tix comment add default-1 "Reproduced: race in TestRetry under -race, 1 run in 5. Patching next."
tix claim release default-1 --token "$token" --status done \
  --comment "Fixed the race with a mutex around the retry counter; regression test added. PR: https://github.com/example/repo/pull/42"
```

Over MCP the same write is the `comment_add` tool with `{"ref": "default-1",
"body": "..."}`.

Keep each update short and factual: what is done, what is next, what is in
the way. Do not narrate every command. A quick task you finish in a few
minutes needs no progress comments; its closing `--comment` is enough.

## Dependencies

```sh
tix dep add default-3 default-2     # default-3 waits for default-2 to finish
tix dep ls default-3
tix dep graph default-3 -o json   # everything it waits on and everything waiting on it
tix dep rm default-3 default-2
```

A dependency is released when the task it points at reaches a **terminal**
state: `done` or `cancelled` in the built-in workflow, not merely "moved on".
`dep add` fails exit `2` on a self-edge or a cycle (`invalid`, not
`precondition_failed`); the cycle error spells out the existing chain, such as
`default-3 -> default-2 -> default-1`. Adding an edge that already exists
fails exit `4` (`conflict`). `dep ls -o json` carries `depends_on_ref`,
`depends_on_title`, `depends_on_status` and `depends_on_open` beside the IDs.
A task that is itself finished or deleted never counts as blocked.
Moving a task to `done` while it still waits on open tasks is not refused,
unless the workflow's transition sets `requires_dependencies_done`: then it
exits `6` with `cannot move default-3 to "done": it still waits on default-2
(todo)`, and the fix is to finish (or cancel) those first. Otherwise it exits
`0`, prints `default-3 is done but still waits on default-2 (todo)` on stderr,
and the JSON outcome carries `open_dependencies` (ref, title, status). Check
that list before reporting work finished. Cancelling never
warns.

`dep add` needs `task:write` (not just `task:claim`/`task:transition`) and
checks authority over *both* ends of the edge: a project-scoped token can only
link two tasks it can both reach, and a cross-project link with such a token
fails exit `5`, not a database error. `task add --depends-on` is the same
edge, recorded as the task is created, which is what the planning section
uses.

## Undoing a delete

```sh
tix task rm default-4                  # soft delete: gone from lists and from task show
tix task ls --trashed                  # only the deleted tasks, the trash
tix task ls --include-deleted          # the deleted rows alongside the live ones
tix task restore default-4             # and the task is back where it was
```

`task rm` without `--hard` is a soft delete. The task drops out of `task ls`
and `task show` answers exit `3` for it, but `--trashed` (`is:trashed`) and
`--include-deleted` still list it and `task restore` brings it back. `task rm --hard` has no way back: a
restore after it is exit `3` too. Never pass `--hard` to tidy up your own
plan; cancel the task instead, which is terminal and keeps the history.

A tenant admin can turn the tenant's trash off. Then
every `task rm` is permanent, `task rm` says so on stderr, and `task restore`
and `--trashed` fail with exit `6`. `tix task trash -o json` answers
`{"enabled": ..., "held": N}`; check it before deleting anything you might
want back, and prefer cancelling a task over deleting it when it is off.

`tix task purge REF` deletes a task that is already in the trash for good,
with its trashed subtasks. A live task is exit `6` (`not_trashed`), and so is
any purge while the trash is off. It has no way back, so only purge when asked.

A tenant can also tidy up on its own: `tix cleanup show` lists the rules that
move done and cancelled tasks to the trash after N days and empty the trash
after N days, per tenant and per project (`--project KEY`). A task that
vanished from the board weeks after it was finished is probably in the trash
because of them; check `tix cleanup show` before assuming it was deleted by
hand, and `tix task restore` it. `tix cleanup preview --project KEY -o json`
counts what a pass would take now without touching anything. Do not change
these rules or `tix cleanup run` unless asked: the trash rule deletes for
good. [setup.md](reference/setup.md#housekeeping) has the JSON shape and
exit codes.

## Parking a task until later

```sh
tix task snooze default-4 tomorrow     # gone from every listing until 09:00 tomorrow
tix task snooze default-4 3d           # or a duration, a date, or 'YYYY-MM-DD HH:MM'
tix task unsnooze default-4            # back now
```

A snooze is for everybody, not just you, and nothing has to run for the task
to come back: listings compare the wake time with the clock. Snooze a task you
cannot move until a date instead of parking it in a fake status, and note
that it leaves the claim queue for that time too.

## Bringing tasks over from another tracker

For a handful of tasks, copy them one by one with `tix task add`, setting the
assignee, status and due date as you go; check the result with
`tix task ls -o json`.

For a whole tracker, do not script a loop of `task add`: it loses history,
assignees and the link back, and running it twice duplicates everything. Use
`tix sync`, which keeps an external reference on every task so a rerun
refreshes instead of copying again, and carries assignees across by matching
the source's people to tix users (`users` in the mapping; the dry run's
`unmatched_users` names whoever did not match). **Sync runs on the server**: upload the
mapping with `tix sync source set NAME --mapping-file FILE` and store the
credentials with `--token-stdin` or `--user` plus `--password-stdin`, then
`tix sync source ls` must show nothing missing before
`tix sync run ID --dry-run`. Details in
[reference/setup.md](reference/setup.md). A one-off CSV or JSON export can go
through a `generic` source, whose file has to be on the server too; when the
build has a project import (`tix project --help` lists it), that is the
simpler route for such a file.

## Know which store you are writing to

```sh
tix whoami                 # server URL or local database path, tenant, user, token
tix status                 # the same lines, then what the installation holds
tix doctor                 # whether the target is sound, before you trust it
tix config show -v         # what resolved, and why
```

A command with no `--db` and no configured server resolves to the
zero-configuration store at `$XDG_DATA_HOME/tix/tix.db`, **which is somebody's
real work** once it exists (before that, the command refuses with exit `6`).
The absence of the flag is the bug. For anything experimental, pass `--db` at
a scratch path, and prefer a fresh tenant over reusing `default`.

Targets, contexts, tokens and scopes are in
[reference/setup.md](reference/setup.md).

## Do not

- Do not start work before `tix whoami` says the target is the one the person
  expects. A local database where a server was meant is work nobody sees.
- Do not start work before recording the plan. A crash then costs the plan,
  not one task.
- Do not trust a comment or an artifact as proof that you still hold a task.
  They are not lease-guarded. Renew, or close through `claim release`.
- Do not drain a queue with `claim next -s todo` unless something is running
  `claim sweep`. A crashed task stays in `doing` and that filter will never
  show it again.
- Do not poll `task ls` in a loop. Use `tix watch`.
- Do not ignore exit `4`. Re-claim; don't retry the write.
- Do not sleep on exit `3` without reading the code. `no_task_available` means
  wait; `not_found` means your filter is wrong and waiting is forever.
- Do not write to somebody's default store while testing or demoing. Always
  pass `--db` (or `TIX_DATABASE_DSN`) at a scratch path.
- Do not assume a ref (`default-1`) is stable across databases or tenants:
  it's a per-project sequence, not a global ID. If you need a durable
  identifier, use the task's `id`.
- Do not skip `--on-start` on `claim exec` when the workflow has no direct
  edge from the current status to your `--on-success`/`--on-failure` target:
  the release fails after the child already ran.
- Do not assume `claim task REF` screened the task for you. It hands out
  blocked tasks; `claim next` does not.
- Do not write a mapping file to add a few tasks. `task add` per task, or
  `import tasks --lines`, needs none.
- Do not ask for a long `--ttl` or `--lease` to be safe. Claim short, renew
  while you work, release when you stop.
- Do not work a bigger task silently. Post the plan, the milestones and a
  final summary as comments on it.
- Do not leave abandoned work in `doing`. Move it to `cancelled`, which is
  terminal, so whatever depends on it stops waiting.

## A full transcript

[reference/recovery.md](reference/recovery.md) walks one assignment from plan
to finish, through a crash and a second agent, with real output throughout.
Every command in this skill was run against a scratch SQLite database while
writing it.
