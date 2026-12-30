# Design

## One decision, two readers

`authz.Policy.Can` became `Policy.decide(actor, action, res, trail)`. With a nil trail it is exactly the old
`Can`: every check returns at the first refusal. With a trail every check records a `Step` (its kind,
whether it passed, whether it ended the decision, its reason and its refusal) and a refusal no longer stops
the later checks, so the trace lists every factor that would refuse. The verdict is still the first refusal,
and an allow after a refusal returns that refusal. `Can` is `decide(..., nil)` and `Explain` is
`decide(..., &trail{})`; a test runs both over every action, a set of narrowed actors and resources that
reach every branch, and requires the same error, and the first refusing step to be that error.

## The verdict is the request's

`ExplainAccess` does not judge anything itself. For the subject it builds the actor a request would carry,
reads its access, and asks the policy and the claim rule in the order the task operations do:

1. **Subject.** A person is `core.PersonActor`, the function the session verifier now uses, with their
   membership role. A token is `core.TokenActor`, the function the token verifier now uses, over
   `TokenStanding`, the narrowing the credential lookup applies. An agent named by handle is a supposed token
   (`*` scopes, issued by its owner, no pin, cap or mode) through the same two functions. The caller with no
   subject is the request's own actor and token.
2. **Access.** `accessWith(actor, presented)` is the access computation every request runs. It used to read
   the token by identifier up to five times (standing, people, ceiling, mode); it now reads it once through
   `presented`, lazily, so a request whose actor nothing narrows reads it no more than before. An explanation
   hands it the supposed or named token, which is how the agent case reaches the real code without a row.
3. **Decision.** `Explain(actor, action, {tenant})`, then `Explain(actor, action, taskResource(task))`,
   `taskResource` being what `authorizeTask` and `claimTarget` now build, then `hidesTask` (shared with
   `unseenTask`) to tell hidden from refused, then `claimRequired` (shared with `mutation.requireClaim`)
   for update, transition and delete. A project target uses `Actor.HidesProject`, which `lookupProject`'s
   not-found reads too.

`TestExplainAgreesWithTheRequestItExplains` performs read, update, transition, claim and delete as each
subject on a fresh task across eight set-ups (flags off; levels on with role, member, grant and token
ceilings; a restricted project reached through an SSO group; assigned and claimable agents; tokens with
`require_claim`, a pin elsewhere, a pin here and a read-only scope) and requires the verdict to be the
request's outcome: allowed succeeds, hidden is not found, refused is forbidden.

## The breakdown

The factors other than the policy's steps describe the inputs, read through the same helpers the access
computation composes: `ProjectStanding.Decides` (which rule decided the role, now what `ProjectRole` wraps),
`memberCeilingOf` and `grantCeilingIn` (what `memberLevels` and `grantCeilings` are now built from), and
`tokenAnswersTo`. Two reads are descriptive only and decide nothing: `GroupOrigins`, a new store method on
both engines naming the SCIM group or SSO provider each of the actor's groups came from, matched against the
project's group grants carrying the deciding role; and `MemberCeilingSource`, which wrote a member ceiling.
The breakdown is limited to the target project.

## Authorization and leaks

- The target is read as the caller first (`getTask`, `GetProject`), so a target the caller cannot read is
  the same not-found as an unknown reference, before anything about the subject is looked at.
- Explaining another subject needs `tenant.admin`, `project.grant` on the target's project (a manager, or an
  admin), or ownership of the agent (or of the agent a token acts as). The policy decides the first two.
- Explaining another subject is audited as `access.explain` about the subject's actor, with the target and
  the verdict; the entry carries the task, so `stampLevels` and the audit filters keep it from readers who
  cannot see the task. Explaining yourself is not audited.

## Not here

- The second factor gate, which refuses a person who has not enrolled when the tenant requires it, and the
  app-password and SCIM-only transport checks of the token verifier. They refuse every action alike and say
  so in their own error.
- Action-specific rules after authorization: a level above the caller's own ceiling, an agent raising a
  level, a transition's own requirements.
- A terminal view. The trace is long and read once while chasing one refusal, and `tix access explain` prints
  it over the same ssh connection; the registry records the exemption.

## The browser

`/access/explain` renders the explanation from the same service call. The task screen offers it from an
Access row where the reader holds `project:write` in the task's project (a manager, or an admin), and the
actor screen where the reader is a tenant admin, the agent's owner, or manages some project. The links only
decide what is drawn; the service decides every question.
