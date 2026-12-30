# Explain an access decision

## Why

Steps 1 to 3 of the access-control roadmap made who sees what depend on many things at once: the tenant
role, restricted projects, grants to people and to groups that come from SSO or SCIM, ceilings from five
places, task levels, agent and token visibility modes, token scopes and pins, and `require_claim`, each
behind a feature flag. When an agent cannot see a task, or a person sees one they should not, nobody can
tell which of those decided without reading the code. An admin needs to ask "can this subject do this to
that, and why" and get the answer the enforcement itself would give.

This is step 4. Step 5 adds instance-level SSO providers.

## What Changes

- `authz.Policy.Explain` returns the decision `Policy.Can` makes together with an ordered trace of every
  check it reads. `Can` is `Explain` without the trace, so the two cannot drift.
- `ExplainAccess` (`GET /api/v1/access/explain`, `tix access explain`) answers for a subject (a person or
  agent by handle, a token by `token:NAME` or identifier, the caller by default), a target (a task
  reference or a project key) and an action (`task.read` or `project.read` by default, or any authz action
  that applies to it). The verdict is computed by the same subject resolution, access computation, policy
  and `require_claim` check the real request makes; the trace breaks it down into the tenant role, the
  restricted project, the deciding grant and the group and provider it came from, the ceiling and its
  source, the task level, the visibility modes, the token's scopes, pin and claim requirement, and the
  flags. A refusal names the first factor that refused and what would change it.
- Authorization: explaining yourself is always allowed; explaining another subject needs a tenant admin,
  a manager of the target's project, or the owner of the agent. The caller must be able to read the target
  themselves, or the answer is the not-found an unknown reference gets. Explaining another subject is
  audited as `access.explain`, worded in every catalog.
- `tix whoami -o json` prints the `ceilings` the server reports, as the docs already said it did.
- The web task, member and agent screens get a "Why can they see this?" view and the terminal a fitting
  binding in a follow-up pull request.

## Impact

- `internal/authz` (the trace), `internal/service` (subject resolution, explanation, the shared token
  handling the access computation now reads once), `internal/auth` (token actor construction shared with
  the explanation), `internal/core`, `internal/httpapi`, `internal/client`, `cmd`, `api/openapi.yaml`,
  docs.
