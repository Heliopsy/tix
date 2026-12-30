## ADDED Requirements

### Requirement: Access explanations stay on the command line in the terminal

The terminal interface SHALL leave access explanations to `tix access explain`, which the same SSH
connection runs, and the capability registry SHALL record that exemption with its reason.

#### Scenario: The registry records the reason

- **WHEN** the parity tests read the access.explain operation
- **THEN** it carries a terminal exemption that is not a gap
