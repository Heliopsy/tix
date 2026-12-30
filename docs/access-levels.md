# Access levels

Project grants decide who sees a project. Access levels decide who reads each task inside it, so a security
incident, a personnel matter or a customer escalation can sit in the same project as the ordinary work without
every member, viewer and agent reading it.

Levels sit behind the `task-access-levels` [feature flag](feature-flags.md), experimental and off by default.
Turn it on for a tenant with `tix tenant feature set ~ task-access-levels on` or on the Feature flags screen.

## The scale

Every task carries one level, from a fixed scale, least sensitive first:

| Level | Meant for |
| --- | --- |
| `public` | anything anyone with the project may read |
| `internal` | ordinary work, the default for a new task |
| `confidential` | work kept from viewers and from agents held below it |
| `restricted` | work only tenant admins and explicit grants reach |

Every task that existed before the flag was turned on is `public`, so turning it on hides nothing. A new task
takes its project's default level, `internal` unless a project manager changed it, lowered to what its creator
reads there, or the level `tix task add --level` names, which may not be above the creator's own ceiling.

## Ceilings

Everything that gives access to a project carries a ceiling, the highest level it reaches:

| Holder | Default | Set with |
| --- | --- | --- |
| Tenant role | `viewer` reaches `internal`, `member` reaches `confidential`, `admin` reaches every level | `tix tenant edit ~ --viewer-ceiling LEVEL --member-ceiling LEVEL` |
| Member | the role's | `tix member ceiling ACTOR LEVEL`, or `none` to clear |
| Project grant | the subject's own | `tix project grant KEY SUBJECT ROLE --ceiling LEVEL` |
| API token | no cap of its own | `tix token create NAME --ceiling LEVEL` |
| SSO role mapping | none | `tix tenant sso edit KEY --role-map GROUP=ROLE:LEVEL` |
| SCIM group mapping | none | `tix tenant scim map-group NAME --role ROLE --ceiling LEVEL` |

Nobody sets a ceiling or a level above their own ceiling. Granting a subject again keeps the grant's ceiling
unless `--ceiling` names another, and changing somebody's tenant role keeps their member ceiling.

SSO and SCIM mappings write the member ceiling: at each sign-in through a provider, and whenever a provider
changes somebody's groups, the person's member ceiling becomes the highest ceiling mapped to any of their
groups. A person none of whose groups maps a ceiling keeps the one they hold.

## How ceilings combine

The ceiling that decides in a project is picked the way the role that decides there is:

1. A tenant admin reads every level everywhere.
2. In a project where the actor's own grant decides its role, that grant's ceiling decides; where a grant to one
   of its groups decides, the highest ceiling among those group grants decides.
3. A grant with no ceiling, and a project no grant decides, take the actor's member ceiling, else its role's.
4. A token is then held, project by project, to the people it answers to: the person who minted it and, for an
   agent, its owner. An agent never reads a level its owner cannot.
5. A token's own ceiling caps every project last, an admin's token included.

`tix whoami -o json` and `GET /api/v1/whoami` carry `ceilings` while the flag is on: `default`, the ceiling in
every project not listed, and `projects`, the projects by ID where it differs. `tix access explain SUBJECT REF` names the
ceiling that decides on one task and where it came from; see [access-explain.md](access-explain.md).

## What is hidden, and where

A task above the caller's ceiling is missing, exactly as an unknown reference is: from listings, search, the
board, counts, tallies, statistics, `tix claim next`, the trash, the inbox, exports, calendar feeds, CalDAV, MCP,
and every link from a task the caller can read (parent, subtasks, dependencies, copies, recurrences). Its
comments and artifacts go with it, and so do its audit entries and its events on the live stream, the poll and
replay. Fetching it by reference answers 404 in the API and exit code 3 on the command line.

## Changing a task's level

```sh
tix task level ops-3 confidential
tix task ls --level confidential --level restricted
tix task ls --filter 'level:restricted'
tix task ls --filter '-level:public'
```

Changing a level needs a project manager or a tenant admin (`task.level`), and the new level may not be above
the caller's ceiling in the project. An agent, through any of its tokens, may lower a level and never raise
one. A token pinned to a project may not change levels. Each change is audited as `task.level`, and every audit
entry and event about the task takes its new level.

A project's default level is set with `tix project edit KEY --default-level LEVEL` by somebody who may change
levels there.

## Agents

An agent reads no more than its owner, and its tokens no more than whoever minted them. Give an agent a lower
ceiling of its own with `tix member ceiling AGENT LEVEL`, or mint its token with `--ceiling`, to keep it to the
ordinary work of a project while the sensitive tasks sit next to it.

A [visibility mode](agents.md#visibility-modes) narrows an agent further, to the tasks it could claim or the
tasks assigned to it, inside what its ceilings allow. A mode never shows a task above a ceiling.

## Webhooks

An endpoint is sent the task events its owner may see. Whoever registers an endpoint owns it, an update keeps
the owner, and a tenant admin gives it another with `tix webhook put URL --id ID --owner HANDLE`, the owner
field in the API, or the webhook screen.

Endpoints registered before owners were recorded have none. While the flag is on such an endpoint is sent events
about `public` tasks only, and is listed with `ceiling: public`, until a tenant admin assigns it an owner. With
the flag off it is sent every event, as before.

## Turning the flag off and on

With the flag off, levels and ceilings are ignored and never shown: tasks carry no `level`, grants, members,
tokens and mappings no `ceiling`, and a `level:` filter term is ignored rather than refused, so a saved filter
keeps working. Setting a level or a ceiling is refused while it is off. Nothing stored is cleared, so turning
the flag on again returns exactly the visibility it had.

## Over the API

| Route or field | Does |
| --- | --- |
| `PUT /api/v1/tasks/REF/level` | `{"level": "confidential"}`; answers the task |
| `PUT /api/v1/members/ID/ceiling` | `{"ceiling": "internal"}`, or `""` to clear; answers the membership |
| `level`, `not_level` on `GET /api/v1/tasks` | repeatable level filters |
| `level` on a task, `default_level` on a project | present while the flag is on |
| `ceiling` on grants, members, tokens and SCIM group mappings, `ceiling_mapping` on SSO providers | present while the flag is on |
| `role_ceilings` on the tenant | present for its admins while the flag is on, and set through `PATCH /api/v1/tenants/REF` |
| `created_by` and `ceiling` on webhook endpoints, `owner` on the input | the owner, and `public` for an ownerless endpoint while the flag is on |
