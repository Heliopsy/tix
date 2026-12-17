## ADDED Requirements

### Requirement: Renaming a handle reaches every surface

The `actor.rename` operation SHALL bind the command line, HTTP, the browser and the terminal's people view, and SHALL record as a terminal limitation that an agent, which has no terminal screen, is renamed with the command over the same SSH connection.

#### Scenario: The registry records the binding and its limit

- **WHEN** the registry is read for `RenameActor`
- **THEN** it binds `tix actor rename`, the PUT route, the actor screen and the people view, with a terminal limitation naming the command for agents
