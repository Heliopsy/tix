## MODIFIED Requirements

### Requirement: Export authority

A task export SHALL require the `export` scope, and a token pinned to a project SHALL export only that
project. Another project SHALL be answered to it as not found, as a project that does not exist is.

#### Scenario: Pinned token

- **WHEN** a token pinned to INFRA with the export scope exports OPS
- **THEN** the export is refused as not found
