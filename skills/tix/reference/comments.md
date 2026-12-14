# Comments, artifacts and results

How to leave a trail on a task, and when a task is big enough to need progress comments.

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
never does**; see "What the lease covers" in SKILL.md. Drop `--lease-token` only
when the task is genuinely unclaimed; on a claimed one it is exit `4`.
`claim release --comment "..."` and `--result key=value` (repeatable) are the
fast path when you're closing the task anyway, and need no token of their own.

Every mutating command takes `--dry-run`, which reports what it would do and
writes nothing. Use it when you are unsure a transition or a delete is legal.
`task mv --dry-run` runs every check the move runs (the state, the edge, a
required comment or scope, the lease token, `--version`) and fails with the
same error and exit code. A state the workflow lacks is exit `2`, and the
message lists the workflow's states, so you do not need `workflow get`.

## Post progress on bigger tasks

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

## Artifact limits

A file has to fit the tenant's artifact limits, 1 MiB and common document,
data and image types unless the operator or tenant changed them.
`tix artifact limits` prints the ones in force; a refusal names them too.
Without `--content-type` the type comes from the file's extension.
