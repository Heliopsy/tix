## ADDED Requirements

### Requirement: Feature flag commands

The CLI SHALL offer `tix tenant feature ls REF`, `tix tenant feature set REF NAME on|off` and
`tix tenant feature unset REF NAME`, with `features`, `flag` and `flags` as aliases of `feature`.
`ls` SHALL show each flag's name, stage, whether it is on and where that value comes from.

#### Scenario: A value other than on or off is refused

- **WHEN** a person runs `tix tenant feature set default NAME maybe`
- **THEN** the command exits with the usage code and nothing changes
