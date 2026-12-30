# Targets, credentials and the rest of the product

Read this when you need to point tix somewhere other than the default, mint a
credential for an agent, define a workflow, or move data in or out. None of it
is on the hot path.

## Targets and contexts

Everything resolves the same way whether it's a flag, an env var, or a
named context, so the same script works locally, in CI, and in a
container with no code change:

| Flag | Env var | |
| --- | --- | --- |
| `--db` | `TIX_DATABASE_DSN` | local sqlite path |
| `--server` | `TIX_SERVER_URL` | remote API |
| `--token` | `TIX_TOKEN` (or `TIX_SERVER_TOKEN`) | API token |
| `--tenant` | `TIX_TENANT` | tenant key |
| (none) | `TIX_PROJECT` | default project |
| `--ctx` | `TIX_CURRENT_CONTEXT` | named context (see `tix ctx --help`) |
| `-o` | `TIX_OUTPUT_FORMAT` | output format |

Precedence, highest first: flag > env var > `.env`/discovered context file >
config file > default. `--no-discovery` ignores the per-directory context
files, which is what you want when a script must not be steered by whatever
directory it happens to run in.

Ask "where am I writing?" before a first write rather than after:

```sh
tix whoami            # server URL or local database path, tenant, user, token
tix config show -v    # what resolved, and why
tix doctor            # whether the target is sound; fails when a check does
tix status            # whoami's lines, then what the installation holds
```

```console
$ tix whoami
target  server https://tix.example.com (context work)
tenant  default
user    ci-agent
token   yes, from context work
theme   default (#0f766e, dark #2dd4bf)
```

### Connecting to a server

One line, which the server's `/connect` page prints with its own URL:

```sh
tix ctx add work --server https://tix.example.com --token "$TOKEN" --use
tix whoami
```

The context stores the token, and every command run under it presents the
token; nothing has to be exported. (Up to 0.43.0 only some commands did, which
is why `TIX_TOKEN` looked necessary. It is still the flag layer and still
wins when set.) `tix ctx ls` shows whether each context has a token in its
`TOKEN` column. `tix login` exchanges a password for a browser session and
does not configure the command line; use an API token from `tix token create`
or the web interface's tokens screen.

### With nothing configured

A command with no server, no `--db`, no context and no `TIX_DATABASE_DSN`
used to create `$XDG_DATA_HOME/tix/tix.db` silently. Now:

- on a terminal it asks: create the local database, or connect to a server;
- anywhere else it exits `6` and names `tix ctx add ... --use` and `tix init`.

Any of these opts into the local database, and then nothing changes from
before: a database already at the default path, `target: local` in the
configuration file or `TIX_TARGET=local` (`tix init` writes it), `--db`,
`TIX_DATABASE_DSN`, or a context naming a database. While that default
database is in use, each command prints one line on standard error,
`using local database PATH (...)`, even with `-q`;
`TIX_CLI_TARGET_NOTICE=false` drops it.

`tix status` and `tix doctor` are different questions. Doctor asks whether
this installation is sound and fails when it is not. Status reports what
exists (version, schema, engine, attached servers, tenants, projects, tasks,
claims, **unswept expired leases**, pending and failed webhooks), and a server
on another machine being down does not make it fail. A server registers itself
when it starts and refreshes that registration while it runs, so a row nobody
is refreshing is a process that died; a graceful shutdown removes its own row.

```console
$ tix status
target  local database /tmp/scratch.db (from flag)
tenant  default
user    local (you), admin
token   none; this process opens the database directly

INSTALLATION
  version  0.15.1  store   local /tmp/scratch.db (from flag)
  schema   10      engine  sqlite

SERVERS (0 attached)
  none registered; nothing is serving this store right now

WORK
  1 tenant   4 projects  1 task
  0 claimed  0 leases expired and unswept
  webhooks: 0 pending, 0 failed
```

"none registered; nothing is serving this store right now" plus a nonzero
unswept count is the signal that no sweeper is running, which is the trap in
SKILL.md's crash-recovery section.

## Tokens and scopes

Give an agent a scoped token, not a user session:

```sh
tix token create ci-agent --scope task:read --scope task:claim \
  --scope task:transition --scope comment:write
```

The value prints once. `task:read`, `task:claim`, `task:transition`,
`comment:write` is normally all an agent needs; add `task:write` if it will
call `dep add` or `task add` (so, if it writes its own plan down, it needs
`task:write`), `artifact:write` if it records artifacts, `task:delete` to
remove tasks, `event:subscribe` for `tix watch`, and `task:reclaim` only for a
supervisor that takes leases away from dead workers. `task:reclaim` is not
implied by `task:claim`. `task:approve` is for a reviewer who signs off work on
an edge that names it, never for the agent doing that work. An unknown scope is `invalid`, exit `2`:

```console
$ tix token create x --scope nosuch
error: invalid: unknown scope "nosuch"
```

`*` does not carry `global:admin`, the scope for installation administration
(creating tenants, reaching another tenant's users). Never ask for it for an
agent. When a person asks you to create a tenant, they need a global admin's
token naming that scope; first admins come with it and their generated
passwords print once:

```sh
tix tenant create acme --name "Acme" --admin ada@example.com -o json
```

A tenant admin is refused with exit `5`. A key already in use is exit `4`, and
nothing is created. An admin email that already has an account becomes an admin
of the new tenant with its own password and second factor, so no password is
printed for it. An `--admin` with no `@` is the handle of an existing account;
it is refused (exit `2`) when no account or more than one holds it, and the
refusal names the matches. `tix global-admin accounts --handle NAME` shows who
holds a handle.

For an agent, mint one token per agent with `--require-claim`, and if you
want history to name the agent, `--actor` an agent actor of its own:

```sh
tix token create worker-1 --actor worker-1 --project infra --require-claim \
  --scope task:read --scope task:claim --scope task:transition --scope comment:write
```

Such a token changes a task (move, edit, tag, project move, delete) only
while its actor holds a live claim on it; anything else is exit `5`, with a
message naming `tix claim task REF --start`. Claiming, `task add`, comments
and reads are unaffected. `tix token rotate` keeps the setting.

`--project` on `token create` takes either the project's key or its id, same
as `-p`/`--project` everywhere else (`--project infra` works); an unknown key
or id is a clean `not_found`, exit `3`.

Two of your live tokens cannot share a name, since the name is what you pick
by when you revoke (another person's token may use it):

```console
$ tix token create ci-agent --scope task:read
error: conflict: a token named "ci-agent" already exists; revoke it or choose another name
```

That is exit `4`. Revoking frees the name.

To replace a token, rotate it: `tix token rotate NAME` issues a new one with
the same name, scopes, project, claim requirement and lifetime (counted from
now), prints it once,
and retires the old one. You may rotate the token you run on without
`token:admin`. `--grace 10m` (up to `24h`) keeps the old value working while you
swap, so nothing fails mid-run:

```sh
new=$(tix token rotate ci-agent --grace 10m -o json | jq -r .token)
tix ctx add work --server "$SERVER" --token "$new" --use
```

Save the printed value before the window closes; it is not shown again. A
token already rotated and still in its window is exit `4`: rotate its
replacement. Leave `--grace` off after a leak, so the old value stops at once.

`--expires` (default 90d) bounds the token: a duration such as `90d`, a date,
an RFC 3339 timestamp, or `never`. **A token you mint without saying anything
expires in ninety days.** That changed: omitting the flag used to mean "never",
so a script written against the old behaviour now produces a credential that
stops working, with `invalid_credentials` and exit `5` on the first call after
it lapses. `--expires never` is the only way to get a token that does not
expire, and the browser form proposes the same ninety days.

```sh
tix token create ci-agent --expires 2027-01-01 --scope task:read
tix token create ci-agent --expires never --scope task:read
```

Your own tokens need no `token:admin`: any person, a viewer included, may
create, list, rotate and revoke tokens acting as themselves, within their own
scopes. A member may also create an agent and run its tokens:

```sh
tix actor create ci-bot
tix token create ci --actor ci-bot --scope task:read --scope task:claim
```

The agent's tokens never do more than its owner may at the time they are
used. Only `token:admin` hands an agent to somebody else
(`tix actor transfer ci-bot --owner carol`), or back to the tenant's admins
with `--none`.

`user:admin` renames a person or an agent, keeping its identifier, so its
tasks, tokens and history follow it: `tix user rename OLD NEW` (or
`tix actor rename`). `@mentions` and saved filters keep the old text. If the
command line without a token refuses because a person holds `local`, that is
the command it names.

`token:admin` reaches the whole tenant's tokens, not only yours:
`tix token ls --actor carol` lists hers, and `tix token rm ID` revokes any of
them. Revoking a token that is not yours is recorded as `token.revoke_other`
in the audit trail, so it can be told apart from somebody rotating their own.

### Your own sessions

`tix account sessions` lists your browser and terminal sign-ins in this tenant
(identifier, created, expires, method, second factor, user agent, current);
`tix account sessions revoke ID` ends one. Only your own: another person's
identifier exits `3`. A token needs `account:read`, which `*` lacks (exit `5`);
the token `tix login --tenant` stores has it. Session tokens are never printed.

### Pairing the mobile app

`tix pair` shows a one-time code the tix mobile app scans: a QR code on
standard error where colour is on, the `tix://pair` link on standard output,
`-o json` for the whole pairing. With `--scope` (and `--actor`, `--project`,
`--name`, `--expires`, `--require-claim`, as `tix token create` takes them) it
gives the app a token and needs what minting that token needs. Without scopes
it signs the person in on the phone, which a context's API token cannot ask for
(exit `5`); run it over ssh, `ssh acme@host pair`, or use the browser's
settings. The code works once, for ten minutes. With no public address known it
exits `6`; pass `--public-url https://tix.example.com`. Do not pass a pairing
link or code to anyone but the person holding the phone.

### App passwords for calendar and reminders apps

`tix dav password create iPhone` issues an app password, a token carrying only
the `caldav` scope, that a person types into Apple Reminders, DAVx5 (tasks.org),
Thunderbird or Evolution with their sign-in email as the username. It prints
once. `--collections` picks `assigned` (the default), `projects` or `all`, and
`--expires` defaults to `never`; `--read-only` keeps that client from changing
tasks. `tix dav show` prints the address and
username, `tix dav password list` and `tix dav password revoke ID` manage them.
Any person who reads tasks may create one; an agent is refused, exit `5`.
`tix token create --scope caldav` is refused too. The password works only under
`/dav/` and is refused on the API, so it is never a token for `tix ctx add`.
A client can tick off, edit, add and cancel tasks as its owner, within their
current role; deleting a reminder cancels the task and never trashes it, and
the change is recorded on the `caldav` channel (`tix audit ls --via caldav`).
The project's `docs/caldav.md` owns the details.

### The second factor policy

`tix tenant edit KEY --mfa-policy required --mfa-grace 7d` makes a second
factor compulsory in that tenant on every surface; `--mfa-policy off` lifts it.
Once the grace is over, a person with no factor, and every token minted for
them, is refused everything but enrolment with exit `5`, reason
`second_factor_enrollment_required` (HTTP 403). Tokens of actors with no
account behind them, agents and the machine-local actor, are exempt. Turning
the policy on is refused, exit `6`, while you hold no factor yourself, so enrol
first (`tix user totp enrol`, on a terminal). `tix user ls --without-2fa` lists
who still has to enrol; `tix user ls` shows a 2FA column (`--include-removed`
adds people removed from the tenant). The older per-surface switches
`--require-totp-web`, `--require-totp-cli` and `--require-totp-ssh` only ask
for a code at sign-in on that surface; they gate no token and no live session. `tix whoami -o json`
carries `second_factor_due` while you owe one, and `tix login` warns with the
deadline during the grace and, without a terminal, exits `5` naming
`/settings/totp`.

```sh
tix user ls --without-2fa
tix tenant edit acme --mfa-policy required --mfa-grace 7d
```

### Single sign-on

A tenant admin (scope `sso:admin`) adds sign-in providers per tenant: OIDC
(`--kind oidc --issuer URL`), GitHub (`--kind oauth_github`) or SAML
(`--kind saml --idp-metadata-url URL`, or `--idp-metadata-file FILE`). The
secret is read from standard input and never printed again; SAML has none. `--auto-create` makes an
account for a verified email nobody holds, and `--trust-mfa` skips the
tenant's second factor when the ID token says one was passed; both are off
by default. Register
`PUBLIC_URL/login/sso/callback` with an OIDC or GitHub provider. A SAML IdP
takes `PUBLIC_URL/login/sso/saml/KEY/acs` as its ACS URL and
`PUBLIC_URL/login/sso/saml/KEY/metadata` as the SP entity id; `tix tenant sso
metadata KEY` prints that metadata. `tix serve` rereads a SAML provider's
metadata URL every 12h (`auth.saml_metadata_refresh`) so a certificate
rollover needs nothing; `tix tenant sso refresh KEY` rereads it now, exit `7`
when the IdP cannot be reached, and the old certificates keep working. Sign-ins started at the IdP's own portal
are refused unless the provider is added with `--allow-idp-initiated`, off by
default because nothing ties such a response to the browser that posts it.
SAML signs in only in the browser, so an
agent on a SAML tenant uses a token. `tix login --sso` (or
`--sso=KEY` when there are several) signs in through one on a terminal and
prints the same session as a password sign-in; `--no-browser` only prints
the address. `tix tenant edit KEY
--password-login disabled` turns passwords off once a provider is enabled;
global admins keep password sign-in, and tokens and SSH keys keep working. A
refused provider sign-in is exit `5` with reason `sso_...`; the details are in
the audit log as `sso.denied`. The tix mobile app signs in through any kind,
SAML included, in the system browser, for the addresses
`auth.sso_app_redirects` lists; nothing changes at the IdP. See docs/sso.md.

```sh
tix tenant sso add kc --kind oidc --name Keycloak --issuer https://id.example.com/realms/acme --client-id tix-web --client-secret -
tix tenant sso add okta --kind saml --name Okta --idp-metadata-url https://acme.okta.com/app/exk1abc/sso/saml/metadata
tix tenant sso metadata okta
tix tenant sso refresh okta
tix tenant sso ls
tix login --sso
```

### How long a sign-in lasts

A sign-in lasts the server's `session.ttl` (12h) past its last use, for up to
`session.max_lifetime` (30d); `tix login --remember`, or Keep me signed in on
the web, asks for `session.remember_ttl` (30d, up to 90d) instead. A tenant
admin can only tighten them: `tix tenant edit KEY --session-ttl 8h
--session-idle-timeout 30m --session-remember-ttl off`, `""` to use the
server's again. A longer value than the server's is refused, exit `2`. The idle
timeout applies at once to live sessions; a new lifetime only to new sign-ins.
`tix tenant session-policy` prints what is in force and needs no sign-in.

## People: invites and password changes

Bring a person in without choosing their password: `tix user invite EMAIL
--role member` creates the account with no password and prints a single-use
link (`/invite/tix_inv_...`, 7 days unless `--expires` says 1h to 30d). tix
sends no email, so you pass the link on. `tix user invite ls`, `revoke ID` and
`reissue ID` manage pending ones. An address of a person in another tenant gets
an invite too, which they accept with their own password and second factor; one
whose account there has no password yet is exit `4`. If you set a password for
someone with `tix user create --password`, add `--require-password-change` so
their first sign-in replaces it. A flagged account's `tix login` asks for the new password on a
terminal and exits `6` without one; API tokens are not affected. `tix user
edit --disabled` locks an account out instead, ending its sessions and tokens.

```sh
tix user invite ada@example.com --role member --expires 48h
tix user edit 01J000000000000000000A --require-password-change
```

A tenant whose people come from an identity provider (Entra ID, Okta,
Authentik, JumpCloud) uses SCIM instead: `tix tenant scim enable` turns it on
and prints a token carrying `scim:provision` once, `tix tenant scim show`
prints the `/scim/v2` endpoint to give the provider, and `tix tenant scim
map-group NAME --role member` maps a provider group to a role. That scope is
never carried by `*`, comes alone, and works nowhere but `/scim/v2`, so never
ask for it for an agent. `tix audit ls --via scim` lists what the provider
changed; the project's `docs/scim.md` owns the details.

Some features are switched on per tenant by a feature flag. `tix whoami -o
json` lists the flags on for your tenant under `features`; a tenant admin
lists and changes them with `tix tenant feature ls ~` and `tix tenant feature
set ~ NAME on|off`. Do not turn a flag on for a tenant unless the person you
work for asked; `docs/feature-flags.md` owns the details.

With `task-access-levels` on, every task has a level (`public`, `internal`,
`confidential`, `restricted`) and you read only the tasks at or below your
ceiling, which `tix whoami -o json` reports under `ceilings`. A task above it
answers exactly like an unknown reference, so a missing task is not proof it
does not exist; ask the person you work for. An agent may lower a task's
level with `tix task level REF LEVEL` but never raise one, and nobody sets a
level above their own ceiling. `docs/access-levels.md` owns the details.

With `agent-visibility` on, your agent or your token may be held to a
visibility mode, which `tix whoami -o json` reports as
`effective_visibility`: `claimable` shows only tasks open to a claim right
now, `assigned` only tasks assigned to you, and both always show what you hold
a claim on and what you created. A task outside the mode answers like an
unknown reference too. You cannot change your own mode; ask your owner.
`docs/agents.md` owns the details.

When an action on a task you can read is refused, `tix access explain REF
--action update -o json` says which factor refused (a ceiling, a mode, a
pin, a missing scope, `require_claim`) and what would change it. Tell the
person you work for the `refusal.fix` rather than retrying. A task you cannot
read answers not found here too. `docs/access-explain.md` owns the details.

With `instance-sso` on, a tenant may sign people in through a provider the
instance operator defines (`tix global-admin sso`, global admins only) and
map its groups to roles, ceilings and project grants with `tix tenant sso
instance opt-in KEY`. A role or grant such a mapping wrote is put back when
the tenant opts out, so do not set one by hand to work around it; ask the
person you work for. `docs/sso.md` owns the details.

## Workflows and custom fields

A workflow is the state machine a project's tasks move through. Read one
before you move a task, because nothing guarantees a tenant uses the built-in
five states:

```sh
tix workflow ls -o json
tix workflow get default -o json
tix workflow put --file ./workflow.json   # the key comes from the document
```

Each state carries a `key`, a `label`, `terminal`, a `category` from the six
(`todo`, `in_progress`, `blocked`, `waiting`, `done`, `cancelled`) and
optionally `revert_on_lease_expiry` with `revert_to`, which is what
`tix claim sweep` acts on. The definition also carries `default_lease`, the
TTL a claim gets when it does not ask for one. The built-in workflow ships
30m there, but that figure is a template nobody chose, so it is ignored in
favour of the tenant's own `lease_default`; author a workflow of your own and
its `default_lease` outranks the tenant again.

Twelve built-in templates cover the common shapes (kanban, GTD, development
with review, bug triage, releases, an agent queue with human sign-off,
incidents, support, approvals, sales, hiring, editorial). List them before
writing a workflow by hand; each row leads with its one-line purpose:

```sh
tix workflow template ls -o json
tix workflow template apply tix-agent-review            # exit 4 if the key is taken
tix workflow template apply tix-sales --as deals --on-collision rename
tix project create q "Agent queue" --workflow-template tix-agent-review
```

`--workflow-template` also adds the template's custom fields to the project;
applying a template on its own creates only the workflow. Keys starting with
`tix-` are reserved for templates, so `tix workflow put` refuses a new one
(exit 2). In `tix-agent-review` and `tix-approval`, approving and rejecting
need the `task:approve` scope, which an agent's token should not carry: move
the task to `needs_review` and leave the decision to a human.

Custom fields are per-project typed slots on a task:

```sh
tix field ls default
tix field put default severity --type string --required
tix task add "outage" -p default --field severity=high
tix task ls --filter 'field.severity:high'
```

`--required` refuses a task that omits the field. Filtering on a field reads
each candidate row, so pair it with `-p` or a status. Note that an unknown field key in a
filter answers empty rather than `not_found`, so a typo looks like "nothing
matches".

## The audit log

Every mutation writes its domain rows, its audit entry and its outbox event in
one transaction, so the audit log cannot disagree with the data:

```sh
tix audit ls -o json --limit 50
tix audit ls --actor ci-agent
tix audit ls --via mcp --token ci-agent
tix audit ls --task infra-5 --filter "-kind:comment since:7d"
tix audit ls --project infra --filter "action:task.* -actor:me" --display -o json
tix audit facets -o json
```

Each entry's `via` says how the change arrived: `web`, `api`, `cli-local`,
`cli-remote`, `ssh`, `mcp`, `sync`, `import`, `scim`, `caldav` or `system`, with the token's
name, never its secret. Filter on it with `--via` and `--token`, or `via:` and
`token:` in `--filter`. `--filter` also takes `project:`, `task:`, `since:7d`,
`until:`, `action:task.*` prefixes and `-` on any of them; the server answers
it whole. `--display` adds a readable `display.summary` to each entry,
`--fold` also marks runs of one actor's back-to-back work under `display.run`
with a count and one sentence for the run, and `tix audit facets` lists the
kinds, channels, tokens and actors to filter by.

Audit actions are imperative and name who did what (`task.reclaim`,
`token.revoke_other`); the event stream's types are past tense
(`task.reclaimed`). They are different vocabularies on purpose. Use the audit
log to explain what an agent did; use the event stream to react to it.

## Running a server

```sh
tix serve --db /var/lib/tix/tix.db --listen 127.0.0.1:8080
```

One process serves the HTTP API, the WebSocket event stream and the web UI
over one database, and runs the lease sweeper, the retention pruner and the
webhook dispatcher on tickers. For an agent queue that is the difference
between a crashed task coming back to `todo` on its own and sitting in `doing`
until somebody sweeps. `tix serve --ssh-listen <addr>` adds the SSH listener
beside it; see [ssh.md](ssh.md). `tix serve --help` has the deployment flags,
and the project's `docs/deployment.md` owns that subject.

A script calling the HTTP API that may resend a write after a dropped
connection sends an `Idempotency-Key` header, one UUID per logical write, on
every attempt. A repeat with the same key and body answers the first response
with `Idempotent-Replayed: true` instead of creating a second task; the same
key with a different body is `422`, and one still running is `409` with
`Retry-After`. The CLI and the MCP tools do not retry and send no key. The
project's `docs/api.md`, "Retrying safely", owns the details.

`tix tui` is the terminal interface over the same store. It is what a human
watching your queue will be looking at.

## MCP tools

```sh
tix mcp --server https://tix.example.com --token "$TIX_TOKEN"
```

`tix mcp` serves the HTTP API to an MCP client over stdio, one tool per JSON
operation, named after the operation with dots as underscores (`task_create`,
`claim_next`). It needs a server and a token to do anything, and never opens a
database. Without them it still starts and lists its tools, so a registry can
read them, and every call fails naming what is missing; a token the server
refuses stops it with exit `5`.
Tools the token has no scope for are not listed, and destructive ones
(deletes, prune, bulk, reclaim) only appear with `--allow-destructive`.
`tix mcp --list` prints every operation and what became of it. The CLI stays
the complete interface; the project's `docs/mcp.md` owns the details.

Registering it in Claude Code, Codex, OpenCode, Gemini CLI, Claude Desktop,
Cursor, VS Code, Zed, Goose, Cline, Kilo Code or OpenHands: see "Wiring it into
a client" in `docs/mcp.md`. The Claude Code and Codex plugin and the Gemini CLI
extension install it together with this skill. A person
can open `/connect` on the server in a browser instead: it shows each snippet
filled in with the server's address and a token it issues on the spot.

## Housekeeping

Finished tasks and the trash can be cleaned up on the same tick, set per
tenant and overridden per project. Every rule is off until someone sets it,
so a fresh tenant moves nothing:

```sh
tix cleanup show --project OPS            # tenant, override and effective rule
tix cleanup set --done 30 --cancelled 7 --trash 90
tix cleanup set --project OPS --done inherit --trash off
tix cleanup preview --project OPS         # counts only, writes nothing
tix cleanup run --project OPS             # one pass on OPS alone
tix cleanup run --limit 50                # every project, 50 per rule
```

`run` acts on at most 200 tasks per rule unless `--limit` says otherwise;
run it again for the rest. `preview` and `run` answer the same shape with
`-o json`, counts per rule:

```json
{"dry_run": false, "paused": false, "done": 3, "cancelled": 0, "trash": 1}
```

`done` and `cancelled` were moved to the trash, `trash` deleted for good.
With `paused: true` the tenant's trash is off and nothing was touched; the
exit is still `0`, with a line on stderr. Exit codes: `2` a negative
`--limit`, `3` unknown project, `5` not a tenant admin. Done and cancelled
tasks only ever go to the trash, so turning those rules on while the trash
is off is `set` exit `6`. Do not change the rules or run cleanup unless
asked: the trash rule deletes for good.

## History retention

Events, audit entries and webhook deliveries are kept for a bounded window,
not for ever:

```sh
tix retention show
tix retention set --events 30d --audit 8760h --webhook-deliveries 30d
tix prune --dry-run
tix prune
```

Defaults are 720h for events and webhook deliveries and 8760h for audit
entries. `tix prune` deletes what is past the policy and `--limit` caps one
run; `tix serve` runs it on a ticker. This matters to an agent for one reason:
a `tix watch --since` cursor older than the events policy cannot be resumed
from, because the events are gone. The prune reports
`RETAINEDFORSUBSCRIBERS`, which is what it kept back for a live subscriber
rather than removing under it.

## Moving data in and out

A snapshot is the whole tenant's work:

```sh
tix export --artifacts --comments > snapshot.json
tix import --mode merge --dry-run < snapshot.json
tix import --mode merge < snapshot.json
```

`--artifacts` and `--comments` include those bodies, which are the bulk of a
snapshot, so leaving them off gives you the task graph alone. `--dry-run`
reports what an import would apply; without it the import writes.

`--mode` is **required** and has no default, because one of its two values is
destructive: `merge` adds and updates, `replace` overwrites. Omitting it is
exit `2`:

```console
$ tix import < snapshot.json
error: invalid: import mode is required; there is no default because replace is destructive
```

One project's tasks go out as a file another tool reads, CSV by default:

```sh
tix export tasks -p infra --format json --columns ref,title,status,due
tix export tasks -p infra --query 'tag:ops' --out ops.csv
```

`--query` takes the task list's filter language, `--columns` picks and orders
the fields (`custom:KEY` for a custom field), `--finished=false` and
`--subtasks=false` leave those out (both are in by default, the trash is not
unless `--trashed`), and a CSV cell starting with
`= + - @` gets a leading quote. It needs the `export` scope, which a token
pinned to a project has only for its own. To read one task, `tix task show REF
-o json` is cheaper.

A file of tasks comes into a project with `tix import tasks`, all rows or
none. A tix export and the usual Jira, GitHub, Trello and Linear headers need
no mapping; look first, then keep the suggestion if you will repeat it:

```sh
tix import tasks -p infra jira.csv --dry-run --save-mapping jira.yaml
tix import tasks -p infra jira.csv --mapping jira.yaml
tix export tasks -p infra | tix import tasks -p ops
```

A dry run prints the column mapping, the first rows as they would be written
and every row in error by line; any row in error writes nothing and exits `2`.
`--mode upsert` (the default) updates a row imported before, matched by its
external id or ref, `skip` leaves it and `create` adds it again. It needs the
`import` scope. For tasks you are inventing, `task add` per task, or `--lines`
for a list, never a mapping.

Two personal formats are read with no mapping as well:

```sh
task export | tix import tasks -p home
tix import tasks -p home todo.txt
tix import tasks -p home --format todotxt list.txt
```

A Taskwarrior `task export` is recognised by its content (tasks carrying
`uuid`, `description`, `status` and `entry`) and the result names the source
`taskwarrior`. The `uuid` is the external id, so importing a newer export again
updates the tasks it brought before. A todo.txt file is read as one when it is
named `todo.txt` or `done.txt`, or with `--format todotxt`: `x` is done, `(A)`
the top priority, `@context` and `+project` become tags, `due:` and `rec:` set
the due date and repeat rule. Do not feed it to `--lines`, where `@name`
assigns. A todo.txt line has no id, so importing the same file twice creates
every task twice; import it once, or dry-run first.

A bundle is the opposite choice: reusable configuration and **never work
items**, so sharing a way of working cannot disclose what anyone is working
on. Webhook endpoints travel without their signing secrets and arrive
inactive. Both directions stream, so one installation pipes straight into
another:

```sh
tix bundle export --kind workflow --workflow default > bundle.json
tix bundle import --on-collision skip --preview < bundle.json
tix bundle import --on-collision skip < bundle.json
```

`--preview` reports what the bundle would change and writes nothing at all.
`--on-collision` is **required**, for the same reason `--mode` is: `skip`,
`rename` and `replace` are not interchangeable and the destructive one must be
asked for.

```console
$ tix bundle import < bundle.json
error: invalid: a collision policy is required; there is no default because replace overwrites a component others may be using
```

`bundle export` narrows what travels with `--kind`
(`workflow|field_def|tag|project_template|webhook`), `--workflow`,
`-p`/`--project`, `--webhook` and `--name`.

`tix sync` pulls from Jira, OpenProject and shaped files. **A run executes on
the tix server**, so its mapping and credentials have to be there. Put them
there from wherever you are:

```sh
tix sync source add openproject op --url https://op.example.com --project web --mapping-file ./op.yaml
printf %s "$OP_API_KEY" | tix sync source set op --user apikey --password-stdin
tix sync source ls            # MAPPING, CREDENTIALS, READY ON SERVER; what is missing goes to stderr
tix sync run SOURCEID --dry-run
tix sync run SOURCEID --full
```

`--mapping-file` uploads a local file into the source; `--mapping` instead
names a file already on the server, which `tix serve` reads only from the
tenant's directory under the operator's `sync.file_root` (refused without one).
Prefer `--mapping-file`. Credentials are read from standard input,
sealed with the server's key and never shown again: `ls` names which are set
and the last four characters of a long one. A stored value wins over its
`TIX_SYNC_<NAME>_*` variable, stored credentials win as a set. On `tix serve`
those variables apply only to sources the operator binds in
`sync.env_sources`, and environment credentials go only to the environment's
url, never to one stored on the source. `tix serve` refuses a source url,
webhook or inbox channel that reaches loopback, link-local or a private
range ("address not allowed") unless the operator lists it in
`server.egress_allow` or sets `server.egress_allow_private`.
`tix sync source set NAME` changes only the mapping and the credentials;
`--check` validates on the server without saving, and `--clear-mapping` and
`--clear-credentials` remove what is stored. A server with no
`auth.totp_key` refuses to store a credential, exit `6`.

A run is incremental by default; `--full` ignores the stored cursor and
reconsiders every source record. A run whose source is missing anything on the
server is exit `2` with every missing piece named. A source that answers badly
is exit `7`, `upstream_failed`. That is the one exit code an agent will
otherwise never see, and it means the remote system failed, not that your
request was wrong.

`tix webhook` registers outgoing HTTP calls on events:

```sh
tix webhook ls -o json
tix webhook put https://example.test/hook --event task.released
tix webhook put https://example.test/hook --event task.released --inactive
tix webhook redeliver DELIVERYID
tix webhook ping ENDPOINTID
```

`--inactive` registers the endpoint without arming it. A `put` without
`--secret` prints the generated signing secret once, as `secret`; nothing
shows it again. `ping` sends one signed `webhook.ping` delivery to that
endpoint only and prints the delivery, so you can check a receiver before
any real event; an inactive endpoint is exit `6`. `tix status` reports
pending and failed deliveries, and `tix serve` is what dispatches them: with
no server running, a registered webhook fires nothing.

## Tenants, the second factor and your own token

- **One person, several tenants:** each context holds one tenant's token.
  `tix tenant ls` lists the person's tenants with the role held in each and the
  context holding a token for it; `tix tenant use KEY` makes that context
  current, and with none it writes nothing and names
  `tix login --tenant KEY` (exit `6`); `--force` skips every check and is only
  for a tenant that does not exist yet. Do not reuse one tenant's token for
  another: it works in its own tenant only.
- **Exit `5` with reason `second_factor_enrollment_required`:** the tenant's
  second factor policy is on and the person your token belongs to has no
  second factor. Nothing but enrolment works until they add one
  (`tix user totp enrol` on a terminal, or `/settings/totp` in the browser);
  the same token works again afterwards. Do not retry, tell the person. A token
  of an agent actor is never refused this way. See
  [reference/setup.md](setup.md#the-second-factor-policy).
- **Asked to rotate your own token:** `tix token rotate NAME --grace 10m -o json`
  prints the new value once; put it in your context before the ten minutes are
  up. No `token:admin` is needed for the token you run on. See
  [reference/setup.md](setup.md).
