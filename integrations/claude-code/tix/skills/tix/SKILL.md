---
name: tix
description: Drive tix, a task tracker built as one shared queue for humans and AI agents, entirely from its `tix` CLI. Use this whenever a task says to use tix, whenever you need durable task state that survives your own process dying, whenever you need to claim and work a queue of tasks under a lease, or whenever you see `tix` referenced in a repo, CI job, or agent instructions. `tix mcp` serves the same API as MCP tools for a client that wants them, but this skill drives the CLI, which reaches everything. Covers writing your own plan down as tasks before starting, claiming with a short lease and renewing it as you work, the claim/lease/release loop, posting progress comments on bigger tasks, `tix claim exec`, crash recovery, exit codes, machine-readable output, comments and artifacts, dependencies and subtasks, and `tix status`.
license: AGPL-3.0-or-later
metadata:
  version: "29"
  verified-against: tix 2df28a8c (2026-12-15)
---

# tix

One queue, shared by people and agents. This file is the whole hot path: the
loop you run constantly. Nine reference files sit beside it for the things you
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
- [reference/leases.md](reference/leases.md): refused lease writes, crash
  recovery, `tix claim sweep` and `tix claim reclaim`.
- [reference/claim-exec.md](reference/claim-exec.md): `tix claim exec`.
- [reference/output.md](reference/output.md): output formats, listing, copying,
  moving, bulk changes, templates, the inbox.
- [reference/comments.md](reference/comments.md): comments, artifacts, results
  and progress on bigger tasks.
- [reference/tasks.md](reference/tasks.md): many tasks at once, checklists,
  multi-hop moves, dependencies, the trash, snoozing, importing, stores.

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
  agent is handed a token. A person with no account, on a server whose
  operator turned sign-up on, creates one with
  `tix --server URL signup --email ADDRESS` and then runs `tix login`; an
  agent never signs itself up. On a tenant that signs in through single sign-on,
  add `--sso` in place of `--email` and `--password`; it opens the browser. A
  SAML provider signs in only in the browser, so there the person creates a
  token on the Connect screen instead.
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
- **Several tenants, a second factor refusal (exit `5`), or rotating your own
  token:** see [reference/setup.md](reference/setup.md#tenants-the-second-factor-and-your-own-token).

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

**To add N tasks, call `task add` N times**; a list in quick-add syntax reads in one call:
[reference/tasks.md](reference/tasks.md#adding-many-tasks).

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

Artifact size and type limits are in [reference/comments.md](reference/comments.md#artifact-limits).
For small steps that do not each deserve a task, use a checklist in the
description: [reference/tasks.md](reference/tasks.md#checklists).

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

Dropping the token, forgetting it, and an illegal move each fail their own way:
[reference/leases.md](reference/leases.md#when-a-lease-write-is-refused).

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

## Crash recovery and `tix claim exec`

- Crash recovery: lazy lease expiry, the `-s todo` trap, `tix claim sweep` and
  `tix claim reclaim`, in [reference/leases.md](reference/leases.md).
- `tix claim exec`: the loop in one command, its `--on-start` trap and its own
  exit codes, in [reference/claim-exec.md](reference/claim-exec.md).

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

`tix task mv REF STATUS --hops` routes through intermediate states; see
[reference/tasks.md](reference/tasks.md#moving-through-several-states).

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
| 3 | not found: a filter term naming nothing, an empty/no-match queue, a project hidden from you |
| 4 | conflict: held task, lost lease, version clash, duplicate name |
| 5 | permission denied: your role, a project grant or the token scopes forbid it |
| 6 | precondition failed: illegal transition, task has subtasks, project still holds tasks |
| 7 | upstream failed: a system tix called, such as a sync source, answered badly |

Exit `6` is for things a legal *value* still can't do right now (no edge from
the current status, subtasks blocking a delete); exit `2` is for the value
itself being wrong (unknown status name, self-dependency, a cycle). A
dependency cycle is exit `2` (`invalid`), not `6`.

Never ignore exit `4`. It means your write did not happen and the state you
think you're in is not the state that's actually there.

## Output, comments and the rest of the task commands

- Machine-readable output, listing, copying, moving and bulk changes:
  [reference/output.md](reference/output.md).
- Comments, artifacts and results, and progress on bigger tasks:
  [reference/comments.md](reference/comments.md).
- Dependencies, undoing a delete, snoozing, bringing tasks over from another
  tracker, and knowing which store you write to: [reference/tasks.md](reference/tasks.md).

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
