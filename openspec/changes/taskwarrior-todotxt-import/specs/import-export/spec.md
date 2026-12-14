## MODIFIED Requirements

### Requirement: Project task import

The system SHALL read a CSV, JSON or NDJSON file of tasks, a todo.txt file, or a list of quick-add lines, into one project,
detecting the format and recognising files written by tix, Jira, GitHub, Trello, Linear and Taskwarrior.

#### Scenario: A Jira export

- **WHEN** an admin imports a Jira CSV export into OPS with no mapping
- **THEN** each issue becomes a task with its summary as title, its status mapped to a workflow state and its labels as tags

#### Scenario: A list of lines

- **WHEN** a list `Fix login #bug !high` is imported as lines
- **THEN** a task titled `Fix login` with tag bug and high priority is created

## ADDED Requirements

### Requirement: Taskwarrior export import

A JSON or NDJSON file whose tasks carry `uuid`, `description`, `status` and `entry` SHALL be read as a Taskwarrior export with no mapping: `description` as the title, `annotations` as the body, `uuid` as the external id, `project` and `tags` as tags, `depends` as dependencies, `due` as the due date and `H`, `M`, `L` as high, normal and low priority.

#### Scenario: An export read with no mapping

- **WHEN** a Taskwarrior export holding a pending task `Renew the passport` with priority `H`, project `Home.Papers` and tag `errand` is imported with no mapping
- **THEN** a task titled `Renew the passport` with high priority and the tags `Home.Papers` and `errand` is created

#### Scenario: The same export imported twice

- **WHEN** a Taskwarrior export is imported twice in upsert mode
- **THEN** the second import creates no task

### Requirement: Taskwarrior statuses and recurrence

A Taskwarrior `pending` task SHALL take the first state, or a state in progress when it has a `start` date, `waiting` a waiting state, `completed` a done state and `deleted` a cancelled state. A `recurring` template SHALL be skipped, and a pending instance SHALL carry its `recur` period and `until` date as the repeat rule.

#### Scenario: A started task

- **WHEN** a pending Taskwarrior task with a `start` date is imported
- **THEN** it is in a state in progress

#### Scenario: A recurring series

- **WHEN** an export holds a recurring template with `recur` weekly and its pending instance
- **THEN** the template is reported skipped and one task repeating weekly is created from the instance

### Requirement: todo.txt import

The `todotxt` import format, also chosen for a file named `todo.txt` or `done.txt`, SHALL read one task per line: a leading `x` and a space as a done state, `(A)` to `(Z)` as highest to lowest priority, `@context` and `+project` as tags, `due:` as the due date, `rec:` as the repeat rule, and other `key:value` pairs and the dates as lines of the body.

#### Scenario: A context is a tag, not an assignee

- **WHEN** the line `(A) Thank Mom for the meatballs @phone` is imported as todo.txt
- **THEN** a task titled `Thank Mom for the meatballs` with highest priority and the tag `phone` is created, with no assignee

#### Scenario: A completed line

- **WHEN** the line `x 2026-12-05 2026-12-01 Review the pull request +TodoTxtTouch` is imported as todo.txt
- **THEN** a task titled `Review the pull request` in a done state with the tag `TodoTxtTouch` is created
