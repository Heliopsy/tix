## ADDED Requirements

### Requirement: The MCP server is described for the official registry

The repository SHALL carry a `server.json` naming the server `io.github.Heliopsy/tix`, valid against the MCP
Registry schema it declares, whose OCI package is the release image at the release version. The image SHALL
carry the label `io.modelcontextprotocol.server.name` with that same name. CI SHALL validate the file.

#### Scenario: The file drifts from the schema

- **WHEN** `server.json` gains a field the schema does not allow
- **THEN** CI fails naming the file

### Requirement: A release publishes the MCP server to the registry

After the release image is pushed, the release workflow SHALL publish `server.json` to the MCP Registry,
authenticating with GitHub Actions OIDC and no stored secret. A version the registry already holds SHALL be
skipped with a notice rather than failing the release.

#### Scenario: The workflow runs again for a published version

- **WHEN** the publish job runs for a version the registry already lists
- **THEN** it reports that the version exists and succeeds without publishing

### Requirement: Agent client manifests ship in the repository

The repository SHALL carry a Claude Code plugin manifest and marketplace that install both skills and the MCP
server, a Gemini CLI extension manifest with a context file, and a Glama claim file. Release-please SHALL bump
every version these files and `server.json` carry, so each names the release it ships in.

#### Scenario: A release is cut

- **WHEN** release-please opens a release pull request for a new version
- **THEN** `server.json`, the plugin manifest and the extension manifest carry that version
