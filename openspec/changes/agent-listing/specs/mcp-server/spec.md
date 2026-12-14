## MODIFIED Requirements

### Requirement: A tool call is one HTTP request and only JSON operations are tools

A call SHALL be one HTTP request to the configured server with the configured token, and its result SHALL carry
the JSON response. An operation that does not read and answer JSON SHALL NOT be a tool.

#### Scenario: Working a queue through tools

- **WHEN** an MCP client calls `task_create` with a project and a title, then `task_list`, then `claim_next`
- **THEN** the task is created on the server, listed, and claimed with a lease token, each result carrying the
  API's JSON response

#### Scenario: A failing call

- **WHEN** a tool call is refused by the server
- **THEN** the result is a tool error carrying the API's error envelope with its code and message

#### Scenario: No server is configured

- **WHEN** `tix mcp` runs with a local database as its target
- **THEN** it serves without opening any database, and a tool call fails naming the missing server

## ADDED Requirements

### Requirement: Without a connection the tools are listed and every call fails

When no server is configured, no token is given, or the server cannot be reached at startup, `tix mcp` SHALL
still answer `initialize` and `tools/list`, offering the tools `tix mcp --list` reports as exposed, planned
without a token's scopes. Every tool call SHALL then fail with a tool error naming what is missing, and SHALL
send no request.

#### Scenario: A registry inspects the server

- **WHEN** a client starts `tix mcp` with nothing configured and lists its tools
- **THEN** it receives the tools `tix mcp --list` reports as exposed, destructive tools excluded
- **AND** calling `task_list` returns a `precondition_failed` tool error naming `TIX_SERVER_URL`

#### Scenario: A server but no token

- **WHEN** `tix mcp` runs with a reachable server and no token
- **THEN** it lists the tools, and calling `task_list` returns an `unauthenticated` tool error naming the
  `tix ctx add` command that stores a token, with no task data

#### Scenario: A server nobody answers at

- **WHEN** `tix mcp` runs with a server address where nothing listens
- **THEN** it lists the tools, and a call returns an `upstream` tool error naming the address

### Requirement: A refused token still stops the MCP server

A token the server refuses SHALL stop `tix mcp` with exit 5 before it serves, because it is a credential
somebody has to replace rather than one still to be supplied.

#### Scenario: A revoked token

- **WHEN** `tix mcp` runs against a server that refuses its token
- **THEN** it exits 5 with the server's message and lists no tools
