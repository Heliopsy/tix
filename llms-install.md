# Installing the tix MCP server

These steps are for an AI agent setting up `tix mcp` for a user. `tix mcp` is a local stdio server that
serves the tix HTTP API as MCP tools. It needs the `tix` binary and a running tix server with an API token.

## 1. Install the binary

On Linux or macOS:

```sh
curl -fsSL https://tix.red/install.sh | sh
```

On Windows, in PowerShell:

```powershell
irm https://tix.red/install.ps1 | iex
```

With Go: `go install github.com/heliopsy/tix@latest`. Check it with `tix version`.

## 2. Ask the user for the server and a token

Ask the user for the address of their tix server, such as `https://tix.example.com`, and an API token. Do not
invent either. A user who has none can open `/connect` on their server in a browser, which issues a token and
shows the configuration below filled in. A user with the CLI already signed in can mint one:

```sh
tix token create mcp-agent --scope task:read --scope task:write --scope task:transition --scope task:claim --scope comment:write
```

The token is printed once. Its scopes decide which tools the server offers.

## 3. Register the server

Add this to the client's MCP settings, with URL and TOKEN replaced by the user's values:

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

If the client cannot find `tix`, use the absolute path that `command -v tix` prints as the command.

## 4. Check it

`tix mcp --list` prints every tool and whether it is offered, without contacting a server. Once the client has
started the server, call `task_list`. A tool error naming `TIX_SERVER_URL` or `tix ctx add` means the address
or the token did not reach the server: fix the settings and restart it. A server that exits at startup with
code 5 was given a token the tix server refuses.

The full reference, with snippets for other clients, is
[docs/mcp.md](https://github.com/Heliopsy/tix/blob/main/docs/mcp.md).
