## ADDED Requirements

### Requirement: A revoked credential stops receiving events within a second

The server SHALL re-check the credential an event stream was opened with on every ping, and before writing an event whenever the last check is more than one second old, and SHALL close the stream with a policy violation, writing no further event, when the credential is no longer valid or grants less than it did.

#### Scenario: Revoked between pings

- **WHEN** a stream's credential is revoked and an event matching its subscription is published before the next ping
- **THEN** the event is not written and the stream is closed with a policy violation

#### Scenario: A burst costs one check

- **WHEN** many events are written to a stream within one second of its last check
- **THEN** the credential is not looked up once per event
