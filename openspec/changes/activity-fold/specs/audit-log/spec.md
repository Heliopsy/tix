## ADDED Requirements

### Requirement: An audit listing marks runs of work when asked to fold

`GET /api/v1/audit` SHALL take `fold=true`, which implies `display=true`. Every entry of a run of two or
more SHALL carry `display.run` with the run's `count`, its oldest and newest sequence numbers `first_seq`
and `last_seq`, and a `summary` worded as the web Activity screen words the folded row. A listing without
`fold` SHALL be unchanged.

#### Scenario: A task worked through

- **WHEN** an actor comments on a task four times with nothing else between and the log is listed with `fold=true`
- **THEN** each of the four entries carries a run counting 4 whose summary reads "commented on REF 4 times"

#### Scenario: A lone entry

- **WHEN** an entry continues no run
- **THEN** it carries its display without a run

#### Scenario: Old clients are unchanged

- **WHEN** a client lists with `display=true` and without `fold`
- **THEN** no entry carries a run and the page holds at most `limit` entries

### Requirement: A run is the shared activity package's

A run SHALL be the back-to-back entries of one actor on one day in the caller's timezone, about the same
task or, with no task, the same action on the same kind of record, as `activity.Page.SameRun` decides for
the web Activity screen. The listing SHALL take its runs from that package rather than a copy of it.

#### Scenario: Midnight breaks a run

- **WHEN** an actor creates two API tokens either side of midnight in the caller's timezone
- **THEN** the listing marks no run over the two

### Requirement: A folded page does not end inside a run

A folded listing whose page is full SHALL read up to 100 further entries in the same order and keep those
that continue the run its last entry is in, and its cursor SHALL resume after the last entry kept.

#### Scenario: A run across the limit

- **GIVEN** a run of four entries begins at the second entry of a page limited to two
- **WHEN** the page is listed with `fold=true`
- **THEN** it holds five entries, the whole run, and the next page holds none of the run
