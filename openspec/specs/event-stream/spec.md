# event-stream Specification

## Purpose

Appends a durable event for every mutation in the mutation's own transaction, and lets a consumer resume from a cursor without gaps or duplicates.

## Requirements

### Requirement: Transactional event append

Every mutation SHALL append an event row in the same database transaction as the domain rows it changes. If the transaction rolls back, no event SHALL exist for it, and if the transaction commits, the event SHALL be durable.

#### Scenario: Commit produces an event

- **WHEN** a task is created successfully
- **THEN** exactly one task created event exists in the durable log for that task

#### Scenario: Rollback produces no event

- **WHEN** a mutation fails and its transaction rolls back
- **THEN** no event for that mutation exists in the durable log

#### Scenario: Events exist without a server

- **WHEN** a mutation is performed by a process writing directly to the database with no server running
- **THEN** the event is present in the log and is delivered to subscribers once a server is started

#### Scenario: Events survive process death

- **WHEN** the writing process exits immediately after a commit
- **THEN** the event remains in the log and is readable afterwards

### Requirement: Monotonic sequence cursor

Each event SHALL carry a sequence number that increases monotonically within a database and never repeats. The sequence number SHALL be the cursor used by every consumer to record its position.

#### Scenario: Ordering

- **WHEN** two mutations commit one after the other
- **THEN** the second event carries a strictly greater sequence number than the first

#### Scenario: Cursor resume

- **WHEN** a consumer records the sequence number of the last event it processed and later resumes from it
- **THEN** it receives every event with a greater sequence number and none it already processed

### Requirement: Event taxonomy

The system SHALL define a closed set of event types covering task created, task updated, task transitioned, task claimed, task released, task lease expired, task deleted, task starred, task unstarred, comment created, artifact created, dependency changed, tag changed, project changed, workflow changed, field definition changed, webhook delivery outcome, webhook redelivery, and import completed.

#### Scenario: Closed set

- **WHEN** a consumer subscribes with a filter naming an event type outside the defined set
- **THEN** the server responds with an error identifying the unknown event type

#### Scenario: Lease expiry

- **WHEN** a held lease is materialized as expired
- **THEN** a task lease expired event is emitted for that task

#### Scenario: Redelivery is its own type

- **WHEN** an operator replays a webhook delivery
- **THEN** a webhook redelivery event is emitted rather than a second webhook delivery event

### Requirement: Each mutation emits the event type that describes it

Each mutation SHALL emit the event type that describes it, and every type a mutation can emit SHALL be nameable in a subscription filter.

#### Scenario: Transition emits its own type

- **WHEN** a task moves from one workflow state to another
- **THEN** a task transitioned event is emitted rather than a generic task updated event

#### Scenario: Every emitted type is subscribable by name

- **WHEN** a consumer subscribes with a filter naming any type in the defined set, including webhook redelivery
- **THEN** the subscription is accepted and receives events of that type

#### Scenario: A star emits its own type

- **WHEN** an actor stars a task and later unstars it
- **THEN** a task starred event and then a task unstarred event are emitted, each carrying the task's ref and the acting actor, and neither is emitted for a star or unstar that changed nothing

### Requirement: Event payload shape

Every event SHALL carry a stable shape containing an event identifier, an event type, an occurrence timestamp, the tenant, the project where applicable, the subject type and subject identifier, the actor, and a type-specific payload.

#### Scenario: Required fields present

- **WHEN** any event is delivered to a subscriber
- **THEN** it contains an event identifier, type, occurrence timestamp, tenant, subject type, subject identifier, and actor

#### Scenario: Actor attribution

- **WHEN** an event results from an import
- **THEN** the actor is recorded as the system importer rather than the operator who started the import

#### Scenario: Shape stability

- **WHEN** the same event type is emitted from two different operations
- **THEN** both events carry the identical set of envelope fields

### Requirement: WebSocket endpoint

The server SHALL expose a WebSocket endpoint over which clients receive events. The client SHALL be able to send subscribe, unsubscribe, and ping messages, and the server SHALL be able to send subscribed, event, pong, and error messages.

#### Scenario: Subscribe acknowledged

- **WHEN** a client sends a subscribe message with a valid filter
- **THEN** the server replies with a subscribed message identifying the subscription before sending any event

#### Scenario: Unsubscribe

- **WHEN** a client sends an unsubscribe message for an active subscription
- **THEN** the server stops delivering events for that subscription while the connection remains open

#### Scenario: Ping and pong

- **WHEN** a client sends a ping message
- **THEN** the server replies with a pong message

#### Scenario: Malformed message

- **WHEN** a client sends a message that cannot be parsed or names an unknown message type
- **THEN** the server replies with an error message and keeps the connection open

### Requirement: Gap-free resume

A subscribe message MAY include a since sequence number. When present, the server SHALL replay every matching event with a greater sequence number from the durable log before delivering live events, in sequence order and without duplicates or gaps.

#### Scenario: Reconnect after disconnection

- **WHEN** a client reconnects and subscribes with the sequence number of the last event it received
- **THEN** it receives every matching event that occurred while it was disconnected, in order, before any newer live event

#### Scenario: Ordering across replay boundary

- **WHEN** a replay completes and live delivery begins
- **THEN** no event is delivered twice and no sequence number in the matching set is skipped

#### Scenario: Pruned history

- **WHEN** a client subscribes with a sequence number older than the oldest retained event
- **THEN** the server sends an error indicating the cursor is no longer available rather than silently skipping events

### Requirement: Subscription filters

A subscription SHALL support filtering by project and by event type, including subscribing to all projects or all event types. Only events matching the filter SHALL be delivered on that subscription.

#### Scenario: Project filter

- **WHEN** a client subscribes filtered to a single project
- **THEN** events for tasks in other projects of the same tenant are not delivered on that subscription

#### Scenario: Type filter

- **WHEN** a client subscribes filtered to task transitioned events only
- **THEN** task created events are not delivered on that subscription

#### Scenario: Multiple subscriptions on one connection

- **WHEN** a client holds two subscriptions with different filters on the same connection
- **THEN** each delivered event identifies the subscription it matched

### Requirement: Entitled fan-out

Events SHALL be delivered only to subscribers entitled to the event's tenant and holding the event subscribe scope. A subscriber SHALL NOT receive any event belonging to a tenant it is not entitled to.

#### Scenario: Cross-tenant isolation

- **WHEN** a mutation occurs in tenant A while a subscriber is connected for tenant B
- **THEN** that subscriber receives no event for the mutation

#### Scenario: Missing scope

- **WHEN** a client whose credential lacks the event subscribe scope sends a subscribe message
- **THEN** the server replies with an authorization error and delivers no events

#### Scenario: Project-restricted credential

- **WHEN** a client authenticated with a project-restricted token subscribes to all projects
- **THEN** only events for the permitted project are delivered

### Requirement: An event about an administrative object needs the scope that reads it

An event whose subject is an administrative object SHALL additionally require the scope that reads that object over the API. Administrative subjects are users, memberships, sessions, API tokens, SSH keys, tenants, domains, connections, webhook endpoints, webhook deliveries, and sync sources. Events describing ordinary work SHALL require the event subscribe scope alone.

#### Scenario: Administrative subject without its scope

- **WHEN** a credential holding only the event subscribe scope is connected and a user is created
- **THEN** that subscriber receives no event for the creation, because the same credential is refused the user over the API

#### Scenario: Ordinary work needs no further scope

- **WHEN** a credential holding only the event subscribe scope is connected and a task is created
- **THEN** that subscriber receives the event

### Requirement: Connection lifecycle

The server SHALL send periodic pings to detect dead connections, SHALL close a connection that fails to respond within a configured timeout, and SHALL release the subscription state of a closed connection.

#### Scenario: Server ping

- **WHEN** a connection has been idle for the configured ping interval
- **THEN** the server sends a ping to that connection

#### Scenario: Unresponsive client

- **WHEN** a client does not respond to a server ping within the configured timeout
- **THEN** the server closes the connection and discards its subscriptions

#### Scenario: Slow consumer

- **WHEN** a client cannot keep up with the rate of matching events
- **THEN** the server closes that connection with an error rather than buffering without bound, and the client can resume from its last sequence number

### Requirement: Authentication at upgrade

The server SHALL resolve the tenant from the Host header and authenticate the caller at WebSocket upgrade time using the same checks the REST API applies. An unauthenticated or cross-tenant upgrade SHALL be refused before the connection is established.

#### Scenario: Unauthenticated upgrade

- **WHEN** an upgrade request arrives without a valid credential while authentication is required
- **THEN** the upgrade is refused with an unauthenticated error and no WebSocket connection is established

#### Scenario: Cross-tenant credential

- **WHEN** an upgrade request presents a token for a tenant other than the one resolved from the Host header
- **THEN** the upgrade is refused

#### Scenario: Same checks as REST

- **WHEN** a credential that is rejected by the REST API is presented at upgrade
- **THEN** the upgrade is rejected with the same error code

### Requirement: Direct database subscription

A subscriber that reads the event log over a direct database connection with no server SHALL observe only committed events and SHALL observe each one within a bounded latency after its commit.

A commit made by the same process SHALL be observed without waiting for the poll. A commit made by
another process SHALL be observed within the poll interval, and SHALL be observed without any
coordination between the two processes.

#### Scenario: Only committed events

- **WHEN** a transaction is open and uncommitted
- **THEN** a direct database subscriber observes none of its events until the transaction commits

#### Scenario: Bounded latency

- **WHEN** a mutation commits while a direct database subscriber is running
- **THEN** the subscriber observes the event within the configured maximum wake-up interval

#### Scenario: A commit in the subscriber's own process is not delayed by the poll

- **WHEN** a mutation commits in the same process as a direct database subscriber
- **THEN** the subscriber observes the event in a small fraction of the poll interval

#### Scenario: Another process writes

- **WHEN** a separate process commits a mutation to the same database
- **THEN** the direct database subscriber observes that event without any coordination between the two processes

#### Scenario: Resume is gap-free on the direct path too

- **WHEN** a direct database subscriber resumes from the sequence number of the last event it handled, after events were committed while it was not subscribed
- **THEN** it receives every matching event committed in between, in order and once each, exactly as the served path delivers them

#### Scenario: Pruned cursor on the direct path

- **WHEN** a direct database subscriber subscribes with a sequence number older than the oldest retained event
- **THEN** it is given an error indicating the cursor is no longer available, rather than being handed the oldest surviving event as though nothing were missing

### Requirement: Event stream delivery guarantee is stated

The delivery guarantee SHALL be documented as at-least-once with a cursor, not exactly-once, on every surface that exposes the stream. Each delivered event SHALL carry the sequence number a consumer records to resume, and the surface SHALL accept that number as a resume point.

#### Scenario: The cursor is readable from every output

- **WHEN** an event is rendered in the human-readable stream format or in a structured format
- **THEN** its sequence number is present in the output, so a consumer can record its position without a second request

#### Scenario: Structured output is self-sufficient

- **WHEN** an event is rendered in a structured format
- **THEN** it carries its sequence number, identifier, tenant, type, actor, subject type and identifier, timestamp and full payload, so a consumer never has to query for what the event already knows

#### Scenario: Duplicates are possible and documented

- **WHEN** a consumer resumes from a cursor at or before an event it already handled
- **THEN** that event is delivered again, and the documented guarantee says so rather than implying exactly-once delivery

### Requirement: Live coverage exists before a connection is acknowledged

A server SHALL establish the live coverage floor for a tenant's event stream before it acknowledges the
connection that caused that stream to start. An event committed after the connection is registered SHALL be
delivered to that connection, either by the replay of the durable log or by the live stream, and SHALL NOT
fall between them.

#### Scenario: An event committed in the handover still arrives

- **WHEN** an event is committed after a tenant's first connection has been registered but before its
  reader has begun reading
- **THEN** the subscriber receives that event

#### Scenario: Replay and live delivery meet without a gap

- **WHEN** a subscriber resumes from a cursor and events are committed continuously across the handover
  from replay to live delivery
- **THEN** it receives every event above its cursor, in sequence order, with none missing

#### Scenario: A reader that cannot take its cursor does not hold the tenant

- **WHEN** the coverage floor for a tenant cannot be read because the database is unavailable
- **THEN** the failure is logged, no reader is recorded as running for that tenant, and the next connection
  starts a fresh one

### Requirement: A lease expiry that reverts a status announces the transition

When a lease expiry reverts a task's status because the workflow state it was in carries
`revert_on_lease_expiry`, the system SHALL emit a task transitioned event for that move in addition to the
task lease expired event, in the same transaction as the row it describes.

#### Scenario: One action leaves one audit entry

- **WHEN** a reverting expiry is swept
- **THEN** the audit log holds one entry for that task under the lease expiry action and none under the transition action

### Requirement: A transition caused by a lease expiry has the ordinary shape and names its reason

The task transitioned event SHALL carry the state the task left, the state it reached and the task's human
reference, in the same payload shape every other transition uses, so a consumer already handling
transitions needs no case of its own for this one. It SHALL additionally name the lease expiry as the
reason, so a consumer that wants to tell a sweep apart from a person's transition can.

#### Scenario: The transition says where the task went and why

- **WHEN** a reverting expiry is swept
- **THEN** the task transitioned event names the state left, the state reached, the task's reference, and the lease expiry as the reason

### Requirement: An expiry that reverts nothing announces no transition

An expiry that reverts nothing SHALL emit the task lease expired event alone. A task whose state carries
no revert rule did not move, and a transition event naming the state it is already in would have to be
filtered by every consumer.

#### Scenario: An expiry that moves nothing announces no transition

- **WHEN** a held lease expires on a task in a state that does not revert on lease expiry
- **THEN** a task lease expired event is emitted and no task transitioned event is

### Requirement: Transition events alone reproduce the status a sweep leaves

A consumer that rebuilds task status from task transitioned events alone SHALL arrive at the status the
task actually holds after a sweep. Announcing the change only as a field inside another event type's
payload does not satisfy this: a consumer that does not read that field cannot be told by the stream that
it has missed a status change.

#### Scenario: A reverting expiry is visible to a transition consumer

- **WHEN** a held lease expires on a task in a state that reverts on lease expiry, and the sweeper clears it
- **THEN** a task transitioned event is emitted for that task alongside the task lease expired event
- **AND** a consumer applying only task transitioned events holds the task in the state it was reverted to

### Requirement: The lease expired event keeps naming the reverted state

The expiry event SHALL keep naming the state the task was reverted to, so consumers already reading it
are not broken.

#### Scenario: The expiry event is unchanged for its existing readers

- **WHEN** a reverting expiry is swept
- **THEN** the task lease expired event still names the state the task was reverted to

### Requirement: A commit wakes a subscriber

A committed event SHALL reach a subscriber without waiting for the next poll, whenever the engine can
announce the commit to that subscriber. The announcement SHALL be an optimisation over the poll and
never a replacement for it: a subscriber SHALL keep an independent timer, and an announcement that is
lost, coalesced, delayed or never made SHALL cost latency until that timer fires and SHALL NOT cost an
event.

#### Scenario: A commit is delivered long before the poll would fire

- **WHEN** an event is committed while a subscriber is idle and the engine can announce the commit
- **THEN** the subscriber receives the event in a small fraction of the poll interval

#### Scenario: A lost announcement costs latency and not an event

- **WHEN** an event is committed and no announcement reaches the subscriber
- **THEN** the subscriber receives the event on its next poll, in order and exactly as it would have without any announcement

#### Scenario: A transaction that appended no events announces nothing

- **WHEN** a transaction that changed domain rows but appended no event commits
- **THEN** no subscriber is woken by it

#### Scenario: A subscription is ready before it is returned

- **WHEN** a caller subscribes and commits an event immediately afterwards, with no wait in between
- **THEN** that commit wakes the subscriber, because the subscription was already established when the subscribe call returned

#### Scenario: An announcement does not cross tenants

- **WHEN** an event is committed for one tenant while a subscriber is watching another
- **THEN** that subscriber is not woken by the commit

### Requirement: The poll interval stays the worst case for delivery

The poll interval SHALL remain the stated worst case for delivery, so the latency a deployment is
promised does not depend on a notification arriving.

#### Scenario: A subscriber that is given no announcement channel behaves as before

- **WHEN** a subscriber runs against an engine or a deployment that announces nothing
- **THEN** it polls at its configured interval and delivers every event in sequence order

### Requirement: Waking a subscriber changes no delivery guarantee

Waking a subscriber SHALL NOT change the order events are delivered in, the resume guarantee a cursor
carries, or the retry behaviour of a subscriber whose reads are failing.

#### Scenario: Ordering and resume are unchanged by the wake

- **WHEN** events are committed in quick succession and a subscriber is woken by each
- **THEN** it receives them in strictly increasing sequence order, with no duplicate and no gap, and can resume from any of their sequence numbers

### Requirement: A spawned occurrence is announced like any created task

The next occurrence of a recurring task SHALL be announced by an ordinary `task.created` event, written in
the transaction that finished its predecessor, whose payload SHALL carry `recurs_from`, the predecessor's
reference. The predecessor's `task.transitioned` event SHALL carry `next`, the successor's reference.

#### Scenario: Subscriber sees both

- **WHEN** a recurring task is finished while a subscriber is watching
- **THEN** the subscriber receives the `task.transitioned` event naming `next` and a `task.created` event naming `recurs_from`

### Requirement: Arranging a view emits its own event

Every change to a reader's group preferences SHALL write an audit entry and emit a `view.arranged`
event in the same transaction, carrying the view and the groups changed, and SHALL write neither
when it changed nothing. `view.arranged` SHALL be nameable in a subscription filter.

#### Scenario: Hiding a column emits view.arranged

- **WHEN** an actor hides the `done` column of the board
- **THEN** a `view.arranged` event naming the view `board` and the group `done` is emitted

#### Scenario: A change that changes nothing is silent

- **WHEN** an actor hides a column that is already hidden
- **THEN** no event and no audit entry are written

### Requirement: A copy announces itself as a created task

Each task a copy creates SHALL emit `task.created` whose payload carries `copied_from` with the
source's reference, so an existing subscriber sees a copy as the new task it is.

#### Scenario: Subscriber sees the copy

- **WHEN** a subscriber is watching and OPS-3 is copied to WEB
- **THEN** it receives `task.created` for the WEB task with `copied_from: OPS-3`

### Requirement: Saved filter events

The event vocabulary SHALL include `filter.saved`, `filter.updated` and `filter.deleted`, each with
subject type `filter` and a payload naming the filter and whether it is shared.

#### Scenario: Saving emits an event

- **WHEN** a reader saves a filter
- **THEN** one `filter.saved` event is emitted in the same transaction as the row and its audit entry

### Requirement: Inbox changes emit inbox.updated

A change that creates inbox items SHALL emit one `inbox.updated` event in its transaction whose
payload `recipients` lists the actor identifiers that received an item. Marking items read or
unread, and changing mutes, SHALL emit `inbox.updated` naming the actor. `inbox.updated` SHALL be
nameable in a subscription filter.

#### Scenario: A comment that notifies two people

- **WHEN** a comment creates items for bob and carol
- **THEN** the stream carries `comment.added` and one `inbox.updated` whose recipients are bob and carol

### Requirement: Snoozing is on the event stream

The event vocabulary SHALL include `task.snoozed` with the task reference, the wake time and the
snoozing actor; `task.unsnoozed` with the reference; and `task.woke` with the reference and the
wake time that passed.

#### Scenario: Subscriber sees a snooze and the wake

- **GIVEN** a subscriber to `task.*`
- **WHEN** OPS-3 is snoozed until 10:00 and a wake pass runs at 10:01
- **THEN** the subscriber receives `task.snoozed` and then `task.woke` for OPS-3

### Requirement: Template events

Saving, editing and deleting a template SHALL emit `template.updated` with the template's
identifier and name and the audit action in the payload. Using one SHALL emit `task.created`
per new task with the template's name in the payload.

#### Scenario: Delete emits

- **WHEN** a member deletes template "release"
- **THEN** one `template.updated` event with action `template.delete` is recorded

### Requirement: An event carries its channel without network detail

Every event SHALL carry its access channel's kind, origin, token ID and name and job, and SHALL NOT carry the client address, user agent, session reference, SSH key fingerprint, host or OS user.

#### Scenario: A token event

- **WHEN** the ci-agent token creates a project
- **THEN** the project.created event names the api channel and the token and carries no client address

#### Scenario: The live tail filters by channel

- **WHEN** the terminal activity view is filtered with via:mcp
- **THEN** only events made over MCP are drawn

### Requirement: A delivered event names only tasks its subscriber may see

For a subscriber confined to one project, every event transport SHALL remove from an event's payload the fields that name a task outside that project: the dependency of `dependency.added` and of a removed dependency, the destination `ref` and `project` of a move, and `copied_from` of a copy and of a copied comment. The event SHALL still be delivered. Stored events and audit entries SHALL be unchanged.

#### Scenario: A pinned token watches a dependency added across projects

- **GIVEN** a token pinned to fin subscribes to events
- **WHEN** fin-2 is made to depend on secret-1
- **THEN** it receives `dependency.added` for fin-2 whose payload does not name secret-1

#### Scenario: The same dependency inside the project

- **WHEN** fin-2 is made to depend on fin-1
- **THEN** the pinned subscriber receives `dependency.added` with `depends_on: fin-1`

#### Scenario: An unconfined subscriber

- **WHEN** a subscriber who reads every project receives the event for fin-2 depending on secret-1
- **THEN** its payload names secret-1

### Requirement: A revoked credential stops receiving events within a second

The server SHALL re-check the credential an event stream was opened with on every ping, and before writing an event whenever the last check is more than one second old, and SHALL close the stream with a policy violation, writing no further event, when the credential is no longer valid or grants less than it did.

#### Scenario: Revoked between pings

- **WHEN** a stream's credential is revoked and an event matching its subscription is published before the next ping
- **THEN** the event is not written and the stream is closed with a policy violation

#### Scenario: A burst costs one check

- **WHEN** many events are written to a stream within one second of its last check
- **THEN** the credential is not looked up once per event
