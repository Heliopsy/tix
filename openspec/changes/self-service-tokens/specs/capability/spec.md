## ADDED Requirements

### Requirement: Agent operations reach every surface

The capability registry SHALL bind `agent.create` and `agent.owner` to the command line, HTTP and the browser, and SHALL record why the terminal interface does not reach them. `token.create`, `token.list` and `token.revoke` SHALL declare no single scope, because the service needs `token:admin` only for a token that is not the caller's or their agent's.

#### Scenario: The token operations declare no scope

- **WHEN** `token.create` is read from the registry
- **THEN** it declares no scope and records why the scope varies by input
