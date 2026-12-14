# Tasks

## 1. Spec

- [x] 1.1 Proposal and delta specs; `just spec` passes

## 2. MCP without a connection

- [x] 2.1 `cmd/mcp_test.go`: stdio MCP client tests for no server, no token, an unreachable server and a
  refused token, watched failing
- [x] 2.2 `internal/mcp.Unavailable` and `tix mcp` serving the `--list` plan when it cannot connect
- [x] 2.3 `docs/mcp.md` startup, offline tool set and exit codes

## 3. Skills

- [x] 3.1 Front matter guard against the Agent Skills field list, watched failing; markers under `metadata`
- [x] 3.2 `skills/tix/SKILL.md` under 500 lines, detail moved into reference files, with a length guard
- [x] 3.3 Validated with `skills-ref`

## 4. Listing files

- [x] 4.1 `server.json`, its CI schema check, the image label and the release publish job
- [x] 4.2 `glama.json`, `.claude-plugin/marketplace.json` and the plugin in `integrations/claude-code/tix`
- [x] 4.3 `gemini-extension.json` and its context file
- [x] 4.4 `llms-install.md` and the 400x400 PNG logo
- [x] 4.5 Release-please bumps the versions the manifests carry, with a guard

## 5. Client docs

- [x] 5.1 Goose, Cline, Kilo Code and OpenHands in `docs/mcp.md`, the Connect an agent screen and its translations
