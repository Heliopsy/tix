# tix

<!-- Badge markup and link tables are naturally long; wrapping them helps nobody. -->
<!-- markdownlint-disable MD013 -->
<table>
  <tr>
    <th>CI</th>
    <th>Code</th>
    <th>OpenSpec</th>
    <th>Security</th>
  </tr>
  <tr>
    <td>
      <a href="https://github.com/heliopsy/tix/actions/workflows/ci.yaml"><img src="https://github.com/heliopsy/tix/actions/workflows/ci.yaml/badge.svg" alt="CI"></a><br>
      <a href="https://github.com/heliopsy/tix/actions/workflows/release.yaml"><img src="https://github.com/heliopsy/tix/actions/workflows/release.yaml/badge.svg" alt="Release"></a><br>
      <a href="https://github.com/heliopsy/tix/actions/workflows/codeql.yaml"><img src="https://github.com/heliopsy/tix/actions/workflows/codeql.yaml/badge.svg" alt="CodeQL"></a><br>
      <a href="https://github.com/heliopsy/tix/actions/workflows/scorecard.yaml"><img src="https://github.com/heliopsy/tix/actions/workflows/scorecard.yaml/badge.svg" alt="Scorecard"></a>
    </td>
    <td>
      <a href="https://github.com/heliopsy/tix/releases/latest"><img src="https://img.shields.io/github/v/release/heliopsy/tix" alt="Latest Release"></a><br>
      <a href="https://codecov.io/gh/heliopsy/tix"><img src="https://codecov.io/gh/heliopsy/tix/branch/main/graph/badge.svg" alt="codecov"></a><br>
      <a href="https://pkg.go.dev/github.com/heliopsy/tix"><img src="https://pkg.go.dev/badge/github.com/heliopsy/tix.svg" alt="Go Reference"></a><br>
      <a href="CONTRIBUTORS.md"><img src="https://img.shields.io/github/contributors/heliopsy/tix" alt="Contributors"></a>
    </td>
    <td>
      <a href="openspec/specs/"><img src="https://raw.githubusercontent.com/heliopsy/tix/gh-pages/badges/number_of_specs.svg" alt="Specs"></a><br>
      <a href="openspec/specs/"><img src="https://raw.githubusercontent.com/heliopsy/tix/gh-pages/badges/number_of_requirements.svg" alt="Requirements"></a><br>
      <a href="openspec/changes/archive/2026-10-10-tix-v1/tasks.md"><img src="https://raw.githubusercontent.com/heliopsy/tix/gh-pages/badges/tasks_status.svg" alt="Tasks"></a><br>
      <a href="openspec/changes/"><img src="https://raw.githubusercontent.com/heliopsy/tix/gh-pages/badges/open_changes.svg" alt="Open Changes"></a>
    </td>
    <td>
      <a href="https://scorecard.dev/viewer/?uri=github.com/heliopsy/tix"><img src="https://api.scorecard.dev/projects/github.com/heliopsy/tix/badge" alt="OpenSSF Scorecard"></a><br>
      <a href="SECURITY.md"><img src="https://img.shields.io/badge/security-policy-blue.svg" alt="Security Policy"></a><br>
      <a href="LICENSE"><img src="https://img.shields.io/badge/License-AGPL%20v3-blue.svg" alt="License: AGPL v3"></a><br>
      <a href="CLA.md"><img src="https://img.shields.io/badge/CLA-required-lightgrey.svg" alt="CLA"></a>
    </td>
  </tr>
</table>
<!-- markdownlint-enable MD013 -->

Task management for everyone, from your own to-do list to a whole company's projects, in one binary.
People get boards, workflows, deadlines, comments and an inbox, in the browser, in the terminal and on the
phone. AI agents can work the same tasks in the same store: they get an atomic queue pop, a lease that returns
work when a worker dies, machine-readable output everywhere, and a durable event stream.

Every capability described below is built and tested, and the behaviour contract in
[`openspec/specs/`](openspec/specs/) is validated against it.

**New to tix, or helping someone who is?** Start with the getting-started skill,
[skills/tix-getting-started/SKILL.md](skills/tix-getting-started/SKILL.md). It asks how the person wants to use
tix (desktop or mobile app, browser, CLI, TUI, SSH or an AI agent), explains instances, tenants, projects and
workflows with one example, and walks the setup and a first task. Agents already set up use the main
[skills/tix/SKILL.md](skills/tix/SKILL.md).

**In an agent client,** Claude Code installs both skills and the MCP server in one step:

```text
/plugin install tix --marketplace Heliopsy/tix
```

Codex, Gemini CLI, `npx skills` and the MCP Registry are in
[docs/mcp.md](docs/mcp.md#plugins-extensions-and-registries).

## How it works

```text
$ tix task add "migrate the database" -o json   # after tix init: creates db, tenant and project
{"ref":"infra-42","title":"migrate the database","status":"todo", ...}

$ tix claim next --project infra -o json        # an agent grabs the next unblocked task
{"task":{"ref":"infra-42", ...},"lease_token":"...","lease_expires_at":"..."}

  → agent works, renewing the lease on a ticker
  → agent crashes
  → lease expires, task returns to the queue automatically, no supervisor involved
```

A worker that dies holding a task does not leave it stranded, and a zombie worker whose task was
re-claimed cannot overwrite the new holder's work, because renew, transition and release all require the
lease token minted at claim time.

## Why tix?

### For agent workflows

Existing trackers assume an interactive human. There is no atomic "give me the next unblocked task", no
lease that expires when a process dies, and no structured way to write a result back. An agent that
crashes holding a Jira ticket leaves it assigned and stalled until somebody notices.

tix starts from the assumption that a worker may be a process. Claiming is a compare-and-swap, so two
agents racing for the same task resolve correctly with no lock and no server. Every operation speaks
JSON and returns a meaningful exit code. Every mutation emits a durable event, so other workers can
subscribe and a reconnect resumes from a cursor without gaps.

### For humans

The same data, with a board, custom workflows, custom fields, dependencies, comments, history, and a personal
star that keeps the tasks you are watching at the top of your own listings, and the projects you work in at
the top of the projects screen and the sidebar (`tix project star`). The columns and lanes are yours to
arrange too: hide, star, collapse or move any of them from the three dots on its heading, kept with your
account so it follows you everywhere (`tix view`). A filter you use every day is saved under a name in the
sidebar, for you or the whole team (`tix filter`), My work lists what is yours by deadline (`assignee:me`),
and the sidebar remembers the last tasks you opened. A task copies into any project, subtasks and comments
included when you ask, instead of being typed twice, and a task you make again and again is saved once as a
template and created from it in one step (`tix template`). Tick rows on the task list to move, retag, assign,
star, copy or delete them in one go, and export any filtered list as CSV for a spreadsheet, or a whole
project as CSV, JSON, NDJSON or Markdown with the columns you pick (`tix export tasks`). Your due dates
show up in Google Calendar, Apple Calendar or Outlook through a private feed address you subscribe to once
(`tix calendar`, or Settings in the browser), and your tasks as to-do lists in Apple Reminders, tasks.org,
Thunderbird or Evolution over CalDAV, ticked off and edited from there (`tix dav`). A task you cannot move until later
snoozes out of every listing until then and comes back by itself. A fresh install needs no configuration:
one default workflow, no required fields, and `tix task add "buy milk"` works on a machine that has never
seen tix. A task can be typed in one line, `Fix login !high #auth @raj due:fri`, in the browser, the
terminal or `tix task add --parse`.

### For teams

Multi-tenant, with domains mapping to tenants, and global admins who create tenants with their first
admins and manage every tenant from the CLI, the API or the browser. Isolation does not depend on somebody remembering a
`WHERE` clause: queries are built by a scoped builder that cannot produce an unscoped statement, and a
lint rule forbids raw database calls. On PostgreSQL the same scoping is enforced a second time by
row-level security policies, applied to the connection when tix opens the database.

Bring people in with a single-use invite link instead of a password you have to pass on (`tix user
invite`, or the Users screen), or set one and require it to be changed at the first sign-in. An
operator can also let people sign themselves up into one tenant, as viewers by default, optionally only from
listed email domains (`auth.signup`, off unless turned on).

Single sign-on per tenant through any OpenID Connect provider (Keycloak, Authentik, Entra ID, Google, Okta),
GitHub, or a SAML 2.0 identity provider read from its metadata and reread on a schedule so certificate
rollovers just work, configured by the tenant's own admins
(`tix tenant sso add`, or the Single sign-on screen), in the browser, from the mobile app through the system
browser and, for OIDC and GitHub, with `tix login --sso`. A tenant can turn passwords off, with global admins
kept as the way back in.
See [docs/sso.md](docs/sso.md).

Provision people and groups from Entra ID, Okta, Authentik or JumpCloud over SCIM 2.0 (`tix tenant scim enable`).
Deactivating someone in the provider ends their sessions and stops their tokens and keys, and the provider's
groups map to roles. See [docs/scim.md](docs/scim.md).

## Access paths

One binary, one service layer, six ways in. The web UI is required to cover 100% of the CLI, enforced
by a test that fails the build when an operation lacks a binding.

| Path | Notes |
| ------ | ------- |
| CLI | UNIX-composable, `-o table\|json\|yaml\|ndjson`, `-o csv` for task listings, documented exit codes, works with zero configuration |
| TUI | Terminal board for interactive use, over the same service interface |
| HTTP API | `/api/v1`, keyset paginated, consistent error envelope |
| WebSocket | Subscribe to events, resume from a cursor after a reconnect |
| Web UI | Server-rendered, no JavaScript build step, works without JavaScript |
| MCP | `tix mcp` serves every JSON operation of the API as a tool, generated from its OpenAPI document |

## What else is in the binary

An inbox of mentions, assignments, comments and status changes, statistics, tenant theming, a ctrl+k
command palette and a live event stream in the browser, an actor directory, multi-step status moves, bulk
actions, CSV export, tasks that repeat when they are done, quick-add syntax, Markdown descriptions with
checklists you tick in place, tasks as to-do lists over CalDAV, per-browser dates, lease badges, shell
completion, self-update, seedable demonstration data, per-project roles with restricted projects for
people, agents and SCIM or single sign-on groups, and a QR code that connects the tix mobile app.
[docs/features.md](docs/features.md) describes each one and why it is there.

## Screenshots

The same store, three ways in. More in [screenshots/](screenshots/README.md).

| Command line | Terminal |
| --- | --- |
| [![Task list on the command line](screenshots/cli-task-list.png)](screenshots/cli-task-list.png) | [![Workflow board in the terminal](screenshots/tui-board.png)](screenshots/tui-board.png) |

| Browser, one lane per project | Browser, a task |
| --- | --- |
| [![Lanes view in the browser](screenshots/web-lanes.png)](screenshots/web-lanes.png) | [![Task detail in the browser](screenshots/web-task-detail.png)](screenshots/web-task-detail.png) |

## Quick start

```sh
tix init                       # a local database on this machine; or connect to a server:
# tix ctx add work --server https://tix.example.com --token "$TOKEN" --use
tix whoami                     # where commands go: the server, or the local database path
tix task add "buy milk"
tix task ls
tix claim next                 # an agent grabs the next unblocked task
tix serve                      # HTTP API, WebSocket and web UI on 127.0.0.1:8080
```

With nothing configured, tix asks on a terminal and refuses elsewhere rather than creating a local database by
itself; an existing database at the default path keeps working as before
([docs/configuration.md](docs/configuration.md#where-commands-go)). No configuration file is required. Every
setting also has a `TIX_*` environment variable and can come from a `.env` file, with precedence
`flags > env > .env > config > defaults`.

## Commands

Thirty-nine commands in three groups: working with tasks, administration, and configuration. The full
table is in [docs/commands.md](docs/commands.md); `tix <command> --help` documents every flag, and
`tix docs` emits the whole tree as Markdown.

## Install

```sh
curl -fsSL https://tix.red/install.sh | sh       # Linux and macOS
irm https://tix.red/install.ps1 | iex            # Windows PowerShell
go install github.com/heliopsy/tix@latest        # with a Go toolchain
```

The install script fetches the release archive for this system. Binaries are published per release, signed
with cosign, and `tix update` upgrades an install made this way ([docs/upgrading.md](docs/upgrading.md)).

For a server, the container image is the shorter path: it carries the database path, the bind address and the
subcommand, so there is nothing to configure to get a working one.

```sh
podman run -d -p 127.0.0.1:8080:8080 -v tix-data:/data \
  ghcr.io/heliopsy/tix:0.80.0  # x-release-please-version
```

`linux/amd64` and `linux/arm64` in one manifest list, on distroless as uid 65532 with no shell, and signed
keyless with cosign. Tags are the patch, the minor series and `latest`; there is deliberately no bare `:0`,
because before 1.0 a minor bump is where a break lands. [docs/deployment.md](docs/deployment.md#containers)
has the `cosign verify` invocation, the volume ownership trap a bind mount walks into, and a Kubernetes
manifest.

## Storage

| Engine     | Use                                                                                   |
|------------|---------------------------------------------------------------------------------------|
| SQLite     | Default. Local and single-user. Pure Go driver, so builds stay `CGO_ENABLED=0`        |
| PostgreSQL | Shared deployments. Adds row-level security, full-text search, partitioned retention  |

One schema and one migration path across both. SQLite is the default and needs nothing configured.
PostgreSQL needs a connection string, passed as `--db postgres://...` or set through `TIX_DATABASE_DSN`
or the config file.

The CLI runs against either engine, in one of two modes. Given a database it opens it directly and
executes the service code in process. Given a server URL instead, as `--server https://...` or
`TIX_SERVER_URL`, it calls a running `tix serve` over the HTTP API, which executes the same service
code there. Nothing else changes: the commands, the output and the exit codes are identical.

## Documentation

[docs/README.md](docs/README.md) is the index. The pages people reach for first:

| Document | Contents |
| ---------- | ---------- |
| [docs/agents.md](docs/agents.md) | Leases, lease tokens, `tix claim exec`, scopes and exit codes for agents |
| [docs/commands.md](docs/commands.md) | Every command, grouped |
| [docs/configuration.md](docs/configuration.md) | Contexts, the five layers, `TIX_*` variables, discovery |
| [docs/api.md](docs/api.md) | HTTP API and the WebSocket event stream |
| [docs/examples.md](docs/examples.md) | Calling the API from curl, Python, TypeScript and Go |
| [docs/mcp.md](docs/mcp.md) | `tix mcp`: the API as MCP tools, the overlay, scopes and destructive tools |
| [docs/deployment.md](docs/deployment.md) | `tix serve`, the container image, Kubernetes, TLS, proxies |
| [docs/sso.md](docs/sso.md) | Single sign-on per tenant: OIDC, GitHub and SAML, linking, turning passwords off |
| [docs/features.md](docs/features.md) | Statistics, theming, completion, self-update and the rest |
| [docs/specifications.md](docs/specifications.md) | The normative OpenSpec contract, capability by capability |

| | |
| --- | --- |
| [AGENTS.md](AGENTS.md) | Coding standards and architecture invariants |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Build, test and pull request process |
| [CONTRIBUTORS.md](CONTRIBUTORS.md) | Who helped, and how to get on the list |
| [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md) | What we expect of each other |
| [ROADMAP.md](ROADMAP.md) | What comes after v1, and the v1 seams that enable it |
| [SECURITY.md](SECURITY.md) | Reporting a vulnerability, and deployment notes |

## Development

```sh
just build     # bin/tix
just test      # race detector, shuffled
just check     # fast pre-push gate set
just ci        # the entire CI suite locally, in containers
```

Requires Go and [just](https://just.systems/); everything else runs in containers via podman, so
nothing needs installing on the host. [docs/development.md](docs/development.md) lists every recipe
and [CONTRIBUTING.md](CONTRIBUTING.md) covers the process.

## Licence

[AGPL-3.0](LICENSE). Contributions are accepted under the [CLA](CLA.md), which keeps the option of
offering tix under other terms in future.
