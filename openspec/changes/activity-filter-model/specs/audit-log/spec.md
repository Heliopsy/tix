## ADDED Requirements

### Requirement: One list of audit kinds

The contract SHALL hold one list of the kinds of record the audit log names, each with a label, a noun
and the actions recorded against it, and every surface SHALL offer kinds from it. A kind or action the
service records that the list lacks SHALL fail the build's tests.

#### Scenario: A new action without a kind entry

- **WHEN** the service records an action that no kind in the list names
- **THEN** the vocabulary test fails naming the action

### Requirement: Entries about a task name it

Every audit entry about a task, or about a comment or artifact on one, SHALL carry the task's ID in
`task_id`, including entries written before the column existed, and the listing SHALL filter by it.

#### Scenario: Everything about a task

- **GIVEN** a task with a comment
- **WHEN** the log is listed for that task
- **THEN** the task's entries and the comment's entries are returned

### Requirement: The server answers the whole activity expression

The audit listing SHALL accept the activity expression and answer every term of it in the store,
including negation, and SHALL combine it with the structured terms so that neither widens the other. No
surface SHALL filter audit rows on the client.

#### Scenario: Expression and flag both apply

- **WHEN** the listing is asked for kind task by flag and the expression says `kind:project`
- **THEN** no entries are returned

### Requirement: The expression reaches projects, tasks and time

The activity expression SHALL take `project:` by key or ID, `task:` by reference or ID, `since:` and
`until:` as an age, a date or a time, and an action ending in `*` as a prefix. Every term but the time
window SHALL negate with a leading `-`.

#### Scenario: Task actions this week, not mine

- **WHEN** the listing is filtered by `project:infra action:task.* -actor:me since:7d`
- **THEN** only task actions in infra from the last seven days by others are returned

### Requirement: A filter that names nothing is refused

A kind, channel or surface nothing records SHALL be refused as invalid, and a project, task reference or
handle that names nothing the caller can see SHALL be refused as not found, rather than matching no rows.

#### Scenario: A misspelled project

- **WHEN** the listing is filtered by `project:infar`
- **THEN** it fails as not found naming `infar`

### Requirement: Filtering never reveals a hidden project

Entries about a restricted project the caller cannot see SHALL stay out of the listing and its facets
whatever the filter names, and naming that project SHALL fail as not found.

#### Scenario: Asking for a hidden project

- **WHEN** a member without access filters by a restricted project's key
- **THEN** the request fails as not found

### Requirement: Free text finds actors and tasks

A free-text word SHALL also match entries made by an actor whose handle or name holds it, and a word that
reads as a task reference SHALL match that task's entries.

#### Scenario: Searching by a person's name

- **WHEN** the listing is searched for part of an actor's display name
- **THEN** that actor's entries are returned

### Requirement: Entries can carry their readable form

When asked, the listing SHALL return with each entry a display object holding the sentence the activity
screen shows, the verb, the kind's label, the subject's label, reference and screen link, the task with its
title, the project and the actor with handle and name, built by the same code the web uses.

#### Scenario: A task update reads as a sentence

- **WHEN** an entry for a title change is listed with display
- **THEN** its summary reads like `ada updated the title on INFRA-5`

### Requirement: Facets list what a filter can name

The service SHALL list the values worth offering when filtering the log: every kind with its label and
actions, every action once with a label and its kinds, the channels and surfaces with labels, and the token
names and actors appearing in entries the caller can see, each list capped.

#### Scenario: Facets for a member

- **WHEN** a member asks for the facets
- **THEN** actors who only appear in hidden projects are not listed

### Requirement: Readable rows need only the audit scope

The readable form of an entry SHALL name its task, project and actor for a caller holding the audit read
scope without task, project or people read, within the projects that caller can see.

#### Scenario: An audit-only token

- **WHEN** a token holding only `audit:read` lists entries with display
- **THEN** each task entry names the task's title and project, and its actor's handle

## MODIFIED Requirements

### Requirement: One activity vocabulary across the surfaces

The filter the activity feed is narrowed by SHALL be one vocabulary and one parser, whatever surface applies it, so an expression selects the same entries from the browser, the command line, the API and the terminal interface. A term that one surface's rows cannot answer SHALL be refused by that surface, naming the term and where it can be applied, rather than being accepted and matching nothing.

#### Scenario: An expression selects the same entries everywhere

- **WHEN** the same activity filter expression is applied on the command line and in the terminal interface
- **THEN** both are read by one parser, so a key or an operator accepted by one is accepted by the other

#### Scenario: The store answers what it can

- **WHEN** an expression carries terms the audit query takes, such as actor, subject kind, action or source
- **THEN** those terms are handed to the store rather than applied over rows it has already returned, and the result is the same either way

#### Scenario: A term the live event tail cannot answer is refused by name

- **WHEN** a source, project, task, since or until term is applied to the live event tail
- **THEN** it is refused by name, and the audit listing is named as where it can be filtered
