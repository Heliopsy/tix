# Documentation

Guides for using and operating tix. [`openspec/`](../openspec/) is the normative behaviour contract and the
[README](../README.md) is the front door. These pages sit between the two and explain how to use and run
tix.

`tix <command> --help` documents every flag, and `tix docs` emits the whole command tree as Markdown.

**New to tix, or helping someone who is?** Start with the getting-started skill,
[skills/tix-getting-started/SKILL.md](../skills/tix-getting-started/SKILL.md): it asks how the person wants to
use tix, explains instances, tenants, projects and workflows, and walks the setup for each interface and a first
task. The main [skills/tix/SKILL.md](../skills/tix/SKILL.md) is for an agent already working a queue.

## Guides

| Guide | Covers |
| --- | --- |
| [commands.md](commands.md) | Every command, grouped: tasks, administration, configuration and tooling |
| [features.md](features.md) | Statistics, theming, the actor directory, lease badges, completion, self-update, demo data |
| [agents.md](agents.md) | Claiming work, leases and lease tokens, `tix claim exec`, token scopes, exit codes, why a zombie cannot write |
| [workflows.md](workflows.md) | Custom state machines, transitions, terminal states, custom fields, what a custom field filter costs |
| [configuration.md](configuration.md) | Contexts, the five layers, `TIX_*` variables, per-directory discovery |
| [tenancy.md](tenancy.md) | Tenants, domains, roles, and how isolation is enforced |
| [access-levels.md](access-levels.md) | Task access levels and ceilings: the scale, how ceilings combine, what is hidden, agents, webhooks, the flag |
| [access-explain.md](access-explain.md) | Explaining an access decision: who may see or change a task or project, and which grant, ceiling, mode or token setting decided it |
| [feature-flags.md](feature-flags.md) | Feature flags per tenant: the server default, a tenant's own setting, who may change them, what clients read |
| [scim.md](scim.md) | SCIM 2.0 provisioning from Entra ID, Okta, Authentik or JumpCloud: the token, group roles, deactivation |
| [second-factor.md](second-factor.md) | TOTP per tenant and per surface, enrolment, recovery codes, the sealing key |
| [sso.md](sso.md) | Single sign-on per tenant: OIDC, GitHub and SAML providers, linking, password policy, break-glass |
| [api.md](api.md) | The HTTP API, the WebSocket event stream, and resuming with `since_seq` |
| [examples.md](examples.md) | One API client in curl, Python, TypeScript and Go: a task from creation to its events, conflicts included |
| [mcp.md](mcp.md) | `tix mcp`: the API as MCP tools for Claude Code and other clients, the overlay, scopes and destructive tools |
| [audit-log.md](audit-log.md) | The audit log: what an entry records, the access channel of every change, what is never stored |
| [filtering.md](filtering.md) | The filter expression language: negation, weak matching, and what each engine does |
| [calendar.md](calendar.md) | Subscribing to your due dates from Google Calendar, Apple Calendar or Outlook, and what the feed carries |
| [caldav.md](caldav.md) | Your tasks as read-only to-do lists in Apple Reminders, tasks.org through DAVx5, Thunderbird or Evolution: app passwords, collections, what each field maps to |
| [scripting.md](scripting.md) | NDJSON everywhere, output formats, piping, exit codes |
| [web-ui.md](web-ui.md) | The browser interface: lease badges, multi-step moves, the directory, per-browser preferences |
| [tui.md](tui.md) | The terminal interface: the eighteen views, five keybinding schemes, the settings screen, what it does not do |
| [deployment.md](deployment.md) | Running `tix serve`, TLS, reverse proxies, the non-loopback bind guard |
| [deployment.md](deployment.md#containers) | The published container image: tags, what the image already decides, verifying the signature, Kubernetes |
| [deployment.md](deployment.md#the-terminal-interface-over-ssh) | Serving the terminal interface over SSH: enrolling keys, the username as tenant, enrolled and demo modes |
| [embedding.md](embedding.md) | Running tix inside an app with no server: the Go package, the C ABI, building the library per platform, loopback only |
| [scaling.md](scaling.md) | SQLite versus PostgreSQL, keyset pagination, partitioning, when to move |
| [import-export.md](import-export.md) | A project's tasks out as CSV, JSON, NDJSON or Markdown, and files from tix, Jira, GitHub, Trello or Linear in, with mapping |
| [migrating.md](migrating.md) | Importing from Jira and OpenProject, mapping files, snapshots, bundles |
| [shell-completion.md](shell-completion.md) | Installing completions for bash, zsh and fish |
| [troubleshooting.md](troubleshooting.md) | Common errors by their exact text: connecting, starting a server, signing in, leases, webhooks, updating |
| [upgrading.md](upgrading.md) | `tix update`, what the checksum proves, and what it refuses to replace |
| [theming.md](theming.md) | Tenant accents, built-in and custom themes, what is deliberately not themed |
| [statistics.md](statistics.md) | Throughput, lead time, ageing, and what the leaderboard actually counts |
| [testing.md](testing.md) | Running the suite, what a partial run announces, the coverage floors |
| [development.md](development.md) | Every `just` recipe, and what runs in a container |
| [specifications.md](specifications.md) | The normative OpenSpec contract, capability by capability |

## Where to start

- New to tix: [the getting-started skill](../skills/tix-getting-started/SKILL.md), then the guides below.
- Running an AI agent against tix: [agents.md](agents.md), then [scripting.md](scripting.md), or
  [mcp.md](mcp.md) for an MCP client.
- Building a queue view to replace a Jira filter: [filtering.md](filtering.md).
- Setting up a team: [configuration.md](configuration.md), [workflows.md](workflows.md),
  [deployment.md](deployment.md), and [scim.md](scim.md) to provision people from an identity provider.
- Running the published image, in a container or on Kubernetes: [deployment.md](deployment.md#containers).
- Coming from another tracker: [migrating.md](migrating.md).
- Building a client: [examples.md](examples.md) for a working one in four languages, then [api.md](api.md).
- Seeing your tasks in Apple Reminders, tasks.org, Thunderbird or Evolution: [caldav.md](caldav.md).
- Working in a terminal, or putting a team on a board over SSH: [tui.md](tui.md).
- Showing tix to somebody: `tix demo seed` and [web-ui.md](web-ui.md).
- Changing the code: [AGENTS.md](../AGENTS.md), then [testing.md](testing.md).

## Elsewhere

| Document | Contents |
| --- | --- |
| [openspec/specs/](../openspec/specs/) | The normative behaviour contract |
| [AGENTS.md](../AGENTS.md) | Coding standards and architecture invariants |
| [CONTRIBUTING.md](../CONTRIBUTING.md) | Build, test and pull request process |
| [CONTRIBUTORS.md](../CONTRIBUTORS.md) | Who helped, and how to get on the list |
| [CODE_OF_CONDUCT.md](../CODE_OF_CONDUCT.md) | What we expect of each other |
| [SECURITY.md](../SECURITY.md) | Reporting a vulnerability, and deployment notes |
