## ADDED Requirements

### Requirement: Picture operations reach MCP from the API description

Setting and removing a picture SHALL reach `tix mcp` as tools generated from the OpenAPI document,
like every other JSON route. Reading a picture SHALL be left out with the operations that do not
speak JSON, because it answers an image, and `docs/mcp.md` SHALL list it there.

#### Scenario: The tools list carries the picture changes

- **WHEN** `tix mcp --list` is run against the regenerated OpenAPI document
- **THEN** it lists the operations that set and remove an actor's picture, and not the one that reads it
