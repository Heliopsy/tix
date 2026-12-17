## ADDED Requirements

### Requirement: Picture operations are bound on every surface but the terminal

`actor.avatar.set`, `actor.avatar.remove` and `actor.avatar` SHALL be registry entries bound to
the CLI, HTTP and web. The terminal interface SHALL be exempted with the reason that a terminal
draws no image.

#### Scenario: The parity guard sees the picture operations

- **WHEN** the capability parity tests run
- **THEN** each picture operation names its CLI command, HTTP route and web route, and the terminal exemption
