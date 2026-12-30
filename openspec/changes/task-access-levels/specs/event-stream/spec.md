## ADDED Requirements

### Requirement: Events keep their task's level

An event about a task SHALL carry that task's level, rewritten when the level changes. No live stream, poll or
replay SHALL deliver an event above the subscriber's ceiling, and a payload field naming another task above it
SHALL be removed.

#### Scenario: A subscriber below the level

- **WHEN** a `confidential` task changes and an `internal` subscriber is connected
- **THEN** the subscriber is not sent the event
