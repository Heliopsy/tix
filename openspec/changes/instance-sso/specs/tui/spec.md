## ADDED Requirements

### Requirement: Instance providers stay on the command line in the terminal

The terminal interface SHALL leave instance providers and opt-ins to `tix global-admin sso` and
`tix tenant sso instance`, which the same SSH connection runs, and the capability registry SHALL record
that exemption with its reason, as it does for tenant providers.

#### Scenario: The registry records the reason

- **WHEN** the parity tests read the instance provider operations
- **THEN** each carries a terminal exemption that is not a gap
