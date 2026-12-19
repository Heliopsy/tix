# The audit log

Every change tix makes writes one audit entry and one event in the same transaction as the change. The
entry records who made it (`actor_id`), what was done (`action`), to what (`subject_type`, `subject_id`),
the record before and after, the surface (`source`), when, and how the caller got in: the access channel,
`via`.

Read it with `tix audit ls`, `GET /api/v1/audit`, the browser's Activity screen, a task's History, or the
terminal interface's history view. Reading it needs the `audit:read` scope, which every role holds.

## The access channel

`via` is set once, by the entry point the request came through, and carried with the request. Nothing a
request body says can set it.

| Channel | Means | Details recorded |
| --- | --- | --- |
| `web` | a browser session | session reference, client address, user agent |
| `api` | an API token, from a client that did not say what it is | token ID and name, client address, user agent |
| `cli-remote` | `tix` talking to a server | token ID and name, client address, user agent |
| `mcp` | `tix mcp` | token ID and name, client address, user agent |
| `cli-local` | `tix` against a database directly (`--db`) | token ID and name when `--token` was given; host and OS user with `cli.record_host` |
| `ssh` | the terminal interface or `watch` over SSH | SSH key fingerprint, client address |
| `sync` | a sync run's changes | `origin`: the channel that started the run, and its details |
| `import` | a snapshot or bundle import's changes | `origin`: the channel that ran the import, and its details |
| `scim` | an identity provider over `/scim/v2` ([scim.md](scim.md)) | token ID and name, client address, user agent |
| `caldav` | a calendar or reminders app over `/dav/` with an app password ([caldav.md](caldav.md)) | token ID and name, client address, user agent |
| `system` | background work in `tix serve` | `job`: `lease-sweep`, `snooze-wake`, `prune`, `housekeeping` or `sandbox-seed` |
| `unknown` | an entry written before tix recorded channels | nothing |

The credential decides the channel. A session cookie is `web`; a bearer token is `api`; an app password
under `/dav/` is `caldav`; a request with
neither (sign-in, no-auth mode) is `web` on a browser path and `api` under `/api/`. The tix client sends
`X-Tix-Client: cli`, and `tix mcp` sends `X-Tix-Client: mcp`. The server reads that header only to narrow
`api` to `cli-remote` or `mcp`: it cannot make a request `web`, `ssh`, `system` or anything else, and a
session cookie stays `web` whatever header comes with it. The header is a hint about which program holds a
token, not proof, so treat `cli-remote` and `mcp` as "this token, and the client said so".

Background work that a person started keeps their channel. `tix cleanup run` is `cli-local`; the same
pass run by the server's hourly timer is `system` with job `housekeeping`.

## What is stored, and what never is

- An API token is stored by its ID and its name at the time of the change. The secret never reaches the
  audit log or the event log. A token renamed or deleted since keeps the name it had in the entries it
  wrote; its ID tells two names of one token apart. Activity, a task's History and Sync runs print the name,
  and they show it only to someone who can read the audit log.
- A browser session is stored as a reference: `s-` and 16 hex characters of a digest of the session's
  stored hash. It tells two sessions apart, and it is neither the cookie nor the hash a sign-in lookup
  accepts.
- The client address is the one the trusted proxy policy resolved (`server.trusted_proxies`), the same
  address rate limiting uses. A forwarded header from an untrusted peer is ignored.
- The user agent is cut to 160 bytes.
- The host name and OS user of a local command are recorded only when `cli.record_host` is on. Every member
  who can read the audit log can read them, so they are off by default.
- Events carry only the kind, the origin, the token's ID and name, and the job. Webhook receivers and event
  subscribers never see addresses, user agents, sessions, keys or host details; those stay in the audit log.

Old entries are not rewritten. Rows written before the channel existed read as `unknown`, and
`--via unknown` finds them.

## Filtering

```sh
tix audit ls --via ssh --via mcp
tix audit ls --token ci-agent
tix audit ls --filter "via:cli-remote -token:laptop"
curl -H "Authorization: Bearer $TIX_TOKEN" "$TIX_SERVER/api/v1/audit?via=mcp&token=scout-runner"
```

`--via` and `via=` repeat for alternatives and refuse a channel that does not exist. `--token` and `token=`
match the token's name. The Activity screen has a channel dropdown, a token box, an action box and a From and To
time window, and every row's
channel links to the feed narrowed to it. The table output of `tix audit ls` has a `VIA` column.

Every filter, whichever surface it comes from, is answered by the server in one query, so the CLI, the
API, the browser and the phone app list the same rows for the same question. `GET /api/v1/audit` takes
these parameters; the repeatable ones are alternatives:

| Parameter | Matches |
| --- | --- |
| `filter` | the activity expression of [filtering.md](filtering.md#filtering-activity), negation included; it narrows whatever the other parameters select |
| `subject_type` | repeatable; a kind from `GET /api/v1/audit/facets` |
| `subject_id` | one record's ID |
| `project`, `project_id` | repeatable; a project key or ID. A task's comments and artifacts count as the project's |
| `task` | repeatable; a task reference or ID, matching the task's own entries and its comments' and artifacts' |
| `actor_id` | repeatable; an actor ID, a handle, or `me` |
| `action` | repeatable; an exact action, or a prefix ending in `*` such as `task.*` |
| `source`, `via`, `token` | repeatable; the surface, the channel and the token name |
| `since`, `until` | RFC 3339 times bounding `occurred_at` |
| `text` | free text over the action, kind, source and snapshots, and the names of actors |
| `display` | `true` adds a `display` object to every entry, below |
| `fold` | `true` marks runs of back-to-back work on each entry's `display.run`, and implies `display`; [below](#runs-of-work) |

Exclusions are written in `filter`, as `-kind:comment` or `-project:infra`. A kind, channel or surface
nothing records is a 400, and a project, task or handle that names nothing visible is a 404, so a typo
is never an empty page. Entries about a restricted project the caller cannot see stay out whatever the
filter says. Every entry carries `task_id` when it is about a task, a comment or an artifact.

```sh
tix audit ls --project infra --filter "action:task.* -actor:me since:7d"
tix audit ls --task infra-5 --display -o json
curl -H "Authorization: Bearer $TIX_TOKEN" \
  "$TIX_SERVER/api/v1/audit?task=infra-5&filter=-kind:comment&display=true"
```

### What a picker offers

`GET /api/v1/audit/facets` (`tix audit facets`) lists the values worth offering a person narrowing the
log: every kind with its label, noun and actions, every action once with a label and the kinds it is
recorded against, the channels and surfaces with their labels, the token names that appear in entries the
caller can see, and the actors who made those entries, with name, handle, kind and avatar. The token and
actor lists hold at most 500 values each. Actions are named in the present tense (`task.update`); the
past-tense names such as `actor.updated` are event types on the live stream, not audit actions.

Labels and nouns are in the language the request's `Accept-Language` asks for (`en`, `bg`, `de` or
`fr`), English when it names none of them; `type`, `value` and the action names never change.

The facets carry no counts: counting every kind, actor and action under a filter means reading the whole
filtered log on each request, which a keyset-paged listing never does.

```json
{
  "kinds": [{"type": "task", "label": "Tasks", "noun": "a task", "actions": ["task.create", "task.update"]}],
  "vias": [{"value": "web", "label": "web"}],
  "sources": [{"value": "cli", "label": "CLI"}],
  "actions": [{"value": "user.totp.clear", "label": "User TOTP clear", "kinds": ["totp"]}],
  "tokens": ["ci-agent"],
  "actors": [{"id": "01J...", "name": "Ada", "handle": "ada", "kind": "user", "avatar_url": "/api/v1/actors/01J.../avatar?v=3f2a"}]
}
```

### A readable row

With `display=true` (`tix audit ls --display`) each entry carries the sentence the Activity screen shows
and the parts it is made of, so another client needs no table of verbs or field names of its own.
The summary, the kind label and the subject label follow `Accept-Language` like the facets do, and
`verb` stays the English token a client branches on:

```json
"display": {
  "summary": "ada moved INFRA-5 from todo to doing",
  "verb": "transition",
  "kind_label": "Tasks",
  "subject_label": "INFRA-5",
  "subject_ref": "INFRA-5",
  "subject_link": "/tasks/infra-5",
  "task": {"id": "01J...", "ref": "INFRA-5", "title": "Rotate the certificates"},
  "project": {"id": "01J...", "key": "infra", "name": "Infrastructure", "color": "blue"},
  "actor": {"id": "01J...", "name": "ada", "handle": "ada", "kind": "user"}
}
```

`summary` is plain text. `subject_link` is a path on the web interface, absent when the subject has no
screen or the caller cannot see it. `task` is the task the entry is about or that its comment or artifact
hangs off. `actor` is absent for work the system did on its own. Tasks and projects are named under the
`audit:read` scope alone, within the projects the caller can see, so a token that may read the log but not
list tasks or people still gets readable rows.

### Runs of work

With `fold=true` (`tix audit ls --fold`) the listing marks the runs the web Activity screen and the
terminal fold into one counted row: entries one actor made back to back on one day, about the same task
(its comments and artifacts included) or, with no task, the same action on the same kind of record. Every
entry of a run of two or more carries the same `run`, and the entries of a run are adjacent in the page:

```json
"display": {
  "summary": "ada commented on INFRA-5",
  "run": {"count": 4, "first_seq": 812, "last_seq": 815, "summary": "ada updated INFRA-5 3 times and commented"}
}
```

`first_seq` and `last_seq` are the run's oldest and newest entries; `first_seq` names the run and stays put
while the run grows at the newest end. `run.summary` words the whole run, `summary` the one entry, so a
client draws the run's sentence on the folded row and each entry's own under it. A lone entry has no `run`.
`run.summary` follows `Accept-Language` the same way `summary` does.

The page stays a page of entries, so a client that ignores `run` sees exactly what `display=true` gives.
The day is the caller's, in the timezone their dates are shown in (`tix user time`). A folded
page does not end inside a run: it reads up to 100 entries past `limit` to finish the run its last entry is
in, and the cursor resumes after that, so the next page never begins in the middle of a run. A run longer
than that is cut there and goes on as a run of its own on the next page. Reading the newest page again
can grow its newest run, which keeps its `first_seq`.
