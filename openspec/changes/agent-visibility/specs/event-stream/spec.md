## ADDED Requirements

### Requirement: Events follow the subscriber's visibility mode

No live stream, poll, replay or in-process subscription SHALL deliver an event about a task the subscriber's
visibility mode does not admit, judged by the task as it stands at delivery.

#### Scenario: An assigned subscriber

- **WHEN** an agent under `assigned` is subscribed and an unassigned task changes
- **THEN** the agent is not sent the event, and is sent the events of its assigned tasks
