## ADDED Requirements

### Requirement: Renaming a handle is exempt from the terminal interface

The `actor.rename` operation SHALL bind the command line, HTTP and the browser, and SHALL record a terminal exemption whose reason names the command that does it over the same SSH connection.

#### Scenario: The registry records the exemption

- **WHEN** the registry is read for `RenameActor`
- **THEN** it binds `tix actor rename`, the PUT route and the actor screen, and exempts the terminal with a reason
