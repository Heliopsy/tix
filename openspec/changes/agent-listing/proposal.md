# Agent and MCP listings

## Why

Registries and agent clients cannot pick tix up today. `tix mcp` exits when no server is configured or no token
is given, so a registry that starts it in a sandbox to read its tools (Glama, and the checks of the lists that
rely on Glama) sees a dead server. The skills carry `version` and `verified-against` as top-level front matter
keys, which the Agent Skills reference validator and claude.ai refuse, and the main skill is twice the
recommended length. Nothing in the repository describes tix to the official MCP Registry, Claude Code or Codex
plugin marketplaces, or the Gemini CLI extension gallery.

## What changes

- `tix mcp` answers `initialize` and `tools/list` without a connection: with no server configured, no token
  given, or a server it cannot reach at startup, it lists the tools `tix mcp --list` reports as exposed and
  every call fails with a tool error naming what is missing. Nothing reaches a server. A token the server
  refuses still stops it with exit 5. No server configured is no longer exit 2.
- The offline tool set is the overlay and destructive plan without a token's scopes. Every tool definition
  comes from the OpenAPI document a server hands out at `/api/v1/openapi.json` without a credential, so the
  list discloses nothing an unauthenticated client cannot already read.
- Both skills keep only specification keys at the top of their front matter; `version` and
  `verified-against` move under `metadata` as strings. The main skill moves detail into reference files so the
  loaded file stays under 500 lines, with no content dropped.
- New listing files: `server.json` for the MCP Registry, validated in CI and published from the release
  workflow over GitHub Actions OIDC, skipping a version already published; the
  `io.modelcontextprotocol.server.name` label on the image; `glama.json`; `.claude-plugin/plugin.json` and
  `.claude-plugin/marketplace.json`; `gemini-extension.json` with its context file; `llms-install.md`; a
  400x400 PNG logo. Release-please bumps the versions they carry.
- `docs/mcp.md` and the Connect an agent screen gain Goose, Cline, Kilo Code and OpenHands.

## Impact

- Specs: `mcp-server`, `agent-skill`, `distribution`.
- Code: `cmd/mcp.go`, `internal/mcp`, `internal/onboard`, `internal/handoff`, the connect screen strings.
- CI: a `server.json` schema check; the release workflow gains an MCP Registry publish job.
- The tix.red site mirror reads `version` and `verified-against` from the skill front matter and has to
  accept them indented under `metadata`.
