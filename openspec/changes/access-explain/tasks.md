# Tasks

## 1. Spec

- [x] 1.1 Proposal, design, delta spec

## 2. Decision trace, API and command line

- [x] 2.1 `authz.Policy.Explain`, with `Can` its untraced form
- [x] 2.2 One token read per access computation, token actors built by one function shared with the verifier
- [x] 2.3 `ExplainAccess`: subject resolution, the verdict from the real path, the factor breakdown and fixes
- [x] 2.4 Authorization and no-leak rules, `access.explain` audit worded in every catalog
- [x] 2.5 `GET /api/v1/access/explain`, client, `tix access explain`, openapi regenerated
- [x] 2.6 A matrix test holding the verdict to the real operations, on roles, grants, groups, ceilings, levels, modes, tokens and flags
- [x] 2.7 `tix whoami -o json` prints `ceilings`
- [x] 2.8 docs/access-explain.md, tenancy and agents updated

## 3. Browser and terminal

- [x] 3.1 A "Why can they see this?" view from the task screen and the member and agent screens
- [x] 3.2 The terminal: a written exemption, since `tix access explain` prints the trace over the same ssh connection
