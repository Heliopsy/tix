# Tenancy

A tenant is the isolation boundary. Tasks, projects, workflows, fields, tags, users, tokens, webhooks, events and
audit entries all belong to exactly one, and nothing crosses.

A single-user install never has to think about this. One tenant called `default` is created on first use and
everything lands in it.

## Tenants

```sh
tix tenant create acme "Acme Corp"
tix tenant create acme --name "Acme Corp" --admin ada@example.com --admin bob@example.com
tix tenant ls
tix tenant show acme
tix tenant edit acme --name "Acme Limited"
tix tenant rm acme
```

Keys must be valid and unique; a duplicate is exit 4. Creating a tenant needs a [global admin](#global-admins).

### Tenant icon

A tenant can carry an icon, drawn beside its name wherever tenants are listed to switch between: the browser's
switcher, the apps, `tix tenant ls` and the terminal interface. It is one of the three kinds a project icon can
be, and whoever may change the tenant's settings sets it:

```sh
tix tenant edit acme --icon 🚀            # an emoji or a one or two letter monogram
tix tenant edit acme --icon-name rocket   # a built-in icon, the same set projects use
tix tenant edit acme --icon-file logo.png # a PNG, JPEG, WebP or SVG of at most 64 KiB
tix tenant edit acme --icon ""            # clear it
tix tenant icon acme --out acme.png       # save the uploaded image again
```

Setting one kind replaces the others. A tenant with no icon is drawn with a monogram of its name, the first
letter of its first two words. Every member of a tenant can read its icon, from a session or token in any tenant
they belong to; see [api.md](api.md#tenant-icons).

### First admins

A tenant created with no members is one nobody can sign in to, since every other call acts on the caller's own
tenant. So creation takes its first admins: each `--admin EMAIL` (or each entry of `admins` on
`POST /api/v1/tenants`) becomes a user holding the admin role in the new tenant and in no other. A password left
out is generated, 24 characters from `crypto/rand` over an alphabet without the look-alikes 0, O, o, 1, l and I,
and returned once:

```console
$ tix tenant create test --name Test --admin villy@example.com
...
these passwords are shown once and cannot be retrieved again
EMAIL              HANDLE  PASSWORD
villy@example.com  villy   xxxxxx-xxxxxx-xxxxxx-xxxxxx
```

`-o json` carries the same in `initial_credentials`, as the API does. Nothing stores the password in plain text,
and the audit entry and event for each new user record the account and `credential: generated`, never the value.
A lost one is replaced by setting a new password (`tix tenant user edit KEY ID --password ...`).

The handle comes from the part of the address before `@` unless one is given over the API. An address named twice,
two admins that would share a handle, a supplied password under 12 characters, or more than 10 admins are refused
before anything is written. An address that already has an account becomes an admin of the new tenant with the
password and second factor it has: nothing is generated for it, and supplying a password for it is refused.
See [One person in several tenants](#one-person-in-several-tenants).

An entry with no `@` names an existing account by its handle instead, in `--admin`, in the `email` of an `admins`
entry and in the browser alike. Handles are unique only within a tenant, so the handle is looked up across every
live tenant: when exactly one account holds it, that account is the admin as if its address had been given, and
it keeps the handle in the new tenant. When none does the creation is refused with
`no account has the handle pax; give an email address to create one`, and when several do it is refused naming
each of them by address and tenant key, up to five, so you can give the address of the one you mean. Either
refusal carries `field: admins` and `index`, the entry's position from zero. `tix global-admin accounts --handle
pax` (`GET /api/v1/accounts?handle=pax`) shows who holds a handle before you try.

The tenant and the record of its creation are written in the caller's tenant; the builtin workflow and the admins
in one transaction in the new tenant. If that second transaction fails, the tenant is removed again, with a
`tenant.delete` audit entry carrying `reason: setup_failed` beside the creation, so a retry with the same key
works.

## Global admins

A global admin administers the installation rather than one tenant: they create tenants, list, rename and delete
any tenant, and manage the users of any tenant. Every other tenant admin stays confined to their own tenant.

Being a global admin does not put you inside a tenant. It lets you list, create and delete tenants and manage
their members (`tix tenant user ls`, `add`, `create`, `edit`, `rm`), but to see a tenant's tasks or reach it
over ssh (`ssh TENANT@host`) you must be a member first. Add yourself and enrol your key there:

```sh
tix tenant user add TENANT you@example.com --role admin
tix user key add --all-tenants
```

Until then ssh answers "this key is not enrolled here" for that tenant. A tenant can also end up with no
members at all, for instance one created without a first admin. Nobody can sign in to it, and
`tix tenant user ls TENANT` prints an empty list. The fix is the same `tix tenant user add`.

```sh
tix --db /var/lib/tix/tix.db global-admin grant ada@example.com   # the first one, from the server's shell
tix global-admin ls
tix global-admin grant bob@example.com
tix global-admin revoke bob@example.com
tix tenant user ls acme
tix tenant user create acme carol@example.com --role admin --password '...'
tix tenant user edit acme 01J0000000000000000000 --role member
tix tenant user rm acme 01J0000000000000000000
```

It is a flag on the user, not a role: roles are per tenant. Who counts as one:

- **A shell holding the database.** A command with `--db` (or a local store) and no `--token` stands as a global
  admin, because whoever can open the file already holds every row. This is how the first one is granted.
- **A signed-in global admin**, in the browser or with `tix login`. The flag is read on every call, so a revoke
  takes effect on live sessions at once.
- **A token naming `global:admin`** whose actor is a global admin at the time of the call. `*` does not carry
  `global:admin`, so no token minted before global admins existed gained any authority. Only a global admin may
  mint a token with it, and only for an actor who is one: `tix token create ops --scope '*' --scope global:admin`.

The last global admin cannot be revoked (exit 6, `precondition_failed` with `reason: last_global_admin`). Grants
and revokes are recorded as `global_admin.grant` and `global_admin.revoke` in the granter's tenant.

**Upgrading.** Before this, any tenant admin could create a tenant. Now only a global admin can, so grant the
first one from the server's shell before relying on tenant creation over the API or the browser.

In the browser, a global admin gets a Global admin entry under Admin: every tenant with create, rename and delete,
the passwords a creation generated shown once with a copy button each, the global admins, and each tenant's users.
The Create a tenant dialog takes one first admin per row, an address or a handle, and Add another adds a row up
to the limit of 10 (without scripting it draws three). Each row suggests the people of every tenant, offering the
address labelled with the handle and tenant, from the first 200 accounts by handle; the dialog says so when there
are more, and anybody else is typed by address or handle. A refused creation comes back with every row as typed
and the refusal beneath the row it is about.
Over MCP the global admin tools are offered only to a token naming `global:admin` whose actor is one; see
[mcp.md](mcp.md).

### The second factor policy

A tenant can require a second factor of everybody: `tix tenant edit KEY --mfa-policy required`, optionally
with `--mfa-grace 7d`. Once the grace is over a person with no factor can do nothing in this tenant but
enrol, read their own account and sign out, whatever credential they present; agent tokens are not affected.
It is set per tenant, so the same person can be gated in one tenant and work freely in another, and the
enrolment that satisfies it is the account's, so enrolling once satisfies every tenant. A global admin
follows the policy of the tenant they are in. The Tenant screen in the browser and `e` on the terminal's
tenant screen set it too. See [second-factor.md](second-factor.md#the-tenant-policy).

### How long a sign-in lasts

A sign-in lasts the server's `session.ttl` (12h by default) from the moment it is made and again from each
use, up to the server's `session.max_lifetime` (30d) after the sign-in. A tenant admin can
shorten that, end sessions left unused, and shorten or turn off Keep me signed in, for their tenant only:

```sh
tix tenant edit acme --session-ttl 8h --session-idle-timeout 30m --session-remember-ttl 7d
tix tenant edit acme --session-remember-ttl off   # no Keep me signed in on this tenant
tix tenant edit acme --session-ttl ""             # back to the server's
tix tenant session-policy                         # what is in force, beside the server's
```

The same settings are on the browser's Tenant screen, `e` on the terminal's tenant screen, and `session_ttl`,
`session_idle_timeout` and `session_remember_ttl` on `PATCH /api/v1/tenants/{ref}`. None can go past the
server's (`session.ttl`, `session.idle_timeout`, `session.remember_ttl`); a value that would is refused with
the server's named. A new lifetime applies from each session's next use. The idle timeout is checked on every
request, so it applies at once, to remembered sessions too. See
[configuration.md](configuration.md#sign-in-sessions).

### The trash

A tenant keeps deleted tasks in a trash by default, where `tix task restore` and the browser's Trash bring
them back, and `tix task purge` or the Trash's Delete permanently removes one for good before the
housekeeping rule would. A tenant admin can turn it off:

```sh
tix tenant edit acme --trash off       # deleting a task is permanent from now on
tix task trash                          # enabled, and how many tasks it holds
tix tenant edit acme --trash on        # back to restorable deletes
```

The same setting is the Trash choice on the browser's Tenant screen and `trash_off` on
`PATCH /api/v1/tenants/{ref}`. With it off, every delete is permanent on every surface, as if `--hard` were
given: `tix task rm` prints a note on stderr saying so, the browser asks before each delete instead of
offering Undo, and the Trash entry leaves the sidebar. `tix task restore`, `tix task ls --trashed` and
`is:trashed` are refused with exit 6 (`422 precondition_failed` with `"reason": "trash_off"` over the API),
and the bookmarked trash address shows that refusal in its filter bar.

Turning the trash off does not empty it. Tasks deleted while it was on stay where they are, out of reach,
and `tix task trash` and the Tenant screen count them; turning it back on makes them listable and
restorable again. Emptying the trash on the same click would make the safe-looking choice the one that
cannot be taken back. Emptying the trash after a number of days is a [housekeeping](configuration.md#housekeeping)
rule, off unless a tenant admin sets it, and every housekeeping rule pauses while the trash is off, so
what it holds then is kept as promised. Changing the setting writes one `tenant.update` audit entry and one
`tenant.updated` event in the same transaction.

## Members and roles

Membership is per tenant: a role says what an account may do in the tenant it belongs to.

```sh
tix user create alice@example.com --handle alice --display-name "Alice" --role member
tix member add 01J0000000000000000000 --role admin
tix member ls
tix member rm 01J0000000000000000000
```

Removing a member also revokes the SSH keys the actor holds in the tenant, and closes their open SSH
sessions there at the listener's next recheck. Added back later, they enrol a key again.

| Role | Carries |
| --- | --- |
| `viewer` | `task:read`, `project:read`, `workflow:read`, `event:subscribe`, `audit:read` |
| `member` | viewer, plus task write, transition, claim, `comment:write`, `artifact:write`, `export` |
| `admin` | `*` |

A person's API tokens follow their role. Every request narrows the token to what the role grants now, `*`
included, so demoting somebody narrows the tokens they minted at once, and removing them from the tenant ends
their sessions and revokes their tokens there. A token somebody mints for an agent is held to the same person:
demoting them narrows it and removing them ends it, so rotate an agent's token as another admin before
offboarding the person who issued it. An agent with an owner answers to the owner too, whoever issued its
tokens, so hand it over with `tix actor transfer` before the owner leaves. Tokens minted from before the
issuer was recorded take it from their audit entry. The token `tix tenant scim enable` mints belongs to the
tenant and names no issuer, so provisioning keeps working when that admin leaves.

Giving somebody a role needs every scope that role carries: only a caller holding `*` makes an admin, and a
token holding `user:admin` or `tenant:admin` without `*` cannot create, invite, promote, demote, reset the
password of, remove or delete an admin. When an admin sets somebody else's password, that person's sessions
and tokens in the tenant stop working.

### Renaming a handle

A holder of `user:admin` gives a person or an agent a new handle with `tix user rename OLD NEW` (or
`tix actor rename`, the same operation), `PUT /api/v1/actors/ID/handle`, **Rename** on its actor screen in the
browser, or the handle field of the terminal's people edit form (`@`, then `e`), which works over SSH too:

```sh
tix user rename local ada
tix actor rename ci-bot deploy-bot
```

The actor keeps its identifier, so its tasks, comments, tokens, SSH keys, grants and history follow it, and
the change is recorded as `actor.rename` with an `actor.renamed` event. Everything tix stores points at the
identifier, except text a person typed: a comment's `@mention` and a saved filter or bookmark that names the
old handle keep the old text, and an import's `users.map` naming it needs the new one. A handle in use, one
of `local`, `visitor`, `system` and `scim`, or one starting `ext-` is refused, and the actors tix created for
itself keep theirs. Renaming somebody whose role is above yours is refused as for every other change to them.

This is the way out when a person holds `local`, as one could before that handle was reserved: the command
line without a token then refuses to run as them, and names this command. An admin runs it signed in, with
`--token`, or from the browser; a sandbox's operator runs `tix --tenant KEY user rename visitor NEW`.

A tenant always keeps an admin: removing, deleting or demoting the last enabled one is refused as a conflict
with reason `last_admin`. Make somebody else an admin first, or ask a global admin to add one.

### Project access

A grant gives one person or agent (by handle), or every member of a group (`group:NAME`), a role in one
project, in place of what their tenant role gives them there: `none`, `viewer`, `member`, `maintainer` or
`manager`, each holding everything the one before it does. A restricted project is seen only by tenant admins
and the subjects of its grants; everyone else finds it missing. Managers of the project and tenant admins
change both.

```sh
tix project access ops                      # restricted or not, and the grants
tix project grant ops bob member
tix project grant ops group:platform maintainer
tix project ungrant ops bob
tix project restrict ops                    # tix project unrestrict ops opens it again
```

A project the caller cannot see exits 3, like one that does not exist; a caller who may see it but not manage
it exits 5. `tix project ls` shows a `RESTRICTED` column, and `-o json` carries `restricted` and `your_role`.

| Project role | Carries in that project |
| --- | --- |
| `none` | nothing: the project is hidden |
| `viewer` | read the project, its tasks, workflow and events |
| `member` | viewer, plus create, edit, transition and claim tasks, comment, attach and export |
| `maintainer` | member, plus delete tasks and import into the project |
| `manager` | maintainer, plus change the project and its fields, reclaim, approve, and manage its access |

Which role decides, in order: a tenant admin is never narrowed; then a grant to the person or agent itself;
then the highest grant to any group they are in; then `none` on a restricted project; otherwise the tenant
role, exactly as before grants existed. A tenant with no grants and no restricted project behaves as it did.

- **Sessions** (browser, terminal over SSH, `tix login`) hold the role's scopes, so a grant raises a tenant
  viewer as well as narrowing a member.
- **A person's own API token** holds the role's scopes that it was minted with: a `*` token follows the grant,
  a read-only token stays read-only.
- **An agent's token, a token somebody else issued, and app passwords** are only ever narrowed by a grant.
- **Groups** are the tenant's SCIM groups and the groups a single sign-on provider names at sign-in, matched
  by name, ignoring case. A change at the provider reaches tix at the person's next sign-in.
- **Hidden means missing.** Listings, counts, search, statistics, tags, templates, trash, the inbox, the audit
  log, the event stream, the poll, calendar feeds and exports leave a hidden project out, and naming it is
  answered as not found. Audit entries written before the upgrade whose project cannot be told are hidden
  from anyone a project is hidden from.
- **Changes apply at once.** A removed grant takes effect on the next request; an open event stream is
  closed before the next event so the client reconnects under what it may see now.
- Operations that reach every project at once (webhooks, sync sources, snapshot import, retention, the
  installation status) are refused to an actor any project is hidden from. A manager cannot delete the
  project; that still needs the tenant-wide `project:write`. A project token (`--project`) cannot manage
  access.

Grant changes are audited as `project.grant`, `project.ungrant` and `project.restrict`, and emitted as the
`project.access_changed` event, which only tenant admins receive. The same operations are
`GET /api/v1/projects/{ref}/access`, `PUT /api/v1/projects/{ref}/grants`,
`DELETE /api/v1/projects/{ref}/grants/{subject}` and `PUT /api/v1/projects/{ref}/restriction` in the
[HTTP API](api.md), the People and access section of a project's settings in the browser, and the project
screen of the terminal interface.

### Access levels and ceilings

With the `task-access-levels` [feature flag](feature-flags.md) on, every task also carries an access level,
and every way of reaching a project carries a ceiling: the tenant role (`viewer` reaches `internal` and
`member` `confidential` unless `tix tenant edit ~ --viewer-ceiling` or `--member-ceiling` says otherwise), a
member's own ceiling (`tix member ceiling`), a grant (`tix project grant ... --ceiling`) and a token. A task
above the reader's ceiling in its project is missing for them, the way a task in a hidden project is.
Granting again keeps a grant's ceiling unless `--ceiling` names another, and changing somebody's role keeps
their own ceiling. [access-levels.md](access-levels.md) covers the scale, how ceilings combine and who may set
what.

To find out why somebody sees a project or a task, or does not, ask: `tix access explain lena ops-3` names the
grant that decides (theirs or a group's, and the SCIM sync or SSO provider the group came from), the ceiling
and the rule that refused. Tenant admins explain anybody, project managers anybody on their projects.
[access-explain.md](access-explain.md) has the details.

User accounts are the one exception to "belongs to exactly one tenant": an account is global, with one email,
one password and one second factor, and a person has an actor in each tenant they belong to, linked to the
account. Listing users therefore filters by actor rather than by a `tenant_id` column. The listing pages the
global ordering until this tenant's page is full, so the cursor it hands back always names a user the caller
can see; a cursor is base64 of a sort key and an identifier, not a secret, and
one taken from the unfiltered page would have named another tenant's user and their email address.

### Invites and first passwords

An administrator has two ways to bring somebody in, on the Users screen or from the command line.

**Set a password and require a change.** `tix user create EMAIL --password - --require-password-change`
(the browser's create dialog ticks the box by default). The first password sign-in with it is answered with
a `password_change` challenge rather than a session, on every surface: the browser shows a Choose a new
password page, `tix login` asks for the new password twice on a terminal, and `POST /api/v1/auth/login`
expects the same email and password again with `new_password`. The new one must be at least 12 characters
and differ from the old. Only that change clears the flag, recorded as `user.password_change`; an
administrator can also set or lift it later with `tix user edit ID --require-password-change[=false]` or the
Manage dialog. API tokens and SSH key sign-in are not passwords and are not affected.

**Send an invite link.**

```sh
tix user invite ada@example.com --role member --expires 3d
tix user invite ls
tix user invite reissue 01J0000000000000000000
tix user invite revoke 01J0000000000000000000
```

The account, its actor and its membership are created at once, with no password, so the person can be
assigned work before they accept. The answer carries a single-use link, `https://HOST/invite/tix_inv_...`,
shown once. Over SSH or on a local database, HOST is `server.public_url` (or the tenant's own domain);
without it only the path is printed, with a reminder to put the address in front. It expires after 7 days
unless `--expires` says otherwise, between one hour and 30 days.
Opening it shows a page to choose a password and a display name, and accepting signs the person in,
second factor rules included. Accepting is a password sign-in, so a tenant with password sign-in disabled
refuses it, as it refuses the sign-in form. An address of this tenant's user who holds no membership is granted one and
keeps their password, which they confirm on the page instead. An address that belongs to a member who can
already sign in is refused. An address of a person in another tenant gets an invite too; see below.

tix sends no email: copy the link and send it yourself. It is built from the scheme and host the request
reached tix at, as calendar feed addresses are, so create it through the address people use. Run against a
database directly, the command prints only the path.

Only the SHA-256 hash of the secret is stored, it never appears in the audit log, events or the request log,
and an unknown, expired, used or revoked link all answer the same "this invite link is not valid" message.
Re-issuing stops the old link at once; revoking stops it and leaves the account without a password until
somebody re-issues it or deletes the account.

### One person in several tenants

One person, with one email, one password and one second factor, can belong to several tenants, with a role in
each. They sign in to each tenant at its address with the same credentials, and act there as their actor in
that tenant, which has its own handle.

A global admin adds an existing account to a tenant directly, without asking the person:

```sh
tix tenant user add test villy@example.com --role admin
```

The browser offers the same as Add an existing person on a tenant's users screen in the Global admin area,
and `POST /api/v1/tenants/{ref}/members` on the API.

That includes the global admin's own account: the flag alone makes them a member of no tenant, so they add
themselves the same way before they can open a tenant's board or ssh into it.

A tenant admin cannot add somebody else's account to their tenant. `tix user create` with such an address is
refused as a conflict. `tix user invite` sends an invite instead, and the person holds no membership here
until they accept it with their own password, and with a code when their account has a second factor. An
account of another tenant that has no password yet cannot be invited, because accepting would set its
password and whoever holds the link would then hold the account everywhere; a global admin adds it instead.
The same holds after the invite is written: if the account joins another tenant before the link is used,
accepting and re-issuing it are both refused as a conflict.

An administrator of one tenant must not be able to take over a person who also works in another, so for such
a person a tenant admin who is not a global admin cannot set the password, require a password change or clear
the second factor; the answer is forbidden with reason `account_in_other_tenants`, naming no other tenant.
Only the person or a global admin can. Sending the flag the person already has, or already lacks, is not a
change and is not refused, and the browser's Manage dialog sends only the fields you changed, so renaming such
a person or changing their role works; a refused change comes back on the dialog, beside the control that
asked. A tenant admin keeps those powers over people who are members of their tenant only. Disabling and
removing such a person work in this tenant alone: their sessions, tokens and
SSH keys here stop at once, and their other tenants are untouched. Removing a person from their last tenant
deletes the account, as before. A disabled account stops working in every tenant at once, because each
request checks it.

A removed person's actor stays in the tenant so history still names them, but they are no longer one of its
users: the Users screens, the TUI people view, `tix user ls`, `tix tenant user ls` and the API listings leave
them out. `--include-removed` on either command, or `include_removed=true` on the API, lists them too, each
marked `removed`.

A person's display name is per tenant: it lives on their actor there, and the Users screen, `tix user ls`
and `show`, the API and the account menu all show that one. Renaming somebody changes the name in this
tenant only; for a person who belongs to this tenant alone it also becomes the account's name, which a
membership added later starts from.

### Account history

Every change to an account is recorded in its own history, in the same transaction as the change: password
set, password change required or lifted, second factor enrolled or cleared, recovery codes issued or used,
account disabled or enabled (for the account, or in one tenant), global admin granted or revoked, and
memberships added, changed or removed. Each entry names the tenant it was made from, who made it, whether as
a global admin, and the access channel. It never holds a password, hash, code or token.

The person reads it on the Your account's history screen linked from Settings (`/account`), with
`tix account log`, or `GET /api/v1/account/log`; a token needs the `account:read` scope, which `*` does not
carry and which a person can only mint for themselves. A global admin reads anybody's from the Global admin
area, with `tix global-admin account-log EMAIL`, or `GET /api/v1/accounts/{email}/log`. A tenant admin never
reads it, because it names the person's other tenants. A deleted account's history is kept.

Your own sessions, the browser and terminal sign-ins you hold in the current tenant, are listed by the
Sessions section of Settings, `tix account sessions`, or `GET /api/v1/account/sessions`: identifier, when each
signed in and expires, how, whether a second factor passed, the user agent, and `current` for the one the
request presented. `tix account sessions revoke ID`, `DELETE /api/v1/account/sessions/ID` or the section's
Revoke button ends one. Only your own are listed or revoked; another person's identifier answers not found.
The session token and its hash are never returned. A token needs `account:read`, as for the account log, so
the token `tix login --tenant` stores may and an agent's `*` token may not; `tix mcp` offers neither.

Tokens carry explicit scopes instead of a role, and may additionally be pinned to one project with
`tix token create ... --project infra`. See [agents.md](agents.md) for the scope vocabulary.

A pinned token is confined to its project. The policy in `internal/authz` holds an allow list of the operations whose
subject belongs to a single project: reading, creating, updating, transitioning, claiming and deleting tasks,
reading and writing projects, reading workflows, and writing fields, comments and artifacts. A pinned token may
perform those, and only inside its own project. Every other operation is refused outright, because its subject
belongs to the tenant rather than to a project and there is nothing to confine it to: exporting and importing,
reading the audit log, subscribing to the tenant event stream, administering tenants, users, tokens, webhooks,
sync sources and retention, and rewriting workflow definitions. That includes minting tokens, so a pinned token
cannot mint itself an unpinned one.

Operations that read or touch several projects at once stay inside the pinned one. Statistics cover it
alone, the tag list holds only the tags it uses, a lease sweep or snooze wake clears only its tasks, and a
bundle exports only it and applies a template only onto it, never creating a project. A task in another
project answers not found, as a reference naming nothing does, so a refusal does not confirm the task
exists, and it cannot be made a parent. A task still shows as blocked when an open dependency it cannot see
holds it; the dependency is not named.

Reading the audit log is the clearest case. An audit entry records the tenant, the actor and the subject, but
not a project, so there is no column to filter on; a pinned token is refused the whole listing rather than
handed all of it.

### Switching tenant

A session belongs to one tenant. On a host that serves several tenants (one no domain claims, or one whose
domain a global admin marked shared, see [Domains](#domains)), the tenant is taken once per request, before
any credential is examined:

1. The `X-Tix-Tenant` header, when sent, names it. A tenant that has an address of its own, a domain not
   marked shared, is refused here: its sessions live at that address.
2. Otherwise a session cookie or API token picks the tenant it was minted in, and is then checked inside that
   tenant as anywhere else. A credential of a tenant with an address of its own is ignored here.
3. With neither, the host serves its own tenant: the domain's, or the server's default.

A host bound to one tenant keeps the strict rule: `X-Tix-Tenant` must name that tenant or be absent, and a
credential of another tenant is refused.

A link to a screen, such as the one the task screen's Share menu copies, names no tenant: the browser
interface refuses a request that names one. On a shared host it opens for whoever follows it in the tenant
their session is in, so a member of the same tenant signed in to it there sees the task, and a person in
several tenants switches first ([web-ui.md](web-ui.md#sharing-a-task)).

With `server.public_url` set, a link is built for the tenant it belongs to. A tenant served on a domain of
its own, one not marked shared, links under that domain, with the public address's scheme, port and path:
`https://tix.example.com/tix` and tenant acme bound to `tix.acme.example` give
`https://tix.acme.example/tix/tasks/acme-3`. Every other tenant links under the public address itself. This
holds wherever the link is built: a page, the API's `web_url`, `tix task link` over SSH, the terminal
interface and a notification channel message. Without the key, a page links under the host it was reached
at, and nothing outside a request builds a link.

Signing in on a shared host goes by the account. When the address is not a member of the host's own tenant,
the sign-in goes to the first tenant, by key, it belongs to and that this host serves. After the password and
any second factor, a person with more than one tenant here lands on Choose a tenant (`/switch`).

In the browser, a person in more than one tenant has the current tenant's name as the first entry of the
sidebar. It opens a dialog of their tenants with the role in each: the current one marked, a Switch button for
each tenant this host serves, and a link to the sign-in page of a tenant served at its own address. Without
scripting the entry is a link to `?dialog=tenants`, which draws the same list in place. The dialog lists only
the person's own memberships; a global admin reaches other tenants from the Global admin area, which the
dialog links to.

Switch posts to `/switch` (`POST /api/v1/auth/switch` with `{"tenant": "KEY"}` on the API). It mints a session
for the person's actor in the target and ends the one presented. When the target requires a second factor on
the web and the current session was signed in without one, a code is asked for first; an account with no
second factor set up is refused with reason `second_factor_required` and sets one up under Settings; a target
whose second factor policy is still inside its grace lets them in unasked. A tenant served at its own address
is refused with reason `served_elsewhere` and detail `host`, and the browser is sent to that address's sign-in
page.

The switch is recorded in the target as `user.login` with method `switch`, and nothing is recorded in the
tenant left. Only a browser session switches: a token stays in the tenant it was minted for.

A browser cannot send `X-Tix-Tenant`, so on a shared host the refused switch names the target in the
`tix_signin_tenant` cookie instead. It travels only to `/login` and the sign-in routes under it, lasts 15
minutes, is cleared once a sign-in lands, and counts only when the request carries no header and no
credential. Like the header it grants nothing: it picks whose sign-in screen and providers are drawn. A cookie
naming a tenant that does not exist or is served at its own address is ignored, and the host's own tenant is
served.

A session signed in through single sign-on switches only to a tenant with a switched-on provider of the same
identity provider and client that admits the person, and is refused with reason `sso_session_confined`
anywhere else, with the target's key as detail `tenant`. Two tenants that sign people in through the same OIDC
client, such as an organisation's main tenant and one it keeps restricted projects in, can be moved between
after one sign-in. The switcher draws no Switch button for a tenant the session cannot reach, says why, and
offers Sign in there: the browser is signed out and sent to that tenant's own sign-in, or on to its provider
when it has exactly one. The full rule is in [sso.md](sso.md#security-notes).

`GET /api/v1/whoami` reports `tenant_key`, `tenant_name` and `theme` (the tenant's resolved palette, see
[theming.md](theming.md#reading-the-theme-from-a-client)) for every credential, an agent's token included.
For a person it adds `account_id` and `email`, and, for a session or a token carrying `account:read`,
`memberships`: each tenant's `tenant_key`, `tenant_name`, `role`, `actor_id`, `handle` and `host`, the
tenant's own address or empty when it is served on a shared host alone. A token
lists them only with `account:read`, whoever it was minted for; an SSH session lists them as a browser
session does.

### Several tenants from the command line

A context holds one server, one tenant and one token. A person in several tenants keeps one context per
tenant, and `tix login --tenant` sets each one up:

```sh
tix --server https://tix.example.com login --tenant ho --context ho --email villy@example.com --password -
tix --server https://tix.example.com login --tenant test --context test --email villy@example.com --password -
```

It sends the key as `X-Tix-Tenant`, so a shared host signs in to that tenant, and a host bound to another
tenant refuses it with nothing written. After the password and any second factor it mints an API token for
the person's actor there, with their role's scopes (`*` for an admin) and `account:read`, ends the sign-in
session, and stores the token on the context `--context` names (else the current context, else one named after
the tenant). The first context written becomes current. A viewer and a member get a token of their own as an
admin does; see [agents.md](agents.md#your-own-tokens-and-agents).

`tix tenant ls` then lists the person's tenants from whoami, with the role and handle in each, the current one
marked, and the context holding a token for each. `tix whoami` prints the same list under the identity.
`tix tenant use KEY` checks the key against those memberships: a tenant the person is not in is refused (exit
3), another of their tenants makes the context holding its token current, and with no such context nothing
is written and the answer names `tix login --tenant KEY` (exit 6). A global admin, a token without
`account:read` and a local database list and check tenants as before.

### SSH keys in several tenants

A key is enrolled against one actor in one tenant, and the SSH username picks which enrolment a connection
uses (`ssh test@host`). `tix user key add --all-tenants` enrols your own key in every tenant you belong to in
one go: one enrolment and one `sshkey.enrol` audit entry per tenant, each written by your actor there, with
nothing in one tenant's entry naming another tenant's session or token. A tenant that already holds the key,
or where your role may not enrol keys, is passed over, and the answer lists the tenants it was added to.
Tenants are written one after another, so an error part way leaves the earlier ones enrolled and a second run
passes over them. It takes no `--actor`, and a token needs `account:read` for it. Over HTTP it is
`POST /api/v1/ssh-keys` with `"all_tenants": true`.

"Every tenant you belong to" means memberships, not what a global admin can administer. A tenant you are not a
member of is not touched, and `ssh TENANT@host` there still says "this key is not enrolled here". Run
`tix tenant user add TENANT you@example.com --role admin` first, then `tix user key add --all-tenants` again.

## Domains

A tenant can own hostnames. When a request arrives at `tix serve`, the `Host` header is resolved to a tenant, and
the request is scoped to it before any handler runs.

```sh
tix domain add tix.acme.example.com
tix domain add tix.acme.example.com --cert-mode file --cert /etc/tix/acme.crt --key /etc/tix/acme.key
tix domain ls
tix domain rm tix.acme.example.com
```

`--cert-mode` is `none` (the default) or `file`. Mapping a hostname that another tenant already claims is exit 4.

Resolving a hostname to a tenant reads across tenants, because it runs before any credential exists. That is an
in-process call from the server's own middleware. The same operation is also reachable as
`GET /api/v1/domains/{hostname}`, where a credential does exist, and there it answers only for the tenant the
request already resolved to; a hostname belonging to another tenant is reported as not found, exactly as an
unmapped one is.

A host that maps to no tenant falls back to the server's default tenant, which `tix serve` sets to the tenant of
the database it opened. That is what makes a single-tenant deployment behave sensibly on `127.0.0.1` with no
domain configured at all. A server assembled with no default answers an unmapped host as not found.

### Shared domains

A domain is bound to its tenant by default: its host serves that tenant alone, an `X-Tix-Tenant` header naming
another tenant is refused, and a session or token of another tenant is refused as not valid for the host.

Marking a domain shared makes its host serve several tenants, the way a host no domain claims already does. A
request carrying a session cookie or a token of tenant T is served as T, and `X-Tix-Tenant` names a tenant for
sign-in and for a client that keeps several contexts against one URL. A request with neither still gets the
domain's own tenant, so an installation with one hostname keeps working as it did and can host further tenants
beside it.

```sh
tix domain edit tix.example.com --shared
tix domain edit tix.example.com --shared=false
tix tenant domain ls acme
```

Only a global admin may mark a domain shared or bind it again, whichever tenant owns it: a shared host serves
tenants other than the owner, so the owner's administrator is not the one to decide it. A tenant admin, or any
token without `global:admin`, is refused with exit 5. The change is recorded in the owning tenant's audit log as
`domain.update`, with the value before and after. Setting the value a domain already holds records nothing.
`PATCH /api/v1/domains/{hostname}` and `GET /api/v1/tenants/{ref}/domains` are the same operations over HTTP, and
the browser offers them on a tenant's screen in the Global admin area. A tenant's own Domains screen shows
whether each domain is shared but cannot change it.

## How isolation is enforced

Isolation is structural rather than a `WHERE` clause somebody has to remember. Four layers, each of which would
have to fail independently:

**The scoped query builder.** Every statement is built by `internal/store/sql`, which requires a `TenantScope` and
has no API for producing an unscoped statement against a tenant-owned table. A query that forgot its tenant does
not compile into existence.

**A lint rule.** `forbidigo` in `.golangci.yml` rejects `Query`, `QueryRow` and `Exec`, with or without the
`Context` suffix, on a raw `*sql.DB`, `*sql.Tx` or `*sql.Conn`. Taking a handle out of the store and querying it
directly fails the build.

This layer is narrower than the one above it. The dialect
packages run the builder's output through an executor interface, and every correct call site in
`internal/store/sqlite` and `internal/store/postgres` goes through that interface; forbidding it would flag some
sixty sanctioned call sites and prove nothing, so the rule does not try. What the rule cannot see is a query
string that never came from the builder. The builder is still the first layer; the lint is a backstop against
reaching past it for a connection, not a proof that every statement is scoped.

The exclusions are narrow and each carries its reason next to it in `.golangci.yml`:

| Path | Why |
| --- | --- |
| `internal/store/sql/` | The builder itself, the one place raw calls belong |
| `internal/store/migrations/` | Migrations create the tenant-owned tables; there is no scope over a table that does not exist yet |
| `internal/store/postgres/schema.go` | DDL, the RLS policies themselves, and monthly partition maintenance act on the schema, not on rows |
| `internal/store/{postgres,sqlite}/tx.go` | Transaction lifecycle, plus `set_config` and `SET LOCAL ROLE`; these install the scope every later statement runs under |
| `internal/store/postgres/listen.go` | `LISTEN` on a dedicated connection carries a channel name, no rows |
| `internal/store/sqlite/sqlite.go` | `PRAGMA journal_mode` at open, before any tenant is known, and `PRAGMA wal_checkpoint` at an embedded stop |
| `*_test.go` | Tests build ad-hoc unscoped queries on purpose, to prove the other layers hold |

**Request scoping.** In the HTTP layer, the tenant is resolved from the `Host` header before authentication
proceeds and is carried in the request context. Handlers receive a scope, not a tenant identifier they could
mistype. A token authenticates within one tenant; a token minted in one tenant cannot address another.

**Row-level security, on PostgreSQL.** Every tenant-owned table has RLS enabled and forced, with a policy
comparing `tenant_id` to `current_setting('tix.tenant_id')`. Each transaction sets that value with
`set_config(..., true)`, so it is transaction-local and cannot leak onto the next transaction that reuses the
connection. Migration creates an unprivileged `tix_app` role and every transaction enters it with
`SET LOCAL ROLE`, because forcing RLS covers the table owner but not a superuser or a role with `BYPASSRLS`.
Give the application a plain login role:

```sql
CREATE ROLE tix LOGIN PASSWORD '...';
CREATE DATABASE tix OWNER tix;
```

The first three layers apply to both engines. The fourth means that on PostgreSQL, a bug in the application layer
still does not produce a cross-tenant read, because the database itself refuses.

There is an isolation test suite: `just leak`. It starts a PostgreSQL container, because layer four only exists
on PostgreSQL and a run without one would skip it in silence, and it runs verbosely so the suite shows what it
proved rather than only that it exited zero.

## Choosing a tenant

Against a local database, `--tenant`, `TIX_TENANT`, the `tenant` configuration key and a context's `--tenant` all
select which tenant a command works in. The flag wins, then the environment, then the file.

```console
$ tix tenant create acme "Acme Corp"
$ tix --tenant acme project create web Web
$ tix project ls -o json | grep -o '"key":"[^"]*"'
"key":"default"
$ tix --tenant acme project ls -o json | grep -o '"key":"[^"]*"'
"key":"web"
$ TIX_TENANT=acme tix project ls -o json | grep -o '"key":"[^"]*"'
"key":"web"
```

`tix tenant use` makes the choice stick, so the flag is for exceptions rather than for every command:

```console
$ tix tenant use acme
reached tenant acme
$ tix project ls -o json | grep -o '"key":"[^"]*"'
"key":"web"
$ tix --tenant default project ls -o json | grep -o '"key":"[^"]*"'
"key":"default"
```

When the credential lists your memberships, the key is checked against them, as
[above](#several-tenants-from-the-command-line). Otherwise it is checked before it is written by opening the
target tenant and asking it who you are, because an actor is bound to one tenant and the tenant listing it
reads is scoped to it. Writing an unreachable key would leave every later command failing with an error that
names the wrong problem. Pass `--force` for the case where the tenant genuinely does not exist yet.

With a context current, the key is stored on that context rather than at the top level, because a context is
what pins the database or server the tenant lives in:

```sh
tix ctx add acme --db sqlite://~/.local/share/tix/tix.db --tenant acme --use
tix ctx use acme          # switches database and tenant together
tix tenant use other      # changes only the tenant, on the current context
```

Nothing else in the configuration file is touched: selecting a tenant writes the one key, so a database path
you were resolving from `XDG_DATA_HOME` or `TIX_DATABASE_DSN` keeps resolving from there afterwards.

Inside the terminal interface, `tix tui --tenant acme` starts in that tenant, and `tix tenant use` before
launching it has the same effect. `T` opens the tenant view mid-session, which shows the tenant in force and,
for a person in more than one tenant, lists their memberships with the role in each. Enter on one switches to
it when a credential for it is at hand: a context holding its token on the same server, or a database opened
directly. Without one the view names `tix login --tenant KEY` and the session stays where it was. A key can
still be typed; it is checked by opening a connection pinned to it and asking who you are there, and a key
that cannot be reached is refused. Over SSH the username picked the tenant, so the view lists the
memberships with the `ssh KEY@HOST` command that opens each instead of switching.

A switch inside the interface lasts for the session. Everything loaded from the previous tenant is dropped
(the project list, the open board, the event tail), because all of it belonged to that tenant, and the session
lands back on the project list of the new one. A lease this session was holding goes with it: a lease is held
in the tenant it was taken in, so it is not released by walking away from it and will expire on its own. The
status bar says so when it happens. Use `tix tenant use` to write the choice down for later runs.

Against a remote server the tenant comes from the credentials and the hostname, not from the client: a token
authenticates within the tenant it was minted in, and the `Host` header selects the tenant before any handler
runs. A client cannot ask a server for a tenant it does not hold a token for.

## Related

- [configuration.md](configuration.md) for contexts and the precedence rules
- [deployment.md](deployment.md) for running the server behind a proxy that preserves `Host`
- [scaling.md](scaling.md) for the PostgreSQL engine
