# HTTP API and event stream

`tix serve` exposes the same service the CLI calls, over HTTP at `/api/v1`, plus a WebSocket event stream and the
web UI.

```sh
tix serve --listen 127.0.0.1:8080
```

[examples.md](examples.md) walks one client through the common calls in curl, Python, TypeScript and Go, from
signing in to reading the events it caused, with a version conflict handled on the way.

## Authentication

Bearer token:

```sh
curl -H "Authorization: Bearer $TIX_TOKEN" http://127.0.0.1:8080/api/v1/whoami
```

```json
{"id":"01M30B3Y1SNEPGNQJ489NMR8TT","tenant_id":"01M30B3Y1QN9WXZH9YK9VJYMFM","kind":"agent",
 "handle":"ci","scopes":["task:read","task:claim","event:subscribe"],"token_id":"01M30B6JZ96FN5R8765P6FG35Z"}
```

Browsers use a session cookie obtained from `POST /api/v1/auth/login`. The cookie is marked `Secure` when the
server is reached over TLS, and is then named `__Host-tix_session`, which no other host on the site can set; a
client may send the session as `tix_session`, and when both arrive the `__Host-` one counts. A request that a
session cookie authenticates and that changes state is refused (403) when the browser says it comes from another
origin, by `Sec-Fetch-Site` or, without that, by an `Origin` that is neither the server's host nor
`server.public_url`, and refused (415) when it has a body and no `Content-Type`. Bearer tokens are not checked.
Every response carries `Cache-Control: no-store` unless it is cacheable by design (assets, icons, calendar
feeds), and none may be framed. It ends when the browser closes, unless the step that completes the sign-in sent
`"remember": true` and the tenant offers Keep me signed in: then the session lasts the tenant's remember_ttl,
the answer's session carries `"remembered": true`, and the cookie persists with a `Max-Age` ending with the
session. Each use renews a session to its `ttl` (or `remember_ttl`) past that use, at most once a minute and
never past `max_lifetime` (or `remember_max_lifetime`) after the sign-in; a remembered session's cookie is
sent again with the new `Max-Age` when that happens, and `GET /whoami` with a session carries
`session_expires_at`. `GET /api/v1/auth/session-policy` needs no credential and answers the tenant's `ttl`,
`idle_timeout`, `remember_ttl`, `max_lifetime` and `remember_max_lifetime` in force, beside the server's; `0s`
means off. A session left unused past the idle timeout answers `401` like an expired one. See
[configuration.md](configuration.md#sign-in-sessions).

A missing or invalid credential is `401`. A valid credential without the required scope is `403`.
A token created with `"require_claim": true` on `POST /api/v1/tokens` also gets `403` for a move, edit, tag
change, project move or delete of a task its actor holds no live claim on, with `details.claim_required`
naming the task; token listings carry `require_claim`. See
[agents.md](agents.md#tokens-that-require-a-claim).

A client may name itself in `X-Tix-Client`: `cli` or `mcp`. The tix client and `tix mcp` send it. It only
changes how a token request is recorded in the audit log (`cli-remote` or `mcp` instead of `api`) and grants
nothing; a session cookie is recorded as `web` whatever the header says. Every audit entry carries `via`, the
access channel and what identified the caller, and `GET /api/v1/audit` filters it with `via` and `token`. See
[audit-log.md](audit-log.md).

A client that draws who did something reads `via.kind`, `via.token_name` and `via.token_id` from each entry of
`GET /api/v1/audit` and `GET /api/v1/tasks/{ref}/audit`, and from each event. `token_name` is the name the token
had when the change was made; a token's secret is never recorded. A comment carries no `via`: its channel is on
the `comment.add` audit entry and the `comment.added` event.

### Several tenants on one host

A host no domain claims, or one whose domain a global admin marked shared, serves several tenants. A sign-in
there names its tenant in `X-Tix-Tenant`:

```sh
curl -H "X-Tix-Tenant: test" -H "Content-Type: application/json" \
  -d '{"email":"villy@example.com","password":"...","surface":"cli"}' https://tix.example.com/api/v1/auth/login
```

Later requests need no header: the session or token presented picks the tenant it was minted in. A host bound
to one tenant refuses a header naming another with `403`. The tix client sends the header only for
`tix login --tenant`, which trades the session for a token (`POST /tokens` with the session cookie and the
same header) and stores that. See [tenancy.md](tenancy.md#switching-tenant) for the whole resolution order.

`GET /whoami` names the caller's tenant (`tenant_key`, `tenant_name`) and carries its resolved `theme` for every
credential, and `features`, the sorted names of the feature flags on for the tenant
([feature-flags.md](feature-flags.md)). It lists the caller's `memberships` for a session and for a token
carrying `account:read`; `*` does not imply it, so an agent's token does not learn where else its owner works.
`POST /ssh-keys` with `"all_tenants": true` enrols the caller's own key in each of those tenants, one audited
enrolment per tenant, and answers the enrolment in the caller's tenant with `enrolled_in` listing the tenants it
was added to; a token needs `account:read` for it, and it takes no `actor_id`.

`GET /account/sessions` lists the caller's own unexpired sessions in this tenant, newest first, as
`{"items":[{"id","created_at","expires_at","method","second_factor","user_agent","current"}],"next_cursor"}`.
`current` is true for the session whose cookie the request carried, and never for a token request.
`DELETE /account/sessions/ID` ends one of them and answers `204`; another person's session, or none, is `404`.
Neither returns a session token or its hash. A session may call both; a token needs `account:read`.

## Health

| Route | Purpose |
| --- | --- |
| `GET /healthz` | liveness; `{"status":"ok","version":"dev"}` |
| `GET /readyz` | readiness; checks the database and the applied migrations |

Neither requires authentication, which is what a load balancer needs.

```json
{"ready":true,"checks":[{"name":"database","ok":true},{"name":"migrations","ok":true}]}
```

## Release

`GET /api/v1/release` answers what the web's [release screen](web-ui.md#the-release-screen) shows, to any
signed-in caller, so a client can draw the same screen. It reads the server's own six-hourly release check,
the one the browser reads, and never waits on it.

```json
{"running":"0.58.0","latest":"0.59.0","status":"newer","newer":true,"checked":true,"failed":false,
 "notes":"### Features\n\n* ...",
 "methods":[{"id":"binary","name":"Release binary","help":"...","command":"tix update"},
  {"id":"container","name":"Container image","help":"...","command":"podman pull ghcr.io/heliopsy/tix:0.59.0"},
  {"id":"go","name":"Go toolchain","help":"...","command":"go install github.com/heliopsy/tix@v0.59.0"}],
 "changes":{"running":{"version":"0.58.0","date":"2026-11-10","notes":"..."},"earlier":[],"untagged":false}}
```

`status` is `newer`, `current`, `unknown` (a version this build cannot order), `failed` (the last check got
no answer) or `pending` (none has finished). `notes` and `methods` are empty unless `newer`. `changes` is the
`CHANGELOG.md` embedded in the binary: the running version's entry, left out for a build that is not a tagged
release (`untagged`), and up to ten entries before it, or the eleven newest without it. Every note is Markdown
with its links taken out, for the client to render. `tix update --check` asks GitHub from the client instead.

## OpenAPI

`GET /api/v1/openapi.json` serves the OpenAPI 3.1 document of this API, with no credential. It is
[api/openapi.yaml](../api/openapi.yaml), generated from the capability registry by `just openapi` and
embedded in the binary, so it describes the server it is read from. Every operation names the scope it
needs, its error statuses and, where one exists, the OpenSpec capability that specifies it.
Every query parameter is described by the doc comment of its field on the operation's query type in
`internal/httpapi/query.go`, and every path parameter by the table in `internal/openapi/params.go`; a
parameter without a description fails the build.

The document is never edited by hand. A contributor changing a route runs `just openapi` and commits the
result, and the build fails while the committed file differs from what the registry produces.

`tix mcp` builds its MCP tools from the same document, one per JSON operation, so a route is an agent's tool
as soon as it is in the document. See [mcp.md](mcp.md).

## Routes

Everything below is under `/api/v1`.

The table is generated from the OpenAPI document by `just openapi`, one row per area, so it lists exactly
the routes the server registers. The areas are the first segment of each operation's name.

<!-- BEGIN ROUTES: generated by `just openapi`, do not edit by hand -->
| Area | Routes |
| --- | --- |
| access | `GET /access/explain` |
| account | `GET /account/log`, `GET /accounts`, `GET /accounts/{email}/log` |
| actor | `GET /actors`, `GET /actors/{id}`, `GET /actors/{id}/avatar`, `PUT /actors/{id}/avatar`, `DELETE /actors/{id}/avatar`, `PUT /actors/{id}/handle` |
| agent | `POST /actors`, `PUT /actors/{id}/owner`, `PUT /actors/{id}/visibility` |
| api | `GET /openapi.json` |
| artifact | `GET /artifact-limits`, `GET /tasks/{ref}/artifacts`, `PUT /tasks/{ref}/artifacts` |
| audit | `GET /audit`, `GET /audit/facets` |
| bundle | `POST /bundles/export`, `POST /bundles/import` |
| calendar | `GET /calendar`, `POST /calendar`, `PATCH /calendar`, `DELETE /calendar`, `GET /calendar/feeds/{file}`, `POST /calendar/rotate` |
| claim | `POST /claims/next`, `POST /claims/sweep`, `POST /tasks/{ref}/claim`, `POST /tasks/{ref}/claim/reclaim`, `POST /tasks/{ref}/claim/release`, `POST /tasks/{ref}/claim/renew` |
| comment | `PATCH /comments/{id}`, `DELETE /comments/{id}`, `PUT /comments/{id}/reactions/{emoji}`, `DELETE /comments/{id}/reactions/{emoji}`, `GET /tasks/{ref}/comments`, `POST /tasks/{ref}/comments` |
| connection | `GET /connections`, `DELETE /connections/{id}` |
| dav | `GET /dav`, `GET /dav/passwords`, `POST /dav/passwords`, `DELETE /dav/passwords/{id}` |
| dependency | `GET /tasks/{ref}/deps`, `POST /tasks/{ref}/deps`, `GET /tasks/{ref}/deps/graph`, `DELETE /tasks/{ref}/deps/{dep}` |
| domain | `GET /domains`, `POST /domains`, `GET /domains/{hostname}`, `PATCH /domains/{hostname}`, `DELETE /domains/{hostname}` |
| event | `GET /events`, `GET /events/poll` |
| field | `GET /projects/{ref}/fields`, `PUT /projects/{ref}/fields`, `DELETE /projects/{ref}/fields/{key}` |
| filter | `GET /filters`, `POST /filters`, `PUT /filters/order`, `GET /filters/{filter}`, `PATCH /filters/{filter}`, `DELETE /filters/{filter}` |
| global_admin | `GET /global-admins`, `POST /global-admins`, `DELETE /global-admins/{email}` |
| housekeeping | `GET /housekeeping`, `PUT /housekeeping`, `POST /housekeeping/run` |
| identity | `GET /whoami` |
| inbox | `POST /channel-deliveries/{id}/redeliver`, `GET /channels`, `POST /channels`, `PATCH /channels/{id}`, `DELETE /channels/{id}`, `GET /channels/{id}/deliveries`, `POST /channels/{id}/test`, `GET /inbox`, `GET /inbox/count`, `GET /inbox/prefs`, `PUT /inbox/prefs`, `POST /inbox/read-all`, `PUT /inbox/{id}/read`, `DELETE /inbox/{id}/read` |
| invite | `GET /auth/invites/{token}`, `POST /auth/invites/{token}`, `GET /invites`, `POST /invites`, `DELETE /invites/{id}`, `POST /invites/{id}/reissue` |
| member | `GET /members`, `POST /members`, `DELETE /members/{actorID}`, `PUT /members/{actorID}/ceiling` |
| pairing | `POST /auth/pair`, `POST /pairings` |
| project | `GET /me/starred-projects`, `GET /projects`, `POST /projects`, `GET /projects/{ref}`, `PATCH /projects/{ref}`, `DELETE /projects/{ref}`, `GET /projects/{ref}/access`, `GET /projects/{ref}/deletion`, `PUT /projects/{ref}/grants`, `DELETE /projects/{ref}/grants/{subject}`, `GET /projects/{ref}/icon`, `PUT /projects/{ref}/restriction`, `PUT /projects/{ref}/star`, `DELETE /projects/{ref}/star` |
| retention | `POST /prune`, `GET /retention`, `PUT /retention` |
| scim | `GET /scim`, `POST /scim/disable`, `POST /scim/enable`, `PUT /scim/groups`, `DELETE /scim/groups/{group}`, `POST /scim/token` |
| server | `GET /release` |
| session | `GET /account/sessions`, `DELETE /account/sessions/{id}`, `POST /auth/login`, `POST /auth/logout`, `GET /auth/session-policy`, `POST /auth/signup`, `POST /auth/ssh/challenge`, `POST /auth/ssh/verify`, `POST /auth/switch` |
| snapshot | `POST /export`, `POST /import` |
| sshkey | `GET /ssh-keys`, `POST /ssh-keys`, `DELETE /ssh-keys/{id}` |
| sso | `POST /auth/sso/begin`, `POST /auth/sso/complete`, `POST /auth/sso/exchange`, `GET /auth/sso/options`, `GET /auth/sso/providers/{id}/saml-metadata`, `GET /instance/sso/providers`, `POST /instance/sso/providers`, `GET /instance/sso/providers/{id}`, `PATCH /instance/sso/providers/{id}`, `DELETE /instance/sso/providers/{id}`, `GET /sso/instance`, `PUT /sso/instance/{id}`, `DELETE /sso/instance/{id}`, `GET /sso/providers`, `POST /sso/providers`, `GET /sso/providers/{id}`, `PATCH /sso/providers/{id}`, `DELETE /sso/providers/{id}`, `POST /sso/providers/{id}/refresh` |
| stats | `GET /stats` |
| status | `GET /status` |
| sync | `POST /sync/run`, `GET /sync/sources`, `PUT /sync/sources`, `DELETE /sync/sources/{id}` |
| tag | `GET /tags`, `POST /tasks/{ref}/tags`, `DELETE /tasks/{ref}/tags/{name}` |
| task | `POST /projects/{ref}/tasks/export`, `POST /projects/{ref}/tasks/import`, `POST /snoozes/wake`, `GET /tasks`, `POST /tasks`, `POST /tasks/bulk`, `GET /tasks/{ref}`, `PATCH /tasks/{ref}`, `DELETE /tasks/{ref}`, `GET /tasks/{ref}/audit`, `POST /tasks/{ref}/checklist`, `POST /tasks/{ref}/copy`, `GET /tasks/{ref}/lease`, `PUT /tasks/{ref}/level`, `POST /tasks/{ref}/move`, `POST /tasks/{ref}/restore`, `POST /tasks/{ref}/route`, `PUT /tasks/{ref}/snooze`, `DELETE /tasks/{ref}/snooze`, `PUT /tasks/{ref}/star`, `DELETE /tasks/{ref}/star`, `GET /tasks/{ref}/tags`, `POST /tasks/{ref}/transition`, `DELETE /tasks/{ref}/trash`, `GET /tasks/{ref}/tree` |
| template | `GET /templates`, `POST /templates`, `GET /templates/{ref}`, `PATCH /templates/{ref}`, `DELETE /templates/{ref}`, `POST /templates/{ref}/use` |
| tenant | `GET /tenants`, `POST /tenants`, `GET /tenants/{ref}`, `PATCH /tenants/{ref}`, `DELETE /tenants/{ref}`, `GET /tenants/{ref}/domains`, `GET /tenants/{ref}/features`, `PUT /tenants/{ref}/features/{name}`, `DELETE /tenants/{ref}/features/{name}`, `GET /tenants/{ref}/icon`, `POST /tenants/{ref}/members`, `GET /tenants/{ref}/users`, `POST /tenants/{ref}/users`, `PATCH /tenants/{ref}/users/{id}`, `DELETE /tenants/{ref}/users/{id}` |
| time | `GET /me/time`, `PATCH /me/time` |
| token | `GET /tokens`, `POST /tokens`, `DELETE /tokens/{id}`, `POST /tokens/{id}/rotate` |
| totp | `GET /auth/totp`, `POST /auth/totp`, `DELETE /auth/totp`, `POST /auth/totp/confirm`, `POST /auth/totp/recovery-codes`, `POST /auth/totp/verify`, `DELETE /users/{id}/totp` |
| trash | `GET /trash` |
| user | `GET /users`, `POST /users`, `GET /users/{id}`, `PATCH /users/{id}`, `DELETE /users/{id}` |
| view | `GET /views/{view}/groups`, `DELETE /views/{view}/groups`, `PATCH /views/{view}/groups/{group}`, `PUT /views/{view}/order` |
| webhook | `GET /webhooks`, `PUT /webhooks`, `GET /webhooks/deliveries`, `POST /webhooks/deliveries/{id}/redeliver`, `DELETE /webhooks/{id}`, `POST /webhooks/{id}/ping` |
| workflow | `GET /workflow-templates`, `POST /workflow-templates/{key}/apply`, `GET /workflows`, `PUT /workflows`, `GET /workflows/{key}`, `PUT /workflows/{key}`, `DELETE /workflows/{key}` |
<!-- END ROUTES -->

`GET /events` is the WebSocket event stream, see [The event stream](#the-event-stream). The calendar feed
answers with no credential. More on some areas: [Second factor](#second-factor), SSH keys in
[deployment.md](deployment.md#enrolling-a-key), [Trash](#trash), [Housekeeping](#housekeeping), statistics in
[statistics.md](statistics.md), `GET /status` (the report `tix status` prints) in [scripting.md](scripting.md),
live connections in [deployment.md](deployment.md#live-connections), [Calendar feed](#calendar-feed),
[Inbox](#inbox), [Notification channels](#notification-channels) and [Task templates](#task-templates).

Every route above has a command: `tix doctor`, `tix login`, `tix user totp`, `tix user key`, `tix actor`,
`tix stats`, `tix status` and `tix connection` among the less obvious ones. [commands.md](commands.md)
lists them.

### SCIM provisioning

`tix serve` also answers SCIM 2.0 under `/scim/v2`, beside `/api/v1`, for an identity provider holding a
token with the `scim:provision` scope. Those endpoints are not in the routes table above, the OpenAPI document
or `tix mcp`: SCIM describes itself through its own `ServiceProviderConfig`, `ResourceTypes` and `Schemas`. The
`/api/v1/scim` routes in the table are the tenant admin's switch, token and group mappings. See
[scim.md](scim.md).

### CalDAV

`tix serve` also answers CalDAV under `/dav/`, with `/.well-known/caldav` redirecting there, for calendar and
reminders apps. Like SCIM, it describes itself through its own discovery and is not in the routes table, the
OpenAPI document or `tix mcp`. A client signs in there with HTTP Basic: the username is the person's sign-in
email or handle, the password an app password, which is an API token carrying the named-only `caldav` scope.
`*` and roles never imply `caldav`, a token holding it holds nothing else, and it is refused with `403`
(`caldav_only`) on every route outside `/dav/`, `/api/v1` included. Under `/dav/` a session cookie, a bearer
header, an account password and any other token are refused with `401` (`dav_password_required`).
`PUT` and `DELETE` there change tasks through the ordinary task operations, as the password's owner within
their current role, and are recorded on the `caldav` access channel.

The `/api/v1/dav` routes in the table manage the caller's own app passwords and need `task:read` and a
person caller; an agent is `403`. They work from a session and from a personal API token, without
`token:admin`. `POST /api/v1/tokens` refuses the `caldav` scope.

The token routes need no `token:admin` for the caller's own tokens and those of the agents it owns, from a
session or a token carrying `account:read`; somebody else's token answers `403` when listed and `404` when
revoked or rotated. `POST /api/v1/actors` creates an agent owned by the caller and needs `task:write`;
`PUT /api/v1/actors/{id}/owner` hands one over and needs `token:admin`. See
[agents.md](agents.md#your-own-tokens-and-agents).

| Route | Does |
| --- | --- |
| `GET /dav` | `enabled`, the absolute `url` of `/dav/`, the exact Basic `username`, `write` (whether the caller's role holds task write and task transition), the `collections` choices, and a `reason` when it is off |
| `GET /dav/passwords` | the caller's app passwords, revoked ones included: `id`, `name`, `scopes`, `collections`, `read_only`, `created_at`, `expires_at`, `last_used_at`, `revoked_at`; never the secret |
| `POST /dav/passwords` | from `name` and optional `collections` (`assigned`, the default, `projects` or `all`), `read_only` and `expires_at` (default never), answers `201` with the `password` once, `username` and `url`. A live name already in use is `409` |
| `DELETE /dav/passwords/ID` | revokes one of the caller's own, `204`; a client using it is refused from its next request |

[caldav.md](caldav.md) covers the collections, the field mapping and setting up each client.

### Calendar feed

Each person may hold one calendar feed: an iCalendar address a calendar app subscribes to. The
management routes act on the caller's own feed and need `task:read`. [calendar.md](calendar.md) has
the format, the state mapping and the reasons behind them.

| Route | Does |
| --- | --- |
| `GET /calendar` | the caller's feed: `id`, `filter`, `created_at`; never the secret. `404` without one |
| `POST /calendar` | creates the feed from an optional `{"filter": "..."}` and answers `201` with `token`, `path` and the absolute `url`, once. `409` when one is live |
| `PATCH /calendar` | replaces the filter with `{"filter": "..."}`; an empty string restores the default. The address stays |
| `POST /calendar/rotate` | a new `token`, `path` and `url` with the same filter; the old address answers `404` at once |
| `DELETE /calendar` | stops the feed, `204` |
| `GET /calendar/feeds/{token}.ics` | the feed itself, `text/calendar; charset=utf-8`, with no credential |

A filter is validated when it is stored, so `project:nosuch` is `404` and a term that does not parse is
`400`. The feed answer carries a strong `ETag` and `Cache-Control: private, max-age=300`, and a
request whose `If-None-Match` matches gets `304` with no body. A malformed, unknown, rotated or revoked
secret, an owner who is no longer a member and a disabled account all answer the same `404`.

```console
$ curl -s -X POST -H "Authorization: Bearer $TIX_TOKEN" http://127.0.0.1:8080/api/v1/calendar
{"id":"01M3...","tenant_id":"01M2...","actor_id":"01M2...","filter":"","created_at":"...",
 "token":"tix_cal_...","path":"/api/v1/calendar/feeds/tix_cal_....ics",
 "url":"http://127.0.0.1:8080/api/v1/calendar/feeds/tix_cal_....ics"}
```

### Project appearance

A project carries an optional `color` and `icon`. Both are accepted on `POST /projects` and `PATCH
/projects/{ref}` and returned on every project representation, omitted when unset:

```console
$ curl -s -X POST -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"key":"api1","name":"Api One","color":"amber","icon":"A"}' \
    http://127.0.0.1:8080/api/v1/projects
{"id":"01M30P5...","tenant_id":"01M30NW...","key":"api1","name":"Api One","workflow_id":"01M30NW...",
 "color":"amber","icon":"A","created_at":"...","updated_at":"..."}
```

`color` is one of `slate`, `red`, `amber`, `green`, `teal`, `blue`, `violet` or `pink`, or a custom colour as
`#rrggbb`, which is stored and returned in lowercase. `icon` is one emoji or a monogram of at most two
characters. Anything else is `400`. The CLI spellings are `--color` and `--icon` on
`tix project create` and `tix project edit`; an empty string on either clears it.

The icon can be one of two other kinds instead. `icon_name` picks a built-in symbol (`folder`, `briefcase`,
`home`, `server`, `database`, `cloud`, `code`, `terminal`, `bug`, `rocket`, `shield`, `lock`, `globe`,
`chart`, `book`, `users`, `package`, `wrench`, `flask`, `bolt`). `icon_file` uploads an image, as
`{"content_type": "...", "data": "<base64>"}`: a PNG, JPEG, WebP or SVG of at most 64 KiB, typed by its bytes
rather than by `content_type`. An SVG carrying script, event handlers, `foreignObject` or an external
reference is `400`. A project then carries `icon_image`, the image's digest.

A project has at most one kind at a time. Sending one replaces whichever it had, sending two non-empty ones
is `400`, and sending any of them empty clears the icon.

```console
$ curl -s -X PATCH -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d "{\"icon_file\":{\"data\":\"$(base64 -w0 logo.png)\"}}" http://127.0.0.1:8080/api/v1/projects/api1
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" -o logo.png http://127.0.0.1:8080/api/v1/projects/api1/icon
```

`GET /projects/{ref}/icon` answers with the image itself: its content type, `X-Content-Type-Options:
nosniff`, a `Content-Security-Policy` that forbids script and sandboxes the document, and an `ETag` that
`If-None-Match` revalidates to `304`. A project whose icon is not an uploaded image answers `404`. Snapshots
and bundles carry `icon` and `icon_name`, never the image bytes.

### Feature flags

`GET /tenants/{ref}/features` lists every flag the server declares as it stands for the tenant: `default`,
`instance_default`, `override` when the tenant set it, `enabled` and `source` (`default`, `instance` or
`tenant`). `PUT /tenants/{ref}/features/{name}` takes `{"enabled": true}` or `false` and answers with the flag;
`DELETE` on the same path clears the tenant's setting and answers `204`, also when there was none. All three need
`tenant:admin`; a global admin may name any tenant. An undeclared name is `400`. See
[feature-flags.md](feature-flags.md).

### Tenant icons

A tenant carries an icon the same way, so a switcher listing several tenants tells them apart: `icon`,
`icon_name` or `icon_image` on the tenant, at most one set, with the same built-in names and the same image
checks as a project. `PATCH /tenants/{ref}` takes `icon`, `icon_name` and `icon_file` exactly as a project
update does, and needs the same `tenant:admin` as the rest of the tenant settings. Each of `whoami`'s
`memberships` carries the tenant's `icon`, `icon_name` and `icon_image`, and `whoami` itself carries its own
tenant's as `tenant_icon`, `tenant_icon_name` and `tenant_icon_image`. A tenant with none is drawn with a
monogram of its name, the first letter of its first two words.

```console
$ curl -s -X PATCH -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"icon_name":"rocket"}' http://127.0.0.1:8080/api/v1/tenants/~
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" -o acme.png http://127.0.0.1:8080/api/v1/tenants/acme/icon
```

`GET /tenants/{ref}/icon` answers like the project icon route, and any member of the tenant may read it, even
from a session or token in another of their tenants, since the switcher draws them all. A token reaches
another tenant's icon only when it carries `account:read`. A tenant the caller does not belong to, or one
without an uploaded image, answers `404`.

### Actor pictures

A person or an agent can carry a picture, drawn in place of its monogram. An actor that has one carries
`avatar_image`, the picture's digest, on `GET /actors`, `GET /actors/{id}`, `GET /whoami`, the users
listings and wherever else an actor is returned. `{id}` takes an identifier, a handle, or `~` for the caller.

```console
$ curl -s -X PUT -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d "{\"name\":\"me.png\",\"data\":\"$(base64 -w0 me.png)\"}" http://127.0.0.1:8080/api/v1/actors/~/avatar
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" -o ada.png http://127.0.0.1:8080/api/v1/actors/ada/avatar
$ curl -s -X DELETE -H "Authorization: Bearer $TIX_TOKEN" http://127.0.0.1:8080/api/v1/actors/~/avatar
```

`PUT` takes `data` (the image, base64), and optionally `name` and `content_type`, which must agree with the
bytes when given. The image is a PNG, JPEG or WebP of at most 1 MiB and 4096 pixels on each side, and
nothing may follow its end, so a file that is also an archive or a script is refused. The server decodes
it, applies a JPEG's orientation, crops the centre square and stores a 128x128 PNG it encoded itself, so
no metadata survives. A refusal is `400` with `field: avatar`; a body past the limit is `413`. The answer
is the actor with its new `avatar_image`. `DELETE` answers `204`, also when there was no picture.

Your own picture needs a token or session that may read tasks; anybody else's, an agent's included, needs
`user:admin` and a role at least as high as theirs. A token pinned to one project cannot change any.

`GET /actors/{id}/avatar` answers with the PNG itself, to any session or token of the tenant: `Content-Type:
image/png`, `X-Content-Type-Options: nosniff`, a sandboxing `Content-Security-Policy`, `ETag` set to the
quoted digest and `Cache-Control: private, no-cache`, and `If-None-Match` revalidates to `304`. An actor
without a picture, or one of another tenant, answers `404`. A change emits `actor.updated`, which only a
subscriber holding `user:admin` receives, and writes `actor.avatar_set` or `actor.avatar_remove` to the
audit log.

### Deleting a project

`DELETE /projects/{ref}` is permanent. A project holding tasks, soft deleted ones included, needs one of two
query parameters, and without either the answer is `422` with code `precondition` and a `tasks` detail:

- `move_tasks_to=KEY` moves every task to that project first. Each gets the target's next number, keeps its
  identifier and so its comments, attachments, tags, dependencies, stars and history, and has its status
  mapped onto the target's workflow: the same state, else the first state of the same category, else the
  initial state. It needs `task:write` on the target, and an archived target is `422`.
- `delete_tasks=true` deletes them permanently with the project.

Both at once is `400`. A deletion answers `200` with what it did: `tasks` live tasks and `trashed` ones in the
trash, and `deleted`, how many tasks it removed permanently (zero for a move). `GET /projects/{ref}/deletion`
takes the same parameters and returns the same shape without writing, with `deleted` at zero and
`would_delete` saying how many tasks `delete_tasks=true` would remove. It is how to see the mapping first:

```console
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" \
    'http://127.0.0.1:8080/api/v1/projects/old/deletion?move_tasks_to=ops'
{"project":"old","tasks":3,"trashed":0,"deleted":0,"move_to":"ops",
 "statuses":[{"from":"todo","to":"todo","tasks":2},{"from":"review","to":"doing","tasks":1}],"dry_run":true}
```

Every moved task records a `task.move` audit entry and a `task.updated` event naming its old and new
reference, and every deleted one a `task.delete` entry and a `task.deleted` event with `hard: true`.

### Changing a project's key

`PATCH /projects/{ref}` accepts `key`, which renames the project and every task reference with it: `infra-8`
becomes `ops-8`. The old key is kept as an alias of the project for as long as the project exists, so a path,
a `project_ref`, a filter or a task reference that still names it resolves to the renamed project, and the
response carries the new key and the new `ref`. A key that is the current key or an old key of another
project is `409`; a key that breaks the key rules is `400`. The `project.updated` event of a rename carries
`previous_key` beside `key`.

```console
$ curl -s -X PATCH -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"key":"ops"}' http://127.0.0.1:8080/api/v1/projects/infra
{"id":"01M30P5...","key":"ops","name":"Infrastructure", ...}
$ curl -s -H "Authorization: Bearer $TIX_TOKEN" http://127.0.0.1:8080/api/v1/tasks/infra-8
{"id":"01M6...","ref":"ops-8", ...}
```

### Updating a task

`PATCH /tasks/{ref}` changes only the fields the body names; an absent key leaves that field alone. To clear
a field, send the value that means empty: `null` for `due_at`, `""` for `assignee_actor_id`, `parent_ref`
and `recurrence`, `"0"` for `lease`, `[]` for `tags`, and `null` for one key inside `custom_fields`.
A timestamp or any other value sets the field.

```console
$ curl -s -X PATCH -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"due_at":null}' http://127.0.0.1:8080/api/v1/tasks/infra-8
{"id":"01M6...","ref":"infra-8","title":"Fix login", ...}
```

### Quick add

`POST /tasks` with `"parse": true` reads `title` as a quick-add line, the syntax
[features.md](features.md) describes, and takes the attributes it names out of the title before the task
is created. Relative dates (`due:fri`, `due:+3d`) count in UTC, since the API knows nobody's zone. A field
in the body that the line contradicts is `400`; an unknown project, handle or parent is `404`, as it is
for the explicit field. Without `parse` the title is stored as given.

```console
$ curl -s -X POST -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"title":"Fix login !high #auth due:2026-11-20 +infra","parse":true}' \
    http://127.0.0.1:8080/api/v1/tasks
{"id":"01M6...","ref":"infra-9","title":"Fix login","priority":2,"tags":["auth"], ...}
```

### Recurring tasks

A task carries an optional `recurrence`, a repeat rule in the syntax [features.md](features.md)
describes, and `recurrence_next_id`, the identifier of the task it spawned when it was finished. Both are
omitted when empty. `POST /tasks` accepts `recurrence`; `PATCH /tasks/{ref}` accepts it too, where `""`
removes the rule and an absent key leaves it alone. The rule comes back in its canonical spelling, so
`"weekly on thu,mon"` is returned as `"every week on mon,thu"`. A rule that does not parse is `400`.
`recurrence_next_id` is never accepted as input.

```console
$ curl -s -X POST -H "Authorization: Bearer $TIX_TOKEN" -H 'Content-Type: application/json' \
    -d '{"project_ref":"home","title":"Pay rent","due_at":"2026-12-01T00:00:00Z","recurrence":"monthly"}' \
    http://127.0.0.1:8080/api/v1/tasks
{"id":"01M6...","ref":"home-4","title":"Pay rent","status":"todo","due_at":"2026-12-01T00:00:00Z",
 "recurrence":"every month", ...}
```

Moving a recurring task into a done state, through `/transition`, `/route` or a claim release with a final
status, creates the next occurrence in the same transaction. The stream carries the move's
`task.transitioned` event with `next`, the new task's reference, followed by an ordinary `task.created`
event whose payload names `recurs_from`. Moving into a cancelled state creates nothing.

### SSH key sign-in

A person with an enrolled SSH key can sign in without a password. Both routes are public, like
`POST /auth/login`, and the tenant is the one the Host resolves to.

`POST /auth/ssh/challenge` takes no body and answers a nonce, valid for two minutes, and the namespace the
signature must be made under, `tix-login@` followed by the request's host. The host has to be one the server
answers as: the host of `server.public_url`, a domain a tenant claims, or a loopback name. Any other host is
refused with 422 on both routes, so set `server.public_url` on a server reached by a name no tenant claims:

```console
$ curl -s -X POST https://tix.example/api/v1/auth/ssh/challenge
{"nonce":"...","namespace":"tix-login@tix.example","expires_at":"..."}
```

Sign the nonce bytes, with no trailing newline, as `ssh-keygen -Y sign` does, and post the armored
signature with the public key:

```console
$ printf %s "$nonce" > nonce && ssh-keygen -Y sign -f ~/.ssh/id_ed25519 -n tix-login@tix.example nonce
$ jq -n --arg k "$(cat ~/.ssh/id_ed25519.pub)" --arg s "$(cat nonce.sig)" --arg n "$nonce" \
    '{public_key:$k, signature:$s, nonce:$n}' |
  curl -s -X POST -H 'Content-Type: application/json' -d @- https://tix.example/api/v1/auth/ssh/verify
{"session":{"token":"...","actor_id":"...","tenant_id":"...","expires_at":"..."}}
```

The answer is shaped like `POST /auth/login`'s: a session (also set as a cookie), or, for a person with a
second factor, a challenge whose ticket finishes on `POST /auth/login` with the code. An optional `tenant`
names the tenant the caller means; a different resolved tenant is refused with `400`. A nonce is accepted
once per key. Refusals are `401` and say which check failed: an expired or foreign challenge, a signature
that does not verify or was made under another namespace, a key that is not enrolled
(`details.reason` `ssh_key_not_enrolled`) or was revoked (`ssh_key_revoked`), or a challenge already used.
[deployment.md](deployment.md#signing-in-from-the-command-line-with-a-key) has the reasoning.

### Self-service sign-up

Where the operator turned sign-up on (`auth.signup`, see [deployment.md](deployment.md#self-service-sign-up)),
`POST /auth/signup` creates an account without a credential. A client finds out whether it is offered from
`GET /auth/sso/options`, which carries `sign_up` only while it is: `role`, the role a new account gets
(`viewer` or `member`), and in domains mode `domains`, the only address domains accepted.

The body takes `email` and `password` (at least 12 characters), and optionally `handle` and `display_name`.
Nothing else is read; a `role` field is ignored.

```console
$ curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"email":"ada@example.org","password":"correct horse battery"}' https://tix.example/api/v1/auth/signup
{"email":"ada@example.org","message":"if this address was not registered already, its account is ready: sign in with it and the password you chose"}
```

The answer is `200` with the same body whether the address was free or already had an account, and no
session: sign in next with `POST /auth/login`. A taken handle gets a number added. Input the server refuses is
`400` with `details.field` naming `email`, `password`, `handle` or `display_name` (an address outside the
accepted domains is `email`). Where sign-up is not offered, because it is off, the request resolved to another
tenant, or the tenant signs in through single sign-on only, the answer is `404`. More than 5 sign-ups from one
address inside the refill window is `429` with `Retry-After`, one more allowed every 10 minutes.

### Single sign-on

`GET /auth/sso/options` needs no credential and answers what the tenant's sign-in screen offers: its
`password_login` policy, its enabled `providers`, each with `key`, `display_name` and `kind`, and `app_sign_in`,
true when a native app may sign in through those providers (the server lists an address in
`auth.sso_app_redirects`). `sign_up` is there while self-service sign-up is offered; see above.

A sign-in through a provider is two calls, neither needing a credential. `POST /auth/sso/begin` takes
`provider` (the key), `redirect_uri` and `surface`, optionally `remember`, and answers `auth_url` to open,
`state`, and `flow`, a sealed value to keep. The redirect URI is the browser callback
`PUBLIC_URL/login/sso/callback` or a loopback address such as `http://127.0.0.1:PORT/callback`; anything else is
refused. After the provider redirects back, `POST /auth/sso/complete` takes `flow`, `code` and `state` (or
`error`) and answers as `POST /auth/login` does: a session, also set as a cookie, or a second factor challenge
finished on `POST /auth/login`. A refusal after the provider vouched for someone is `403` with a
`reason` such as `sso_not_member` or `sso_email_unverified`.

#### Signing in from an app

A native app signs in through a provider in the system browser, by opening `/login/sso/KEY` with
`app_redirect`, `code_challenge`, `code_challenge_method=S256` and `app_state`; the browser comes back to the
app's redirect with `code` and `state`, or with `error` and `state` (see
[sso.md](sso.md#signing-in-from-the-app)). The app then trades the code, without a credential:

```http
POST /api/v1/auth/sso/exchange
Content-Type: application/json

{"code": "CODE", "code_verifier": "VERIFIER"}
```

The answer is exactly what `POST /auth/login` gives for a completed sign-in: `200` with `session` (`token`,
`actor_id`, `tenant_id`, `expires_at`, `remembered`, which is always true here), `second_factor_due` when the
tenant's policy applies, and the same session cookie. Send `session.token` as the cookie, as after a password
sign-in. A body that is not JSON, or lacks `code` or `code_verifier`, is `400`. An unknown, used or expired
code, or a verifier whose S256 is not the challenge, is `401` `invalid credentials`; the code is spent either
way. A code lives two minutes and is taken once.

`/sso/providers` lists and creates providers and `/sso/providers/{id}` (a key or an ID) reads, changes
(`PATCH`, omitted fields unchanged) and deletes one; all need `sso:admin`. `client_secret` is accepted on create
and change and never returned: `secret_set` and `secret_hint` say what is stored. `PATCH /tenants/{ref}`
takes `password_login` (`allowed` or `disabled`). See [sso.md](sso.md).

`POST /sso/providers/{id}/refresh` reads a SAML provider's IdP metadata again from its stored
`idp_metadata_url` and answers the provider, as `tix serve` does every `auth.saml_metadata_refresh`. A
provider carries how the last read went in `metadata_refresh` (`at`, `result` of `updated`, `unchanged` or
`failed`, `error`, the `added` and `removed` certificate counts, and `next` when the server reads it on a
schedule), the certificates the metadata stopped naming in `idp_certificates_retiring` with the `until` they
are trusted, and the settings an admin set in `idp_pinned`. A failed read is recorded and answered `502` for an
unreachable IdP, `400` for metadata that is not valid; the provider keeps its certificates. A provider with no
metadata URL is `422`. See [sso.md](sso.md#certificate-rollover).

### Pairing the mobile app

A pairing lets the tix mobile app connect from a scanned QR code. `POST /pairings` needs a credential and
answers `201` with a one-time `code`, the `link` the QR code holds, `kind`, `actor_id`, `actor_handle`,
`tenant_key` and `expires_at`, ten minutes on. Only the code's hash is stored, so the answer is the one place
it appears. With no body, or no `scopes`, it pairs the caller's own sign-in, which a token cannot ask for
(`403`). With `scopes` it is a token pairing: `actor_id` (a handle or an ID, the caller when empty), `name`,
`project_id`, `expires_at` and `require_claim` describe the token, as `POST /tokens` takes them, and it needs
exactly what minting that token needs. The link is built on the address the request reached, or
`server.public_url` on a shared host.

The link is versioned:

```text
tix://pair?v=1&server=https%3A%2F%2Ftix.example.com&tenant=acme&code=CODE
```

`server` is the server root, without `/api/v1`; `tenant` is the key to send as `X-Tix-Tenant`; `code` is 43
characters of URL-safe base64. A reader refuses a link whose `v` it does not know, and a `server` that is not
`http` or `https`. The app trades the code without a credential:

```http
POST /api/v1/auth/pair
Content-Type: application/json
X-Tix-Tenant: acme

{"code": "CODE"}
```

The answer is `200` with `kind`, `tenant_id`, `tenant_key`, `actor_id` and `actor_handle`, and:

- for `kind` `token`, `token`, the minted token with its value shown once, acting as the actor the pairing
  named, with exactly the scopes, project, expiry and claim rule chosen when pairing;
- for `kind` `session`, what `POST /auth/login` answers on the `cli` surface: a remembered `session`, or a
  `challenge` when the person has a second factor or the tenant requires one there. The app finishes a
  challenge on `POST /auth/login` with `ticket` and `code`, sending the same `X-Tix-Tenant`. A session paired
  from a single sign-on session signs in with the same provider's method, so a tenant confining single sign-on
  sessions holds the app's to the same rules.

No cookie is set. An unknown, used or expired code is `401` `invalid credentials`, the same answer for each,
and so is a code whose person has since been disabled or left the tenant. A code is taken by the call that
redeems it, including one that answers a challenge. The route counts as a sign-in attempt and shares the
per-address throttle, so a burst past it is `429` with `Retry-After`. Creation and redemption are audited
as `pairing.create` and `pairing.redeem`; the token or session is revoked like any other.

### Second factor

When the tenant requires a code on the surface a sign-in names, `POST /auth/login` answers the password
step with a challenge instead of a session. `surface` is `web`, `cli` or `ssh`; leaving it out means `cli`,
so omitting it never walks past a requirement:

```console
$ curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"email":"ana@example.com","password":"...","surface":"cli"}' \
    http://127.0.0.1:8080/api/v1/auth/login
{"challenge":{"kind":"code","ticket":"..."}}
```

The second step sends the ticket back with the code, and no password. A recovery code is accepted in place
of a code. The answer is the session, set as a cookie too:

```console
$ curl -s -X POST -H 'Content-Type: application/json' \
    -d '{"ticket":"...","code":"123456"}' http://127.0.0.1:8080/api/v1/auth/login
{"session":{"token":"...","actor_id":"...","tenant_id":"...","expires_at":"..."}}
```

A challenge of kind `enrol` carries an `enrolment` (`secret`, `uri`, `issuer`, `account`) for a user the
requirement applies to who has no factor yet; the second step confirms a code from it, and the answer then
also carries `recovery_codes`, once. There is no way to send a code with the password in one call.

| Route | Effect |
| --- | --- |
| `GET /auth/totp` | the caller's enrolment and what the tenant requires of them |
| `POST /auth/totp` | start an enrolment; `201` with `secret` and `uri`, inert until confirmed |
| `POST /auth/totp/confirm` | `{"code":"..."}` confirms it and returns `{"codes":[...]}`, the recovery codes, once |
| `POST /auth/totp/recovery-codes` | replace the caller's recovery codes and return the new set once |
| `DELETE /auth/totp` | `{"code":"..."}`, the current code or an unused recovery code, removes the caller's own enrolment; `204`. An unconfirmed enrolment needs no body |
| `POST /auth/totp/verify` | `{"code":"..."}` proves the caller's existing factor and mints nothing; `204`. It is for a surface whose first factor is not a password, such as an SSH key |
| `DELETE /users/{id}/totp` | clear another user's enrolment; needs `totp:admin`; `204` |

API tokens never meet a second factor. [second-factor.md](second-factor.md) covers the policy, the key and
recovery.

### Creating a tenant

`POST /api/v1/tenants` needs a global admin: a session of one, or a token naming `global:admin` whose actor is
one (see [tenancy.md](tenancy.md#global-admins)). `admins` is optional; each entry takes `email` and optionally
`handle`, `display_name` and `password`. A password left out is generated and returned once in
`initial_credentials`; one given is not echoed back.

```http
POST /api/v1/tenants
Authorization: Bearer tix_pat_...

{"key": "test", "name": "Test",
 "admins": [{"email": "villy@example.com"}, {"email": "icek@example.com", "display_name": "Icek"}]}
```

```json
{
  "id": "01JTENANT0000000000000000A", "key": "test", "name": "Test", "created_at": "2026-11-06T12:00:00Z",
  "admins": [
    {"user_id": "01JUSER00000000000000000AA", "email": "villy@example.com", "handle": "villy", "password_generated": true},
    {"user_id": "01JUSER00000000000000000AB", "email": "icek@example.com", "handle": "icek", "password_generated": true}
  ],
  "initial_credentials": [
    {"email": "villy@example.com", "handle": "villy", "password": "xxxxxx-xxxxxx-xxxxxx-xxxxx1"},
    {"email": "icek@example.com", "handle": "icek", "password": "xxxxxx-xxxxxx-xxxxxx-xxxxx2"}
  ]
}
```

The answer is 201. A tenant admin is 403. An admin email that already has an account makes that account an admin
of the new tenant with its own password; supplying a password for it is 400. A bad email, an address named
twice, two admins sharing a handle, a password under 12 characters or more than 10 admins is 400.

A global admin also reaches `GET`, `PATCH` and `DELETE /tenants/{ref}` for any tenant, lists every tenant on
`GET /tenants`, manages any tenant's users on `/tenants/{ref}/users`, adds an existing account to one on
`POST /tenants/{ref}/members` with `email`, `role` and `handle`, and grants global admin on
`/global-admins`. Anybody else gets 403 on the global routes whatever tenant they name, and `not_found` for
another tenant on the others.

## Listing and pagination

Every list is keyset paginated. There is no `OFFSET` anywhere, so a page is stable while rows are being inserted.

```sh
curl -H "Authorization: Bearer $TIX_TOKEN" \
  'http://127.0.0.1:8080/api/v1/tasks?limit=50&sort=created_at&direction=desc'
```

```json
{"items":[ ... ],"next_cursor":"..."}
```

Pass `next_cursor` back as `cursor` for the following page. An empty or absent `next_cursor` means the last page.

The task listing also says how many tasks its filter selects:

```json
{"items":[ ... ],"next_cursor":"...","total":437}
```

`total` is counted with the same filter, tenant and token scope as the page. The count stops at 10,000; past
that `total` is 10000 and `total_capped` is `true`, so read it as a floor. `page=N` (from 1) reads page N of
`limit` tasks instead of starting from a cursor, and the response carries the `page` it served; a number past
the end serves the last page. `page` and `cursor` together are `400`. A page number is found by a keyset seek
over the same ordering, not by `OFFSET`, and its `next_cursor` continues from there like any other. A
numbered page is a position rather than a snapshot: a task created ahead of it shifts its rows. Walk a
listing with the cursor; use `page` to land where a person asked. Other listings carry neither field, and
an ndjson stream carries no envelope and so no total.

`tally=true` adds a count of the whole selection, every page of it, for a heading that summarises the list:

```json
{"items":[ ... ],"total":437,"tally":{"states":[{"project_id":"...","status":"todo","count":12}],"blocked":5,"held":2}}
```

`states` counts the tasks per project and status; whether a state is done is its project's workflow's answer.
`blocked` counts the tasks waiting on an unfinished dependency and `held` the ones under a live claim. It costs
one grouped count, so it is only answered when asked.

`due_before` and `due_after` narrow a task listing to a deadline window. Both take `YYYY-MM-DD`, `YYYY-MM-DD
HH:MM` or RFC 3339, both ends are inclusive, and both drop a task carrying no deadline. There is no
`overdue` parameter: a caller holds a clock, so "overdue" is `due_before` set to now. The filter expression's
`due:overdue` is that bound, worked out where the expression is parsed.

Sort fields for tasks are `urgency` (the default), `created_at`, `updated_at`, `priority`, `due_at`, `seq` and
`title`. `urgency` is a compound ordering: priority first, most urgent priority leading, then due date within a
shared priority, soonest deadline leading. A task with no due date sorts after every dated task at the same
priority, as if its deadline were the most distant. An unparseable cursor or limit is `400` with the standard
envelope.

The CLI equivalents are `--cursor`, `--limit`, `--sort`, `--desc`, `--all` to follow cursors until exhausted, and
`--page N` on `tix task ls`, which reports `page N of M, T tasks` on standard error.

### Checklists

A task's `body` is Markdown, and its GitHub task-list items (`- [ ]` and `- [x]`) are its checklist. A
task read carries `"checklist": {"done": 1, "total": 3}` when the description has items and omits the
field when it has none. The count is computed from the body on every read, so it never appears in an
audit snapshot or an export.

`POST /tasks/{ref}/checklist` with `{"item": 2, "done": true, "version": 7}` ticks item 2, counted from 1
in reading order with nested items included, and `"done": false` clears it. Only that item's marker in
the body changes. It needs `task:write`, answers with the task, and records an ordinary `task.update`
whose payload names the item. `version` is optional and, when given, a stale one is refused with `409`
like any other update; an item number the description does not have is a `400` that names the total. An
item already in the asked-for state answers `200` and writes nothing.

`checklist=true|false` narrows a listing to tasks whose body does or does not carry a checklist marker,
and `checklist_open=true|false` to those that do or do not carry an unticked one. See
[filtering.md](filtering.md#checklists).

### Reactions

`PUT /comments/{id}/reactions/{emoji}` adds the caller's emoji reaction to a comment and
`DELETE /comments/{id}/reactions/{emoji}` takes it back. The emoji is percent-encoded in the path, for
example `/comments/ID/reactions/%F0%9F%91%8D` for 👍, and must be a single emoji grapheme, or the call is
`invalid`. Both answer `200` with the comment, whether or not anything changed, and only a call that changed
something writes an audit entry and emits `comment.reacted` or `comment.unreacted`, whose payload carries
`ref`, `task_id`, `emoji` and `reacted`. An unknown or deleted comment is `not_found`. Both need
`comment:write`. Reactions notify nobody.

A comment read, from `GET /tasks/{ref}/comments` or any call that returns a comment, carries its reactions,
grouped by emoji in the order each was first used and omitted when there are none:

```json
"reactions": [
  {"emoji": "👍", "count": 2, "actor_ids": ["01J...ADA", "01J...BOB"]},
  {"emoji": "🎉", "count": 1, "actor_ids": ["01J...ADA"]}
]
```

`actor_ids` lists who reacted, earliest first; the caller reacted when its own actor ID is among them.
Deleting a comment removes its reactions.

`PATCH /comments/{id}` is allowed only to the comment's author, since the comment stays attributed to
them. `DELETE /comments/{id}` is allowed to the author and to a tenant admin whose token is not pinned to a
project. Anyone else is `forbidden`.

### Stars

`PUT /tasks/{ref}/star` stars a task for the caller and `DELETE /tasks/{ref}/star` clears it. Both answer
`204` whether or not anything changed, and only a call that changed something writes an audit entry and
emits `task.starred` or `task.unstarred`. A star belongs to the actor that set it: a task read carries
`"starred": true` when the caller starred it and omits the field otherwise, and `starred=true|false`
narrows a task listing by the caller's own stars.

A task listing puts the caller's starred tasks first, then the rest, each group in the requested sort and
direction. The grouping is part of the keyset, so the `next_cursor` that ends inside the starred group
continues into the unstarred one without skipping or repeating a row. A task starred or unstarred while
somebody pages moves between the groups, like a task whose priority changed under a priority sort: the cursor
stays valid and the moved task may be seen twice or not at all. A cursor issued before stars existed resumes
among the unstarred tasks.

Projects take a star the same way. `PUT /projects/{ref}/star` stars a project for the caller and
`DELETE /projects/{ref}/star` clears it, both answering `204`; `GET /me/starred-projects` lists the
caller's starred projects in the order their lanes are drawn. A project read carries `"starred": true`
for the caller who starred it and omits the field otherwise. A project star is the `starred` flag of the
caller's `lanes` group preference for that project (see `/views/lanes/groups`), so a change writes the
same `view.group.set` audit entry and `view.arranged` event a lane star does.

### Snoozing

`PUT /tasks/{ref}/snooze` with `{"until": "2026-12-01T09:00:00Z"}` hides a task from every default
listing, for everybody, until that instant, and answers the task with `snoozed_until` and
`snoozed_by_actor_id`. The time must be in the future (`invalid` otherwise) and is kept to the second.
Snoozing a snoozed task moves its wake time. `DELETE /tasks/{ref}/snooze` brings it back and answers the
task; on a task that is not snoozed it changes nothing and writes nothing. Each change writes an audit
entry naming the caller and emits `task.snoozed` or `task.unsnoozed`.

A task is snoozed while `snoozed_until` is after the present, judged on every read, so it comes back on
time with nothing running. `snoozed=true` lists only snoozed tasks, `snoozed=false` only the others (the
default made explicit), and `snoozed=any` both. Reading one task by reference always works.

`POST /snoozes/wake`, with an optional `{"limit": N}`, clears snoozes whose time has passed and answers
`{"woken": N}`, emitting `task.woke` for each. The server's sweep loop does this every sweep interval.

A snoozed task is not claimable: `/claims/next` skips it, and `POST /tasks/{ref}/claim` answers
`precondition` with the wake time in `details.snoozed_until` until it wakes or is unsnoozed.

### Claiming, starting and finishing

`{"start": true}` on `POST /claims/next` or `POST /tasks/{ref}/claim` also moves the task, in the claim's
transaction, to the first in-progress state its workflow allows from where it is; `"start_status"` names the
state and implies `start`. The answer carries `started_from` when the task moved. A refused move refuses the
claim, so nothing is held. `POST /tasks/{ref}/transition` into a terminal state with the caller's own
`lease_token` releases the lease in the same write. `"dry_run": true` on `/transition` and `/route` makes every
check the move makes and writes nothing, answering the task as the move would leave it. See
[agents.md](agents.md#claiming-and-starting-in-one-call).

### Arranging views

Each actor keeps their own arrangement of the groups a view draws: the columns of a board and the lanes of the task
screen. A view is `board` (the task screen grouped by status, groups are state keys), `lanes` (the task screen grouped
by project, groups are project keys), `lanes:assignee`, `lanes:priority`, `lanes:tag` and `lanes:due` (the lanes
grouped by person, priority, tag or deadline; groups are handles, priority names from `highest` to `lowest`, tags of
the tenant or deadline buckets, and `-` is the Unassigned or No tag lane), `mine` (My work, grouped by deadline:
`overdue`, `today`, `week`, `later` and `none`) or `project:KEY` (one project's board, groups are the states of its
workflow). Anything else is `invalid`, and so is a group the view cannot hold.

| Route | Does |
| --- | --- |
| `GET /views/{view}/groups` | The caller's preferences on the view, one per group they touched |
| `PATCH /views/{view}/groups/{group}` | Sets any of `hidden`, `collapsed` and `starred`; answers the preference |
| `PUT /views/{view}/order` | Takes `{"groups": [...]}` and puts them first in that order, positions from 1 |
| `DELETE /views/{view}/groups` | Forgets the whole view, or only `?group=KEY`; answers `204 No Content` |

```json
{"view": "board", "group": "done", "hidden": true, "collapsed": false, "starred": false}
```

A preference changes nothing anybody else sees, and needs only `task:read`; a token pinned to one project
cannot arrange, because a view spans projects. A change writes an audit entry and emits `view.arranged`
carrying `view` and `groups`; one that changes nothing writes neither. A project renamed to a new key keeps
its arrangement.

### Saved filters

A saved filter is a named filter expression with the view (`list`, `board` or `lanes`, or empty for the
reader's own) and the sort the task screen opens it with. It belongs to the actor who saved it; one saved
with `"shared": true` is listed for everybody in the tenant, and only its owner or an actor with
`tenant:admin` may change or delete it. Another reader's private filter is `not_found`, never `forbidden`.
A filter is addressed by its id or by its name: the caller's own name first, then a shared one.

| Route | Does |
| --- | --- |
| `GET /filters` | The caller's own filters in their order, then the shared ones by name |
| `POST /filters` | Saves `{"name", "query", "view", "sort", "shared"}`; answers `201` with the filter |
| `GET /filters/{filter}` | One filter, by id or name |
| `PATCH /filters/{filter}` | Changes any of `name`, `query`, `view`, `sort` and `shared` |
| `PUT /filters/order` | Takes `{"filters": [...]}`, the caller's own, and puts them first in that order |
| `DELETE /filters/{filter}` | Removes it; answers `204 No Content` |

```json
{"id": "01J...", "name": "My overdue", "query": "assignee:me due:overdue", "view": "list", "sort": "due_at",
 "shared": false, "owner_id": "01H...", "position": 1, "mine": true, "editable": true}
```

`mine` and `editable` are answered for the caller. The expression is checked by the filter parser when it is
saved, so an unreadable one is `invalid`; the names it holds (projects, states, handles) are resolved when it
is used, like any filter. Names are unique per owner without regard to case, and a taken one is `conflict`.
Each change writes an audit entry and emits `filter.saved`, `filter.updated` or `filter.deleted` carrying the
`name` and `shared`; one that changes nothing writes neither. Saved filters need only `task:read`, and a token
pinned to one project cannot keep them, because a filter spans projects.

In any filter, `me` in `assignee:`, `creator:` or `claimed-by:` (and the `assignee` query parameter) names the
caller, so `assignee:me` lists what is assigned to whoever asks.

### Inbox

Each actor has an inbox. An item is written in the same transaction as the change that caused it when
somebody mentions the actor as `@handle` in a comment or a task description (`mention`), assigns them a
task (`assigned`), comments on a task they are assigned to or starred (`comment`), or moves a task
assigned to them (`status`). Nobody receives an item for their own change, one change gives one
recipient at most one item per task (the strongest reason in that order wins), and a kind the recipient
muted creates nothing. Editing a comment or a description mentions only handles the earlier text did not.

| Route | Does |
| --- | --- |
| `GET /inbox` | The caller's items, newest first; `?unread=true` for unread only, `?kind=` (repeatable: `mention`, `assigned`, `status`, `comment`) for some kinds only, `limit` and `cursor` as every listing |
| `GET /inbox/count` | `{"unread": N}` |
| `PUT /inbox/{id}/read` | Marks one item read and answers it |
| `DELETE /inbox/{id}/read` | Marks one item unread and answers it |
| `POST /inbox/read-all` | Marks every item read; answers `{"marked": N}` |
| `GET /inbox/prefs` | `{"muted": [...]}`, the kinds that create no item for the caller |
| `PUT /inbox/prefs` | Replaces the muted kinds; an unknown kind is `invalid` |

```json
{"id": "01J...", "kind": "status", "task_id": "01J...", "task_ref": "infra-42", "task_title": "Cut over",
 "actor_id": "01J...", "actor_handle": "ada", "from_status": "todo", "to_status": "doing",
 "created_at": "2026-11-01T09:30:00Z"}
```

Every route works on the caller's own items: another actor's identifier is `not_found`. They need
`task:read`, and a token pinned to one project cannot use them, because an inbox spans projects. Marking
and muting write an audit entry and emit `inbox.updated`; one that changes nothing writes neither. A
change that creates items emits one `inbox.updated` whose payload `recipients` lists the actor
identifiers that received one, which is what the web sidebar's badge listens for.

### Date format and timezone

Every timestamp in a response is RFC 3339 in UTC, whatever anybody chose. These routes hold how dates are
shown to a person in the browser, the terminal interface and the command line's tables, at three levels:
the deployment (`output.time_format`, `output.timezone`), the tenant (`time_format` and `timezone` on
`PATCH /tenants/REF`, admin only) and the person. Each level left empty inherits the one below it, and
the format and the zone resolve separately.

| Route | Does |
| --- | --- |
| `GET /me/time` | Every level, the values in force and where each came from (`global`, `tenant` or `user`) |
| `PATCH /me/time` | Sets the caller's own `time_format` and `timezone`; `""` inherits, an absent field is left |

```json
{"global": {"time_format": "iso", "timezone": "local"}, "tenant": {"time_format": "dotted"},
 "user": {"timezone": "Asia/Tokyo"}, "effective": {"time_format": "dotted", "timezone": "Asia/Tokyo"},
 "format_source": "tenant", "timezone_source": "user", "personal": true}
```

An agent has no preference of its own: `PATCH` is `invalid` for it, and `GET` reports `personal: false`
with the tenant's values in force. A format outside `iso`, `rfc3339`, `short`, `long`, `dotted`,
`dayfirst`, `us` and `relative`, a zone the server cannot load, or `local` is `invalid`. A change writes
an audit entry and emits `user.updated`.

### Notification channels

A person can deliver their own inbox items to endpoints of their own: a Slack incoming webhook, a Discord
webhook, an ntfy topic URL, or any URL taking signed JSON. These are not the tenant's webhooks: a channel
belongs to the actor who added it and receives only that actor's items, of the kinds it lists, and nothing
of a kind they muted. Each item queues a delivery in the transaction that writes it, and the webhook
dispatcher drains the queue beside its own, with the same claim, retry schedule, network guard and
`X-Tix-Signature` (the event header is `inbox.item`, or `inbox.test` for a test).

| Route | Does |
| --- | --- |
| `GET /channels` | The caller's channels, without their secrets |
| `POST /channels` | Takes `name`, `url`, `format` (`generic`, `slack`, `discord`, `ntfy`), `kinds` (default all) and `active`; answers `201` with the channel and its `secret`, which no later read returns |
| `PATCH /channels/{id}` | Changes any of those fields |
| `DELETE /channels/{id}` | Removes the channel and its deliveries; `204` |
| `POST /channels/{id}/test` | Queues a test message and answers the delivery, attempted already when the server drains inline |
| `GET /channels/{id}/deliveries` | The channel's deliveries, newest first, keyset paged |
| `POST /channel-deliveries/{id}/redeliver` | Queues another attempt; `204` |

Every message says who did what to which task, links the task when the tenant has a domain
(`https://DOMAIN/tasks/REF`), and quotes the comment or description when there is one. Signed JSON
carries `type`, `message`, `task_ref`, `task_title`, `url`, `excerpt` and the `item`. Discord messages
disable mentions, so a comment quoting `@everyone` pings nobody. Another actor's channel or delivery is
`not_found`. The audit log keeps a channel's URL cut to its scheme and host, because a Slack or Discord
webhook URL is itself the credential.

### Copying a task

`POST /tasks/{ref}/copy` makes a new task out of an existing one and answers `201` with the copy. Every field
of the body is optional, and an empty body copies the task into its own project:

```json
{
  "project_ref": "web",
  "title": "rotate keys again",
  "keep_status": true,
  "with_comments": true,
  "with_subtasks": true,
  "with_dependencies": true,
  "link": true
}
```

The copy gets a fresh reference in the target project and carries the title (or `title`), description,
priority, tags, assignee, due date, repeat rule, lease and the custom fields the target defines and accepts. It starts
in the target workflow's initial state, or in the same-named state with `keep_status` when the target has one.
`with_comments` copies the comments as new ones by the caller that name the original author and time,
`with_subtasks` the live subtree, `with_dependencies` the edges (pointed at the copies when both ends were
copied), and `link` records the original as `copied_from_id` on each copy. Stars, claims, history and artifacts
never travel. The whole copy is one transaction: each new task writes a `task.copy` audit entry and emits
`task.created` with `copied_from` in its payload. An unknown project is `404`, a required field the target
lacks `400`, and a project outside the one a token is pinned to reads as unknown, `404`.

### Moving a task

`POST /tasks/{ref}/move` moves a task into another project and answers `200` with what happened:

```json
{"project_ref": "web"}
```

```json
{
  "task": {"id": "01J...", "ref": "web-12", "status": "todo", "...": "..."},
  "from_ref": "infra-4",
  "from_project": "infra",
  "project": "web",
  "from_status": "triage",
  "status_kept": false,
  "dropped_fields": ["severity"]
}
```

The task keeps its `id`, comments, artifacts, history, dependencies, tags, assignee, claim and stars, and takes
the next number in the target project. The old reference keeps resolving: `GET /tasks/infra-4` answers the task
under its new reference, and so does every other route that takes a `{ref}`. A project never reissues a number,
so an old reference cannot reach another task later.

The status is kept when the target workflow has a state of the same key (`status_kept: true`), else the task
starts in the target's initial state. Custom fields the target defines and accepts keep their value; the others
are left behind and listed in `dropped_fields`, and the target's defaults fill in as on a create. Tags scoped
to the old project are recreated in the target. Subtasks stay where they are and keep their parent.

The caller needs to be able to edit the task and to create tasks in the target. A task claimed by somebody
else is `409` until the claim is released or expires; the caller's own claim moves with the task. The move
writes one `task.move` audit entry with `from_ref`, `ref`, `from_project`, `project`, `from_status` and
`status`, and emits `task.updated` in both projects so open boards on either side refresh. Moving to the
task's own project or a missing `project_ref` is `400`, an unknown project `404`, an archived one `422`.

### Bulk actions

`POST /tasks/bulk` applies one action to up to 500 tasks in one request and answers `200` with an outcome per
distinct reference, in the order given, also when some were refused:

```json
{"action": "move", "refs": ["infra-1", "infra-2", "web-7"], "to": "done"}
```

```json
{
  "action": "move",
  "applied": 2,
  "refused": 1,
  "outcomes": [
    {"ref": "infra-1", "applied": true},
    {"ref": "infra-2", "applied": true},
    {"ref": "web-7", "applied": false, "code": "precondition", "error": "no route leads from \"cancelled\" to \"done\""}
  ]
}
```

| `action` | Argument | Same as |
| --- | --- | --- |
| `move` | `to` | `POST /tasks/{ref}/route`, along the shortest route of each task's workflow |
| `priority` | `priority` (1 to 5) | `PATCH /tasks/{ref}` |
| `tag_add`, `tag_remove` | `tag` | `POST /tasks/{ref}/tags`, `DELETE /tasks/{ref}/tags/{name}` |
| `assign` | `assignee_actor_id`, a handle or id; empty clears | `PATCH /tasks/{ref}` |
| `star`, `unstar` | none | `PUT`, `DELETE /tasks/{ref}/star` |
| `copy` | `project_ref` | `POST /tasks/{ref}/copy` with `link` |
| `move_project` | `project_ref` | `POST /tasks/{ref}/move` |
| `delete` | `cascade` (optional) | `DELETE /tasks/{ref}`, soft unless the [trash](#trash) is off |
| `restore` | none | `POST /tasks/{ref}/restore` |

Each task is changed through the single-task operation in its own transaction, with its own audit entry and
event, so a refused task never holds back or undoes another; a copy's outcome names the new task in
`copy_ref`, and a `move_project` outcome the task's new reference in `moved_ref`. A reference named twice
is acted on once. An unknown action, no references, more than 500, or a
missing argument is `400` before any task changes, and a caller without the scope the action needs (for
example `task:delete` for a bulk delete) gets one `403` for the request.

### Housekeeping

Housekeeping moves finished tasks to the trash and empties the trash after a number of days. It is set per
tenant and overridden per project, everything off by default, and `tix serve` applies it on the retention
pruner's tick. All three routes need `tenant:admin`.

`GET /housekeeping` answers the tenant's rules, and with `?project=KEY` also the project's override and
the rules in effect there, with how many tasks each rule would act on now. In a policy, `null` is inherit
on a project and off on the tenant, `0` is off, and a number is days:

```json
{"tenant":{"done":30,"cancelled":null,"trash":90},"project":"OPS",
 "override":{"project_id":"01J...","done":0,"cancelled":null,"trash":null},
 "effective":{"project_id":"01J...","done":0,"cancelled":0,"trash":90},
 "paused":false,"pending":{"done":0,"cancelled":0,"trash":4}}
```

`PUT /housekeeping` changes one level and answers the same shape. Each of `done`, `cancelled` and `trash`
takes `"off"`, a number of days (`"30"` or `"30d"`), or with `project` set `"inherit"`; a rule left out
keeps its value:

```json
{"project":"OPS","done":"off","trash":"inherit"}
```

Turning on `done` or `cancelled` while the [trash](#trash) is off is refused with `422` and
`details.reason` `trash_off`, because the tasks would be deleted for good; with the trash turned off later,
every rule pauses and `paused` is `true`.

`POST /housekeeping/run` applies the rules once, at most `limit` tasks per rule (200 by default), or with
`dry_run` only counts; `project` narrows it to one project. It answers
`{"dry_run":false,"paused":false,"done":3,"cancelled":0,"trash":1}`. Every task moved or purged gets its own
`task.delete` audit entry and `task.deleted` event, with `cleanup` and `after_days` in the payload.

### Trash

A deleted task goes to the tenant's trash, where `POST /tasks/{ref}/restore` brings it back and
`GET /tasks?trashed=true` lists it. A tenant admin can turn the trash off with `PATCH /tenants/{ref}` and
`{"trash_off": true}`, and back on with `false`; the tenant record reports it as `trash_off`. `GET /trash`
answers any reader with what the tenant does now:

```json
{"enabled": false, "held": 3}
```

With the trash off, `DELETE /tasks/{ref}` and a bulk `delete` remove the task permanently whatever `hard`
says, and both restoring and listing with `trashed=true` are refused with `422`:

```json
{"error":{"code":"precondition_failed","message":"trash is turned off for this tenant, so nothing can be restored from it; a tenant admin can turn it back on","details":{"reason":"trash_off"}}}
```

Turning the trash off deletes nothing. The tasks already in it stay there, out of reach, and `held` counts
them; turning it back on makes them listable and restorable again. Changing the setting writes one
`tenant.update` audit entry and one `tenant.updated` event, in the same transaction as the change.

### CSV

`GET /tasks?format=csv`, or the same listing with `Accept: text/csv`, answers the page as `text/csv` with a
header row and the columns `ref, project, title, status, priority, assignee, tags, due, created, updated`.
Cells are quoted by RFC 4180, tags are space separated, times are RFC 3339 in UTC and the assignee is a handle
where it resolves. A cell starting with `=`, `+`, `-`, `@`, a tab or a carriage return is prefixed with `'` so a
spreadsheet reads it as text. There is no envelope, so the next page's cursor is in the `X-Tix-Next-Cursor`
response header:

```sh
curl -H "Authorization: Bearer $TIX_TOKEN" 'http://127.0.0.1:8080/api/v1/tasks?format=csv&status=todo'
```

### Lease length

`lease` on a task, and `lease_default` and `lease_max` on a project, set how long claims hold; `PATCH` either with
a duration such as `"4h"`, or `"0s"` to inherit again. `POST /tasks` takes `lease` too, so a task can be created
with its own length; one above the ceiling is `400` and nothing is created. `GET /tasks/{ref}/lease` answers with
the lease a claim naming no `ttl` would be granted now and the level that decided it:

```json
{"ttl":"4h0m0s","source":"task","max":"8h0m0s","max_source":"project"}
```

A claim, a queue claim and a renewal carry the same object as `lease`. The order is in
[agents.md](agents.md#how-long-a-lease-lasts). A length above the ceiling is refused with `invalid`, a project
maximum above the tenant's likewise.

### Task templates

A template is a named shape of a task kept apart from tasks: it never appears in a task listing, a claim, the
statistics or a snapshot. `{ref}` is the template's name, matched in any case, or its identifier.

| Route | Does |
| --- | --- |
| `GET /templates` | The templates the caller can read, by name; `?project=KEY` keeps that project's and the tenant-wide ones |
| `POST /templates` | Saves a task as a template; answers `201` with it |
| `GET /templates/{ref}` | One template, its task shape and subtasks included |
| `PATCH /templates/{ref}` | Renames, rescopes or edits it; answers the template |
| `DELETE /templates/{ref}` | Deletes it, leaving tasks made from it alone; answers `204 No Content` |
| `POST /templates/{ref}/use` | Creates a task, with the template's subtasks; answers `201` with the new task |

Saving takes the task and a name, and optionally makes the template tenant-wide, keeps the live subtasks at any
depth and gives it a due offset:

{"name": "release", "task_ref": "infra-4", "tenant_wide": false, "with_subtasks": true, "due_in": "3d"}

The template keeps the title, description, priority, tags, custom fields and repeat rule. A `PATCH` takes any of
`name`, `project_ref` (the empty string makes it tenant-wide), `due_in`, `title`, `body`, `priority`, `tags`,
`custom_fields` (a `null` value removes a field) and `recurrence`. Using one takes an optional `project_ref`
(required in practice for a tenant-wide template in a tenant with several projects), `title` and `due_in` (`"0s"`
for no due date, absent for the template's own offset):

{"project_ref": "web", "title": "Release {N}", "due_in": "72h"}

Titles may carry placeholders, matched in any case: `{DATE}` is today's date as YYYY-MM-DD in UTC, `{N}` the use
number and `{PROJECT}` the target project's key. Other braced words stay as written. A use goes through the same
code as [copying a task](#copying-a-task): the tasks start in the project's initial state, keep the custom fields
it defines with its defaults applied, write a `task.template` audit entry and emit `task.created` with the
template's name in its payload. Saving, editing and deleting write `template.save`, `template.update` and
`template.delete` and emit `template.updated`.

A name taken by another template in any case is `409`. A project template needs `task:write` on its project to
change; a tenant-wide one needs `task:write` and a token that is not pinned to a project, so a pinned token sees
and uses its own project's templates and the tenant-wide ones and cannot change the latter (`403`).

### NDJSON

Send `Accept: application/x-ndjson` and the list streams one object per line with no envelope:

```sh
curl -H "Authorization: Bearer $TIX_TOKEN" -H 'Accept: application/x-ndjson' \
  'http://127.0.0.1:8080/api/v1/tasks?limit=500'
```

### Filtering tasks

Query parameters narrow `/tasks`: project, status, tag, assignee, claimed, blocked and starred state, free
text, and `recurring=true` or `recurring=false` for tasks that do or do not carry a repeat rule (`is:recurring` in
the filter expression). `checklist` and `checklist_open` take `true` or `false` the same way (`has:checklist`
and `checklist:open`).

Soft-deleted tasks are left out unless asked for. `include_deleted=true` adds them to the listing
(`is:deleted`), `trashed=true` lists only them (`is:trashed`), and `trashed=false` lists only live tasks
whatever `include_deleted` says (`-is:trashed`).
Snoozed tasks are left out unless `snoozed=true` (only them) or `snoozed=any`
(beside the rest) asks for them.

Custom field values are filtered with a `field.` prefixed parameter, one per field:

```sh
curl -H "Authorization: Bearer $TIX_TOKEN" 'http://127.0.0.1:8080/api/v1/tasks?field.severity=high'
```

A custom field predicate is always permitted. It reads each candidate row, so pair it with a project, status or
tag predicate; see [workflows.md](workflows.md#what-a-custom-field-filter-costs).

## Errors

One envelope everywhere:

```json
{"error":{"code":"not_found","message":"task \"default-999\""}}
```

| Code | Status |
| --- | --- |
| `invalid` | 400 |
| `unauthenticated` | 401 |
| `forbidden` | 403 |
| `not_found` | 404 |
| `no_task_available` | 404 |
| `conflict`, `lease_expired` | 409 |
| `precondition_failed` | 422 |
| `internal` | 500 |

An empty claim queue is a `no_task_available` error rather than an empty success, matching the CLI's exit 3.

Every response carries `X-Request-Id`, which also appears in the server log line for that request. A request
whose client disconnected before the answer is logged with status `499` and gets no response; see
[Logs](deployment.md#logs).

Request bodies must be `application/json` (`415` otherwise) and are capped at 1 MiB by default (`413` beyond it,
adjustable with `--max-body-bytes`). A project task import is the exception: it takes a file, and is capped by
`server.max_import_bytes` instead, 32 MiB by default. Each request has a 30 second timeout by default
(`--request-timeout`).

## Retrying safely

A client that may send a write twice, such as an app replaying the writes it queued while offline, sends an
`Idempotency-Key` header with it. Any authenticated `POST`, `PUT`, `PATCH` or `DELETE` under `/api/v1` takes one;
reads and the routes that run without a credential ignore it. The key is any string of 1 to 200 printable ASCII
characters the client chooses, a UUID per logical write being the usual choice. Without the header nothing
changes.

```sh
curl -X POST https://tix.example.com/api/v1/tasks \
  -H "Authorization: Bearer $TIX_TOKEN" -H "Content-Type: application/json" \
  -H "Idempotency-Key: 6f1c2a0e-6c55-4c3e-9a51-3d1f0b7f2a10" \
  -d '{"project_ref":"infra","title":"Rotate the certificate"}'
```

A key belongs to the tenant and the actor the credential resolves to, so two actors, or two tenants, never see
each other's keys. A kept answer replays only to the token or session that sent the request; another credential
of the same actor sending the same key gets `422` as a different request. The server compares a SHA-256 of the
method, the path with its query, and the body; headers are not part of it.

| The key was | Answer |
| --- | --- |
| Not seen before | The request runs, and its answer is kept |
| Kept, same request | The kept status, content type and body, with `Idempotent-Replayed: true`; nothing runs |
| Kept, different request | `422`, code `invalid`: "idempotency key reused with a different request" |
| Sent with a request still running | `409`, code `conflict`, with `Retry-After` in seconds |
| Applied, but its answer was lost | `409`, code `conflict`, without `Retry-After`; read the resource to see the outcome |
| Malformed, or sent twice | `400`, code `invalid`, before anything runs |

What is kept: an answer to a request that committed a write is kept whatever its status, a `5xx` included,
because running it again would apply the change twice. A request that committed nothing keeps a `2xx` answer and
releases the key on anything else, so a validation error, a conflict or a server error can be retried with the
same key once the cause is fixed. An answer over 1 MiB is not kept, and neither is one carrying a secret the
server minted (a token, app password, invite link, calendar feed, webhook or channel secret, second-factor seed,
recovery codes or a session): its repeat is answered as applied with its answer lost, so the secret is never
stored and is shown once.

The write and the record that the request ran commit in one transaction, so a crash between the write and the
answer never lets a retry apply the change twice; that is the "applied, but its answer was lost" row. A request that
died before committing anything holds its key for twice the request timeout, then a retry runs it.

Keys are kept for `retention.idempotency_keys`, 24 hours by default (see
[configuration](configuration.md#retention)). The retention pruner deletes them once they expire, and `tix prune`
reports how many as `idempotency_keys`.

The `422` for a reused key is a deliberate exception to the table above: `invalid` is otherwise `400`, and the
different status lets a client tell a malformed key from one that belongs to another request without reading the
message. The CLI does not retry requests, so it sends no key, and `tix mcp` does not offer the header as a tool
argument.

## The event stream

`GET /api/v1/events` upgrades to a WebSocket. The caller must hold `event:subscribe`; anything else is rejected
before the upgrade.

`event:subscribe` covers ordinary work: tasks, comments, artifacts, dependencies, labels, projects,
workflows and fields. It does not, on its own, deliver events about users, memberships, sessions, API
tokens, SSH keys, tenants, domains, connections, webhook endpoints or sync sources. Those carry details
you would be refused over REST with the same credential, such as a user's email address, the scope list of
a token, or a webhook's destination, so each one also requires the scope that reads it: `user:admin`,
`token:admin`, `tenant:admin`, `webhook:admin` or `sync:admin`. A credential holding `*`, or a role that
grants these, sees everything as before.

Client messages: `subscribe`, `unsubscribe`, `ping`.
Server messages: `subscribed`, `event`, `pong`, `error`.

### Subscribing

```json
{"type":"subscribe","id":"s1","filter":{"types":["task.*"],"project_ids":["01M3..."]}}
```

The server acknowledges:

```json
{"type":"subscribed","id":"s1"}
```

`id` is chosen by the client and identifies the subscription on that connection. Several subscriptions can share
one connection. `{"type":"unsubscribe","id":"s1"}` ends one.

Event types are matched as glob patterns, so `task.*` selects every task event. The vocabulary is closed:
`task.created`, `task.updated`, `task.transitioned`, `task.claimed`, `task.released`, `task.lease_expired`,
`task.reclaimed`, `task.deleted`, `task.starred`, `task.unstarred`, `task.snoozed`, `task.unsnoozed`,
`task.woke`, `comment.added`, `comment.reacted`, `comment.unreacted`, `artifact.added`,
`dependency.added`, `tag.added`, `project.created`, `project.updated`, `workflow.updated`, `field.updated`,
`webhook.delivered`, `import.completed`, `view.arranged`, `filter.saved`, `filter.updated`, `filter.deleted`,
`inbox.updated`, `template.updated`, `webhook.ping`, `project.access_changed`. A type outside it is an error
rather than a filter that silently matches nothing.

A project-scoped token has its subscription narrowed to that project automatically, and naming a different
project is `forbidden`.
Its events also leave out the payload fields that name a task in another project: `depends_on` on
`dependency.added` and on the `task.updated` of a removed dependency, `ref` and `project` on the `task.updated`
of a task moved away, and `copied_from` on a copy and its copied comments. The event still arrives. The poll and
`tix watch` do the same.

`{"type":"ping","id":"p1"}` gets `{"type":"pong","id":"p1"}`. The server also sends WebSocket-level pings every
30 seconds and closes a connection that does not answer within 10.

The credential the stream was opened with is checked again on every ping, and before an event whenever the last
check is more than a second old. A revoked token, an ended session or a changed role closes the stream with a
policy-violation close and an `unauthenticated` error; no event is written to it after that check.
A change to who may see a project ([tenancy.md](tenancy.md#project-access)) closes the same way, before the
next event, every stream in the tenant whose reach it changed; reconnecting resumes from the cursor under the
new reach. A project hidden from the caller is left out of every subscription and poll.

### Events

```json
{"type":"event","id":"s2","event":{
  "seq":5,
  "id":"01M30B3Y2HVAB2RZRTEWF0HASV",
  "tenant_id":"01M30B3Y1QN9WXZH9YK9VJYMFM",
  "type":"task.claimed",
  "project_id":"01M30B3Y1RBSS6JAHPY850QMB6",
  "subject_type":"task",
  "subject_id":"01M30B3Y1TVT299QJPV8W8MM4X",
  "actor_id":"01M30B3Y1SNEPGNQJ489NMR8TT",
  "payload":{"claimed_by":"01M30B3Y1SNEPGNQJ489NMR8TT","lease_expires_at":"2026-09-20T21:51:24.047605506Z"},
  "via":{"kind":"mcp","token_id":"01M30B6JZ96FN5R8765P6FG35Z","token_name":"ci"},
  "occurred_at":"2026-09-20T21:21:24.047605506Z"}}
```

`via` is the access channel: its kind, the token's ID and name, and for background work the job. An event
never carries the client address, user agent, session or SSH key; those are in the audit log.

`seq` is a per-tenant monotonic sequence number. It is the cursor.

### Resuming with since_seq

Every mutation writes its event in the same transaction as the data, so the log has no gaps. A client that
records the highest `seq` it processed can reconnect and pick up exactly there:

```json
{"type":"subscribe","id":"s2","since_seq":1}
```

```json
{"type":"subscribed","id":"s2","since_seq":1}
{"type":"event","id":"s2","event":{"seq":2, ...}}
{"type":"event","id":"s2","event":{"seq":3, ...}}
```

`since_seq` is exclusive: delivery starts at `since_seq + 1`. The server replays the durable log from that point
and then switches to live delivery with no window where an event could fall between the two. `since_seq` may be
omitted or `0` for live-only delivery.

Retention eventually drops old events (`retention.events`, 720h by default). A cursor older than the oldest
retained event is refused rather than silently skipped:

```json
{"type":"error","id":"s2","error":{"code":"invalid",
  "message":"cursor 12 is no longer available; the oldest retained event is 4000"}}
```

A client that sees this has provably missed events and should resynchronize by listing instead of
resuming.

### A minimal subscriber

```python
import asyncio, json, websockets

async def main(token, cursor=0):
    async with websockets.connect(
        "ws://127.0.0.1:8080/api/v1/events",
        extra_headers={"Authorization": "Bearer " + token},
    ) as ws:
        await ws.send(json.dumps({"type": "subscribe", "id": "s1",
                                  "since_seq": cursor, "filter": {"types": ["task.created"]}}))
        async for raw in ws:
            msg = json.loads(raw)
            if msg["type"] == "event":
                cursor = msg["event"]["seq"]
                handle(msg["event"])

asyncio.run(main(os.environ["TIX_TOKEN"]))
```

Persist `cursor` alongside whatever the handler wrote, and a restart loses nothing.

## Following events over HTTP

For a client whose network breaks WebSockets (a proxy, a captive portal, some mobile carriers),
`GET /api/v1/events/poll` answers the same events from the same cursor over a plain request. A client can
fall back to it after a few failed WebSocket attempts and switch back later without missing anything.

```text
GET /api/v1/events/poll?since_seq=41&types=task.*,comment.added&project_ids=ID&limit=200&wait=25s
```

```json
{"events":[{"seq":42, ...},{"seq":44, ...}],"next_seq":47}
```

| Parameter | Meaning |
| --- | --- |
| `since_seq` | Exclusive cursor, as on the WebSocket. Absent or `0` starts at the newest event and returns only the cursor. |
| `types` | Event types, comma separated or repeated, with the WebSocket's vocabulary and `*` suffix. An unknown type is `invalid`. |
| `project_ids` | Project IDs, comma separated or repeated. |
| `limit` | At most this many events, default 200, at most 1000. |
| `wait` | When no event is available, hold the request this long for one: `25s`, or a number of seconds. Default `0`, at most `25s`, and shorter than the server's request timeout. |

The events are the objects the WebSocket sends under `event`, in `seq` order. Pass `next_seq` back as
`since_seq`. It is the last sequence number the server read for you, so it can be past the last event in
`events` when the filter or your credential left later events out, and it equals `since_seq` when nothing
followed it. Resuming from it never skips an event your filter would have matched.

A poll with `wait` that finds nothing returns as soon as a matching event commits, woken by the same commit
signal that drives the WebSocket, or after the wait with `"events":[]`. It answers at once when it has
events or when there is more to read than one request reads.

Everything else is the WebSocket's rule: `event:subscribe` and the extra scopes for administrative events,
a project-scoped token narrowed to its project and `forbidden` for naming another, and a cursor older than
retention refused with the same `invalid` error and message:

```json
{"error":{"code":"invalid","message":"cursor 12 is no longer available; the oldest retained event is 4000"}}
```

Switching transports is lossless both ways: subscribe with `since_seq` set to the last `next_seq`, or poll
with `since_seq` set to the last `seq` the WebSocket delivered. `tix events` runs one poll from the command
line, and `tix mcp` offers it without `wait`.

## Webhooks

For a receiver that cannot hold a connection open, register an endpoint instead:

```sh
tix webhook put https://ci.example.com/hooks/tix --event task.created --event task.transitioned --secret "$S"
tix webhook ls
tix webhook deliveries --endpoint 01J000... --status failed
tix webhook redeliver 01J000...
tix webhook ping 01J000...
```

Deliveries carry `X-Tix-Event`, `X-Tix-Delivery`, `X-Tix-Timestamp` and `X-Tix-Signature`, the last being
`sha256=` followed by the hex HMAC of the timestamp and body under the endpoint's secret. Verify it before
trusting a delivery.

A signing secret is stored write-only: no read of an endpoint ever returns it. When `auth.totp_key` is set,
the secret is sealed at rest under that key, bound to its endpoint, as personal channel secrets are; `tix serve`
seals any secret still stored in plaintext when it starts. Register one without a secret
and tix generates one, returned in the response to that registration alone, as `secret` beside the
endpoint's fields:

```json
{"id":"01J000...","tenant_id":"01J...","url":"https://ci.example.com/hooks/tix","event_types":["task.*"],"active":true,"created_at":"2026-11-08T09:00:00Z","secret":"k3j..."}
```

`secret` is absent when you supplied the secret or kept the existing one. There is no separate rotate:
`PUT /api/v1/webhooks` with the endpoint's `id` and a new `secret` replaces it. In the browser, `/admin/webhooks`
renders it once, in the same one-time secret region the token screen uses for a freshly minted token, and
never again. Supply your own and nothing is shown back to you, since you already hold it. Saving an existing
endpoint with the secret field blank keeps the secret it already has rather than rotating it.

`POST /api/v1/webhooks/ID/ping` (`tix webhook ping ID`, the Ping button on `/admin/webhooks`, `enter` on
an endpoint in the terminal's integrations view) sends one active endpoint a test delivery: a real
`webhook.ping` event, signed and sent by the same dispatcher as every other delivery, to that endpoint only
and whatever its event type filter. The answer is the delivery. When the process delivers inline it has been
attempted already, so `status` says `delivered`, or `pending` with `last_error` and `last_status_code` after a
failed first attempt; in the server mode it is `pending` until the server's next pass. It appears in the
delivery log and can be redelivered like any other. An inactive endpoint, or a process with delivery turned
off, is refused with `precondition_failed`.

Inbox items reach a person's own URL through their [notification channels](#notification-channels),
not through these endpoints, which are tenant configuration filtered by event type. One subscribed to
`inbox.updated` still receives every inbox change in the tenant with its `recipients`.

## Related

- [examples.md](examples.md) for a runnable client in curl, Python, TypeScript and Go
- [agents.md](agents.md) for claiming and leases
- [deployment.md](deployment.md) for TLS, proxies and the bind guard
- [scripting.md](scripting.md) for the CLI equivalents
- [scim.md](scim.md) for SCIM 2.0 provisioning under `/scim/v2`
- [caldav.md](caldav.md) for tasks over CalDAV under `/dav/`
