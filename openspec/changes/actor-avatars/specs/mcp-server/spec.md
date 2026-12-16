## ADDED Requirements

### Requirement: Picture operations reach MCP from the API description

The picture routes SHALL reach `tix mcp` as tools generated from the OpenAPI document, like every
other JSON route, with removing a picture marked destructive as a DELETE is.

#### Scenario: The tools list carries the picture operations

- **WHEN** `tix mcp --list` is run against the regenerated OpenAPI document
- **THEN** it lists the operations that set, remove and read an actor's picture
