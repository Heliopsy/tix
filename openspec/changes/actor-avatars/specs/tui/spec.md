## ADDED Requirements

### Requirement: The terminal interface keeps monograms and points to the picture commands

The terminal interface SHALL NOT draw pictures, because a terminal cannot draw an image
reliably, and SHALL keep drawing names as text. Its exemption for the picture operations in the
capability registry SHALL name `tix account avatar set` and `tix account avatar rm`, which the
same SSH connection can run.

#### Scenario: The exemption names the commands

- **WHEN** the capability registry is read for `actor.avatar.set`
- **THEN** its terminal exemption names `tix account avatar set`
