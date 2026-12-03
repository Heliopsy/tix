## ADDED Requirements

### Requirement: Human-readable output carries no control characters from the data

Tables, event lines, command reports and error messages SHALL render a control character in text
taken from stored data as a visible escape, such as `\x1b`, and a newline as a space, so stored text
cannot drive the reader's terminal. JSON, YAML, NDJSON and CSV SHALL carry the text as stored.

#### Scenario: A title with escape sequences in a table

- **GIVEN** a task whose title holds an escape sequence
- **WHEN** a member runs `tix task ls`, locally, remotely or over SSH
- **THEN** the output holds no escape byte and shows the sequence as text

#### Scenario: The same title as JSON

- **WHEN** the member runs `tix task ls -o json`
- **THEN** the title is the stored one
