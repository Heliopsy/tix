# Explaining access

Grants, groups, ceilings, levels, visibility modes and token settings all decide what somebody sees, and
each sits behind its own [feature flag](feature-flags.md). `tix access explain` answers "can this subject do
this to that, and why" with the answer the real request would get, and the list of everything that decided
it.

```sh
tix access explain ops-3                          # can I read ops-3?
tix access explain lena ops-3 --action update     # can lena change it?
tix access explain ci-bot ops-3 --action claim    # can the agent take it?
tix access explain token:deploy ops -o json       # what can this token do in project ops?
```

```text
HIDDEN: lena task.read ops-3
as a sign-in: the browser, the terminal over ssh, or tix login
refused by level: ops-3 is confidential and the ceiling on ops is internal
would change it: a grant with ceiling confidential on project ops to lena, or a member ceiling of confidential
```

## The question

- **Subject**: a person or agent by handle, a token as `token:NAME` or by its identifier, or nobody for your
  own credential as this request presents it. A name that is no handle is tried as a token. An agent named
  by handle is explained as the widest token it could hold: every scope, issued by its owner, pinned to no
  project, with no ceiling or mode of its own. Its real tokens can only narrow that, so name one to explain
  it.
- **Target**: a task reference or a project key. For a project the explanation is about the project itself,
  or a project-wide action such as creating a task there.
- **Action**: reading by default. `--action` takes any action that applies, with or without its prefix:
  `update`, `transition`, `claim`, `delete`, `reclaim`, `approve`, `star`, `level`, `comment.write` and
  `artifact.write` on a task; `project.write`, `project.grant`, `project.delete`, `task.create`,
  `task.claim`, `task.level`, `task.import`, `task.export`, `workflow.read`, `field.write` and
  `event.subscribe` on a project.

## The answer

The verdict is `allowed`, `refused` (the request would answer 403, exit code 5) or `hidden` (it would answer
404, exit code 3, as for a reference naming nothing). Then come the factors, in the order the decision reads
them, each with an outcome: `allows` for the check that let it through, `passes`, `refuses`, `notes` for
context that decides nothing alone, and `off` for a factor whose flag is off.

| Factor | What it reports |
| --- | --- |
| `feature` | whether `task-access-levels` and `agent-visibility` are on, so which of the rest apply |
| `standing`, `token` | a disabled subject, a revoked or expired token; the token's scopes after its people's roles narrow them, its pin, the people it answers to |
| `tenant_role` | the subject's role in the tenant, whether they are an admin nothing narrows, and the provider whose group mapping set it, an instance provider named as such |
| `restricted`, `grant` | whether the project is restricted, and the grant that decides the subject's role there: their own, or which group's, and whether the group came from SCIM or which SSO provider named it; an instance provider reads `instance provider KEY`, also for a direct grant its project mapping wrote |
| `ceiling`, `level` | the ceiling on the project and where it came from (a member ceiling set by hand or mapped from SCIM or a provider, a role default, a grant, the people a token answers to, the token's own cap), and the task's level |
| `visibility_mode`, `visibility` | the agent's and the token's modes, and which condition admits or hides the task: held, created, open to a claim, assigned |
| `token_project`, `every_project`, `project`, `project_role`, `scope` | the policy's own checks, exactly as it makes them |
| `require_claim` | on a change to a task, whether the token needs a claim and holds one |

A refusal names the first factor that refused, and `fix` says what would change it: a grant with a ceiling
on the project, a token not pinned elsewhere, the task assigned to the agent, a claim. `-o json` carries every
factor, so every refusal shows, not only the first.

## Why it can be trusted

The explanation does not reimplement anything. `authz.Policy.Can` is `Policy.Explain` without its trace, so
the policy decides both with one function. The subject is turned into the actor a request would carry by the
same code the credential lookup and verifier use, its grants, ceilings and modes are read by the same access
computation, the task is described to the policy by the same resource builder, and the not-found and claim
rules are the ones the task operations call. A test performs every action for every subject in a matrix of
roles, grants, groups, ceilings, levels, modes, tokens and flags, and requires the verdict to match.

## Who may explain whom

- Anybody explains their own access, through the credential they are using.
- Explaining somebody else needs a tenant admin, a manager of the target's project, or the owner of the agent
  being explained (or of the agent a token acts as). It is audited as `access.explain`, about the subject,
  and the entry is read only by those who may read the task.
- The target is read as you, first. A task or project you cannot see answers exactly as one that does not
  exist, with no explanation, whoever the subject is. An explanation never shows you a task you cannot read.

It works whatever the flags say. A flag that is off only means its factors are reported as `off`.

## In the browser

`/access/explain?subject=SUBJECT&target=TARGET&action=ACTION` draws the same answer. A task's screen links to
it from its Access row for a project manager or a tenant admin, and an actor's screen from "Why can they see
this?" for a tenant admin, a project manager or the agent's owner. The terminal interface has no view of its
own: `tix access explain` prints the trace over the same ssh connection.

## Over the API

`GET /api/v1/access/explain?subject=SUBJECT&target=TARGET&action=ACTION`, `subject` and `action` optional,
answers the explanation as JSON. MCP clients get it as a tool from the same route.

`tix whoami -o json` reports your `ceilings` while levels are on, the quick answer to "how high do I read",
and the explanation the long one.
