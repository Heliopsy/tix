# MCP tools

`tix mcp` serves the tix HTTP API to a [Model Context Protocol](https://modelcontextprotocol.io) client over
standard input and output. Every JSON operation of the API is one tool, generated at startup from the OpenAPI
document the binary carries ([api.md](api.md#openapi)), and every tool call is one request to a tix server with
your token. Nothing about a tool is written by hand except the few decisions in the overlay below, so a route
added to the API is a tool in the next release without anybody touching this command.

The CLI remains the complete interface. An agent that can run commands loses nothing by using it instead; see
[agents.md](agents.md) and the skill under `skills/tix`.

## Wiring it into a client

`tix mcp` talks to a running server and never opens a database. It reads the server and token the way every
other command does: `--server` and `--token`, `TIX_SERVER_URL` and `TIX_TOKEN`, or a context
([configuration.md](configuration.md)). Mint a token with only the scopes the agent needs:

```sh
tix token create mcp-agent --scope task:read --scope task:write --scope task:transition --scope task:claim --scope comment:write
```

Add `--require-claim` when the agent should change only tasks it has claimed. Its tools then refuse a move,
edit or delete of an unclaimed task with a `403` naming the claim to take, and `claim_task` with `start`
claims and moves in one call. See [agents.md](agents.md#running-ai-agents).

The browser's Connect an agent screen (`/connect`, [web-ui.md](web-ui.md#connect-an-agent)) shows every
snippet below already filled in with your server's address and a token it can issue for you. A test keeps
that screen and this page in step.

Every client registers it the same way: `tix` with the argument `mcp` as a stdio server, and the two variables
in its environment. Below, URL stands for your server's address, such as `https://tix.example.com`, and TOKEN
for the token you just minted. Any client not listed here that launches a stdio server takes the same command
and environment.

Startup asks the server who the token belongs to, so a token the server refuses ends the process with a
message on standard error before the client sees any tools. A missing server, a missing token or an address
nothing answers at does not: the tools are still listed and every call fails saying what is missing (see
[Without a server](#without-a-server)), and the same message goes to standard error at startup. A client
started from a desktop launcher may not see your shell's `PATH`; give it the absolute path to `tix` as the
command if it cannot start the server.

Only stdio is served. An HTTP transport would hand your token's authority to whoever reaches the port, and
`tix serve` is already the network surface, with its own authentication.

### Claude Code

From the command line ([docs](https://code.claude.com/docs/en/mcp)):

```sh
claude mcp add tix --env TIX_SERVER_URL=URL --env TIX_TOKEN=TOKEN -- tix mcp
```

Or in `.mcp.json` at the root of a project:

```json
{
  "mcpServers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Codex

From the command line ([docs](https://developers.openai.com/codex/mcp)):

```sh
codex mcp add tix --env TIX_SERVER_URL=URL --env TIX_TOKEN=TOKEN -- tix mcp
```

Or in `~/.codex/config.toml`, which the Codex CLI and IDE extension share:

```toml
[mcp_servers.tix]
command = "tix"
args = ["mcp"]

[mcp_servers.tix.env]
TIX_SERVER_URL = "URL"
TIX_TOKEN = "TOKEN"
```

### OpenCode

In `opencode.json` ([docs](https://opencode.ai/docs/mcp-servers/)). The command and its arguments are one
array, and the variables go under `environment`, not `env`:

```json
{
  "$schema": "https://opencode.ai/config.json",
  "mcp": {
    "tix": {
      "type": "local",
      "command": ["tix", "mcp"],
      "enabled": true,
      "environment": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Gemini CLI

In `.gemini/settings.json` in a project, or `~/.gemini/settings.json` for every project
([docs](https://geminicli.com/docs/tools/mcp-server/)). Gemini CLI starts stdio servers only in a folder you
have trusted:

```json
{
  "mcpServers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Claude Desktop

In `claude_desktop_config.json`, which is `~/Library/Application Support/Claude/` on macOS and `%APPDATA%\Claude\`
on Windows ([docs](https://modelcontextprotocol.io/docs/develop/connect-local-servers)). Quit and reopen the app
after editing it:

```json
{
  "mcpServers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Cursor

In `.cursor/mcp.json` in a project, or `~/.cursor/mcp.json` for every project
([docs](https://cursor.com/docs/context/mcp)):

```json
{
  "mcpServers": {
    "tix": {
      "type": "stdio",
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### VS Code

In `.vscode/mcp.json` in a workspace, for GitHub Copilot's agent mode
([docs](https://code.visualstudio.com/docs/agents/reference/mcp-configuration)). The top-level key is `servers`,
not `mcpServers`:

```json
{
  "servers": {
    "tix": {
      "type": "stdio",
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

`code --add-mcp` writes the same server to your user profile instead:

```sh
code --add-mcp '{"name":"tix","type":"stdio","command":"tix","args":["mcp"],"env":{"TIX_SERVER_URL":"URL","TIX_TOKEN":"TOKEN"}}'
```

### Zed

In Zed's `settings.json`, opened with `zed: open settings file` ([docs](https://zed.dev/docs/ai/mcp)):

```json
{
  "context_servers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Goose

In `~/.config/goose/config.yaml`, which is `%APPDATA%\Block\goose\config\config.yaml` on Windows
([docs](https://goose-docs.ai/docs/getting-started/using-extensions)). The variables go under `envs`:

```yaml
extensions:
  tix:
    name: tix
    type: stdio
    cmd: tix
    args: [mcp]
    enabled: true
    timeout: 300
    envs:
      TIX_SERVER_URL: "URL"
      TIX_TOKEN: "TOKEN"
```

### Cline

In `~/.cline/data/settings/cline_mcp_settings.json`, which the Cline CLI reads
([docs](https://docs.cline.bot/mcp/adding-and-configuring-servers)). In the VS Code extension, open MCP Servers,
then Configure MCP Servers, and add the same entry:

```json
{
  "mcpServers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### Kilo Code

In `kilo.json` in a project, or `~/.config/kilo/kilo.json` for every project
([docs](https://kilo.ai/docs/automate/mcp/using-in-cli)). As in OpenCode, the command and its arguments are one
array and the variables go under `environment`:

```json
{
  "mcp": {
    "tix": {
      "type": "local",
      "command": ["tix", "mcp"],
      "enabled": true,
      "environment": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

### OpenHands

From the command line of the OpenHands CLI ([docs](https://docs.openhands.dev/openhands/usage/cli/mcp-servers)).
Upstream no longer maintains that CLI. The server's command goes before `--` and its arguments after it:

```sh
openhands mcp add tix --transport stdio --env TIX_SERVER_URL=URL --env TIX_TOKEN=TOKEN tix -- mcp
```

That writes `~/.openhands/mcp.json`, which you can also edit by hand:

```json
{
  "mcpServers": {
    "tix": {
      "command": "tix",
      "args": ["mcp"],
      "env": {
        "TIX_SERVER_URL": "URL",
        "TIX_TOKEN": "TOKEN"
      }
    }
  }
}
```

## Without a server

Registries and client setup screens start a server before anybody has configured it, to read its tools. So
`tix mcp` serves when it cannot connect, in three cases, and every tool call fails with a tool error instead
of reaching anything:

| Case | Each call answers |
| --- | --- |
| No server is configured, or the target is a local database | `precondition_failed`, naming `TIX_SERVER_URL` and `TIX_TOKEN` |
| A server is configured and no token is given | `unauthenticated`, naming the `tix ctx add` command that stores one |
| Nothing answers at the server's address at startup | `upstream`, naming the address |

The tools listed are the ones `tix mcp --list` reports as `exposed`: the overlay and `--allow-destructive`
apply, and scopes do not, because there is no token to read them from. That list is no secret. Every tool is
generated from the OpenAPI document, which any server hands out at `/api/v1/openapi.json` without a
credential, so it tells an unauthenticated client nothing it could not already read. Nothing about
authentication changes: no call is sent, and once the server and token are set every call carries the token
and the server checks it as it always does.

`tix mcp` does not reconnect. Set the server and token, then restart it, which most clients do when you
toggle the server off and on. A token the server refuses still stops `tix mcp` at startup with exit 5: that
is a credential somebody has to replace, and a list of tools would hide it.

In a container, `localhost` is the container, not your machine: point `TIX_SERVER_URL` at an address the
container can reach.

## Plugins, extensions and registries

The repository carries the files these clients and registries read, so each installs tix from
`Heliopsy/tix` with no copy kept anywhere else. None of them installs the `tix` binary: put it on `PATH` first
(`curl -fsSL https://tix.red/install.sh | sh`).

None of them carries a server address or a token either. The MCP server they start is `tix mcp` with no
settings of its own, so it uses your current context (`tix ctx add NAME --server URL --token TOKEN --use`,
[configuration.md](configuration.md)), or `TIX_SERVER_URL` and `TIX_TOKEN` where the client passes them
through. With neither it still starts, and every call says what is missing ([Without a server](#without-a-server)).

| Client or registry | Install | What it gets |
| --- | --- | --- |
| Claude Code | `/plugin install tix --marketplace Heliopsy/tix` | both skills and the MCP server |
| Codex | `codex plugin marketplace add Heliopsy/tix`, then `codex plugin add tix@heliopsy` | both skills and the MCP server |
| Gemini CLI | `gemini extensions install https://github.com/Heliopsy/tix` | both skills, the MCP server and a context file |
| Any skills installer | `npx skills add Heliopsy/tix` | both skills |
| MCP Registry | `io.github.Heliopsy/tix` | the container image run as `tix mcp` |

On older Claude Code, `claude plugin marketplace add Heliopsy/tix` and then `claude plugin install tix@heliopsy`
do the same. The plugin lives in `integrations/claude-code/tix`, which holds a copy of `skills/`, so an install
copies a few files rather than the repository; Codex reads the same marketplace file,
`.claude-plugin/marketplace.json`. Codex hands an MCP server only a short list of environment variables, and
`TIX_TOKEN` is not on it, so under Codex the plugin's server reads your context.

Gemini CLI asks for the server address and the token when it installs the extension, and passes them to the
server as `TIX_SERVER_URL` and `TIX_TOKEN`, so enter both: an empty value set in the environment overrides the
one your context holds. It does not pass on a variable from your shell whose name contains `TOKEN`, so
`TIX_TOKEN` reaches the server only through that setting. The extension's manifest is
`gemini-extension.json` at the root of the repository.

The MCP Registry entry, `server.json`, runs the published image with your two variables:

```sh
podman run -i --rm -e TIX_SERVER_URL -e TIX_TOKEN ghcr.io/heliopsy/tix:VERSION mcp
```

Every release publishes it from the release workflow. `glama.json` lets the maintainers claim the Glama
listing.

<!-- TODO(owner): add the Glama score badge here and in the README once the listing is claimed. -->

## What becomes a tool

| Rule | Effect |
| --- | --- |
| Name | The operationId with dots as underscores: `task.create` is `task_create` |
| Description | The operation's description from the document, then its method and path |
| Input | One object: path parameters, query parameters and the JSON body's properties side by side; when a body property collides with a parameter, or the body is not an object, the body goes whole under `body`. Header parameters such as `Idempotency-Key` are not arguments: a tool call is not replayed from a queue, so the tools send no key |
| Result | The JSON response as text, and as structured content when it is an object; `204` is `{"status":"ok"}` |
| Error | A tool error carrying the API's envelope, `{"error":{"code":"not_found","message":"..."}}`, so a model reads the same kinds a script does ([scripting.md](scripting.md)) |
| Annotations | `GET` is read-only; `PUT` and `DELETE` are idempotent; destructive tools carry the destructive hint |

Operations that do not speak JSON are left out, whatever the overlay says. Use the CLI for those.

| Left out | Because it |
| --- | --- |
| `actor_avatar` | answers an image (`tix actor avatar`) |
| `bundle_export` | answers a bundle stream (`tix bundle export`) |
| `bundle_import` | reads a bundle stream (`tix bundle import`) |
| `calendar_read` | answers an iCalendar feed |
| `event_subscribe` | upgrades to the WebSocket event stream (`tix watch`) |
| `project_icon` | answers an image |
| `snapshot_export` | answers NDJSON (`tix export`) |
| `snapshot_import` | reads NDJSON (`tix import`) |
| `sso_saml_metadata` | answers SAML metadata XML (`tix tenant sso metadata`) |
| `tenant_icon` | answers an image |

`tix mcp --list` prints every operation, its tool name, the scope it needs and what became of it, without
contacting a server. `-o json` makes it a table a script can read.

```text
$ tix mcp --list -o json | jq -r '.[] | [.tool, .state] | @tsv' | head -4
actor_list      exposed
actor_show      exposed
api_spec        hidden
artifact_list   exposed
```

## Scopes and destructive tools

Three rules decide which tools a session is offered, on top of the overlay.

- **Scope.** A tool whose scope the token does not hold is not listed. The server would refuse the call anyway;
  listing it would only spend the model's attention on a tool it cannot use. The scopes are read once, at
  startup, from `GET /api/v1/whoami`.
- **Destructive.** A tool that deletes or cannot be undone is left out unless `--allow-destructive` is given or
  the overlay enables it. Every `DELETE` is destructive unless the overlay says otherwise, and the overlay marks
  the few that are not deletes but lose data all the same: `task_bulk`, `claim_reclaim`, `retention_prune`,
  `housekeeping_run` and `task_import`, which can create or overwrite hundreds of tasks in one call. It marks the
  global admin tools that hand out authority the same way: `tenant_create`, `global_admin_grant`,
  `tenant_user_create` and `tenant_user_update`. A model that is wrong about one task should cost one task, not a
  project.
- **Global admin.** A global admin tool needs the token to name `global:admin` and the server to report the actor
  as a global admin when `tix mcp` starts; `*` does not carry it. See [tenancy.md](tenancy.md#global-admins).

An agent adding a handful of tasks creates each one with the task create tool rather than asking for the
import; the import's description says so.

A token without `task:delete` is never offered `task_delete`, with or without the flag.

## The overlay

`internal/mcp/overlay.yaml` ships in the binary and holds the decisions the document cannot make. `--overlay
PATH` lays a file of your own over it, field by field, so one entry can change one thing:

```yaml
operations:
  task.delete:
    enable: true          # offer it without --allow-destructive
  task.show:
    name: show_task       # rename the tool
    description: Show one task by its ref, such as infra-42.
  audit.list:
    hide: true
    reason: the agent has no business reading the audit log
```

| Key | Meaning |
| --- | --- |
| `hide` | Leave the operation off the tool list. Needs a `reason`. |
| `reason` | Why it is hidden, or why its destructive marking departs from its method. |
| `name` | The tool name, instead of the one derived from the operationId. |
| `description` | The tool description, instead of the document's. |
| `destructive` | Mark the tool destructive or not. A departure from the method's default needs a `reason`. |
| `read_only` | Mark a tool that only reads although its method is not `GET`, such as `task.export`. Needs a `reason`. |
| `enable` | Offer a destructive tool without `--allow-destructive`. |
| `hide_params` | Optional parameters to leave out of the input, such as `format` on `task.list`, which would ask for CSV. |

An overlay naming an operation the API does not have, an unknown key, a hidden operation without a reason, a
tool name two operations share, or a name outside `[A-Za-z0-9_-]` stops `tix mcp` with exit 2 before it serves
anything.

## Exit codes

| Code | Meaning |
| --- | --- |
| 0 | the client closed the session |
| 2 | the overlay is invalid |
| 5 | the server refused the token |
