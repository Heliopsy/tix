## MODIFIED Requirements

### Requirement: Activity filtering in the terminal interface

The TUI SHALL offer a filter over its activity view and SHALL accept the same expression `tix audit ls --filter` accepts. Over the stored log the server SHALL answer the whole expression. On the live tail, offered only to a reader who may not read the audit log, the TUI SHALL refuse by name any term an event cannot answer rather than applying it as a term that matches nothing.

#### Scenario: The tail is narrowed

- **GIVEN** a reader on the live tail
- **WHEN** an activity filter expression is applied
- **THEN** only the events it accepts are drawn, and the events it hides remain in the tail rather than being discarded

#### Scenario: The filter is the shared one

- **WHEN** the same expression is given to the activity view and to `tix audit ls --filter`
- **THEN** both are parsed by one parser, so a key accepted by one is accepted by the other

#### Scenario: Project and time terms reach the server

- **GIVEN** a reader who may read the audit log
- **WHEN** they apply `project:WEB since:7d`
- **THEN** the view reads the log with that expression and draws what the server returns

#### Scenario: A term an event cannot answer is refused

- **GIVEN** a reader who may subscribe to events and may not read the audit log
- **WHEN** an expression carries a `source:` term
- **THEN** the interface refuses it and names `tix audit ls` as where source can be filtered

#### Scenario: A bad expression keeps the one in force

- **WHEN** an expression cannot be parsed
- **THEN** the error is shown, nothing is read, and the filter already applied keeps selecting

#### Scenario: The view says how much it is hiding

- **WHEN** a filter is in force
- **THEN** the status bar counts what it keeps: the matching entries read, or on the tail the events it keeps against those held

#### Scenario: A filter that hides everything blames itself

- **WHEN** the filter selects nothing
- **THEN** the view says nothing matches the filter, rather than saying the tenant is quiet

#### Scenario: The filter can be cleared

- **WHEN** the clear-filter key is pressed in the activity view
- **THEN** the filter is emptied and the whole log is read again

### Requirement: The stored history stays apart from the live event tail

The history view SHALL draw only what the store recorded, never an event the subscription delivered. The
activity view, for a reader who may read the audit log, SHALL draw stored entries only, and SHALL treat an
event as a reason to read the log again rather than as a line of its own.

#### Scenario: The live tail and the stored log stay apart

- **WHEN** a session has seen a live event and the store holds an older entry
- **THEN** the history view draws the stored entry and not the live event
- **AND** the activity view draws the stored entries and not the live event

### Requirement: The activity view can pause

On the activity view `space` SHALL pause it, holding new entries off screen and saying how many events
arrived meanwhile, and pressing it again SHALL resume, read them in and follow the newest.

#### Scenario: Pause and resume

- **GIVEN** the activity view is paused
- **WHEN** an event arrives and the reader presses `space`
- **THEN** no read is made while paused, and resuming reads the newest entries and follows them

## ADDED Requirements

### Requirement: The activity view reads the stored log

For a reader who may read the audit log, the activity view SHALL read the newest page of the audit log
with the filter in force and the display words, draw it oldest at the top, and read the page before it by
cursor when the selection reaches the top, saying while it reads and marking the start of the log.

#### Scenario: Paging back

- **GIVEN** the log holds more than one page for the filter
- **WHEN** the reader moves to the top row
- **THEN** the older page is read with the cursor and drawn above, and the selection stays on its entry

### Requirement: The activity view follows new entries

While open on the stored log, the activity view SHALL read the newest page again when an event arrives
that the filter could select, and SHALL add the entries newer than those it holds. An event the filter
excludes by kind, channel, token or a listed project SHALL NOT cause a read.

#### Scenario: A matching event

- **WHEN** an event about a task in the filtered project arrives
- **THEN** the newest page is read and its new entry appears at the bottom, followed by the selection

#### Scenario: An excluded event

- **GIVEN** the filter excludes `kind:project`
- **WHEN** a project event arrives
- **THEN** no read is made

### Requirement: The activity view opens scoped to where it was opened

Opened from a board or a project's settings the activity view SHALL start with `project:KEY`, and opened
from a task with `task:REF`. The filter SHALL be drawn above the rows as its terms, and a refusal from the
server SHALL be drawn in the view.

#### Scenario: From a task

- **WHEN** the reader presses `v` on a task
- **THEN** the log is read with `task:REF` for that task

### Requirement: Activity rows read like the web

Each stored-log row SHALL show the time, the actor, the server's summary sentence, the project key in the
project's colour and the channel. The selected row's action, sequence, full time, task, project, actor and
channel SHALL be drawn below the rows, and the copy key SHALL copy the selected entry as JSON.

#### Scenario: Reading a row

- **WHEN** an entry by ada updating INFRA-1 is drawn
- **THEN** its row shows the time, `ada`, the sentence without repeating the actor, `INFRA` and `web`

### Requirement: The activity filter bar completes terms

The activity filter bar SHALL offer completions for the word being typed: keys first, then values for the
key from the recorded kinds, actions, channels and surfaces, the projects the session has listed, and the
actors and tokens the audit facets return. `tab` SHALL take the offered completion.

#### Scenario: Completing an actor

- **GIVEN** the facets list an actor with handle ada
- **WHEN** the reader types `actor:@a` and presses `tab`
- **THEN** the field reads `actor:@ada`
