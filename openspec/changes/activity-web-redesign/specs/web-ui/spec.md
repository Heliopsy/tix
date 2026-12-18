## MODIFIED Requirements

### Requirement: The activity feed is searchable and filterable from its own address

The activity feed SHALL be filtered by one activity expression carried in the `filter` parameter, edited
in a box that submits without scripting. Every other control of the filter bar SHALL be a link or a GET
form that rewrites that expression, so a narrowed feed is a link that can be shared, bookmarked and
restored.

#### Scenario: A filter is addressable

- **WHEN** a filter is applied to the feed
- **THEN** the address bar carries it as `filter=`, and loading that address again restores the same feed

#### Scenario: The live update respects the filter

- **WHEN** a change arrives over the event stream while the feed is filtered
- **THEN** the re-rendered rows are still narrowed by that filter

#### Scenario: An old link still filters

- **WHEN** the feed is opened with `actor`, `kind`, `via`, `token`, `action`, `q`, `from` or `to`
- **THEN** the same rows are listed, the terms are shown as pills, and the address becomes the `filter=` one

### Requirement: Each active activity filter term is shown and an empty match says what was searched

Every term narrowing the feed SHALL be shown as a pill naming its key and value, with a link that removes
only it and, for every term but a time bound, a link that flips it between including and excluding. A
filter matching nothing SHALL say it searched the whole log and offer to drop its narrowest term.

#### Scenario: An active term can be dropped on its own

- **WHEN** a feed is narrowed by more than one term
- **THEN** each pill removes only its term, and its is or is not link negates only its term

#### Scenario: Nothing matching is distinguished from nothing recorded

- **WHEN** a filter matches no record
- **THEN** the feed says so and links to the feed without the narrowest term

### Requirement: Activity filters by channel and token

The Activity filter SHALL offer every channel and every token name the reader's log holds in its Add filter
menu, and each row's channel SHALL link to the feed narrowed to that channel and token.

#### Scenario: Narrowing to SSH

- **WHEN** the reader picks SSH under Channel in Add filter
- **THEN** only changes made over SSH are listed and a Channel is SSH pill clears it

## ADDED Requirements

### Requirement: Add filter offers every facet with include and exclude

The Activity screen SHALL offer an Add filter menu with sections for people (the reader first), projects,
kinds, actions, channels and tokens. Each option SHALL add its term, or remove it when in force, and SHALL
carry a second link that excludes it. With scripting a search SHALL narrow every section and the arrow
keys and Enter SHALL choose, with Shift or Alt excluding.

#### Scenario: Excluding a person from the menu

- **WHEN** the reader chooses the exclude link beside a person
- **THEN** the feed is narrowed by `-actor:@HANDLE` and the pill reads is not

### Requirement: Activity offers a time window and quick presets

The Activity screen SHALL offer a time control with the last hour, 24 hours, 7 days and 30 days, any time,
and a From and To pair read in the reader's zone and written as `since:` and `until:`. It SHALL offer
one-click presets for the reader's own changes, changes made by people, today, this week, and the project
the reader arrived from.

#### Scenario: Custom window

- **WHEN** the reader submits From and To in the time control
- **THEN** the expression holds `since:` and `until:` instants in the reader's zone and the rest of the filter is kept

### Requirement: An activity preset is on only for its exact term

A preset SHALL show as on only when the expression holds its exact term, so the time presets are on one at
a time, and choosing a time preset SHALL replace any other window.

#### Scenario: Another window is not Today

- **WHEN** the filter is `actor:me -kind:session since:30d`
- **THEN** only Mine shows as on, and Today leads to the same filter with its own `since:` in place of `since:30d`

### Requirement: A refused activity filter keeps the screen and marks the term

A filter the service refuses SHALL render the Activity screen with the refusal's status, the expression
still in the box, the reason under it and the term at fault marked in the expression and on its pill.

#### Scenario: Unknown kind

- **WHEN** the filter holds `kind:spaceship`
- **THEN** the screen answers 400 with the reason and `kind:spaceship` marked

### Requirement: Activity rows narrow by their facts and are grouped by day

Each Activity row SHALL show the actor's picture and link the actor, the project, the kind and the channel
to the feed with that term added, and SHALL sit under a heading for its day in the reader's zone. The task
screen's history, a project's page and an actor's screen SHALL link to the feed narrowed to them.

#### Scenario: A row's project narrows the feed

- **WHEN** the reader follows the project on a row
- **THEN** the feed is narrowed by `project:KEY` added to the filter in force

### Requirement: Activity folds a run of one actor's entries into one counted row

Back-to-back entries on one day by the same actor, about the same task or, with no task, the same action
on the same kind of record, SHALL be drawn as one row whose sentence says what was done and how often
("nadia created 25 API tokens", "nadia updated INFRA-5 6 times and commented 6 times"). The entries SHALL
stay a toggle away without JavaScript, each with its own time and menu. The fold SHALL live in the shared
activity package.

#### Scenario: A task worked through

- **WHEN** a reader created a task and then updated it three times, with nothing else between
- **THEN** the feed shows one row reading "created REF and updated it 3 times" with a toggle for 4 entries

### Requirement: Activity rows are compact and show their tools on demand

A row SHALL name its action as a badge only when its sentence cannot say it in words. Raw and Copy JSON SHALL
show when the pointer or keyboard focus is on the row, and always on a touch screen. A long actor or record
name SHALL end in an ellipsis with the whole name in its title, and the exact time SHALL be in the relative
time's title.

#### Scenario: A created record

- **WHEN** a row reads "alice created INFRA-5"
- **THEN** it carries no create badge, and Raw and Copy JSON appear when the row has the pointer or focus
