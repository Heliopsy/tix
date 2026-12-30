## ADDED Requirements

### Requirement: Instance provider commands

The CLI SHALL offer `tix global-admin sso ls|show|add|edit|rm` for instance providers and
`tix tenant sso instance ls|opt-in|opt-out` for a tenant's opt-ins, `opt-in` taking `--role-map`,
`--project-map`, `--default-role`, `--auto-create`, `--trust-mfa`, `--allowed-domain` and `--enabled`.

#### Scenario: Opting in from the command line

- **WHEN** a tenant admin runs `tix tenant sso instance opt-in corp --project-map eng=WEB:member`
- **THEN** the tenant is opted in with that project mapping
