## ADDED Requirements

### Requirement: tix signup

`tix signup --email ADDRESS --password -` SHALL create an account on the server the CLI targets through the
sign-up operation, with optional `--handle` and `--name`, and print the answer. Where sign-up is not offered it
SHALL exit with the not found code.

#### Scenario: Sign-up off

- **WHEN** `tix signup` runs against a server with sign-up off
- **THEN** it exits 3 and creates nothing
