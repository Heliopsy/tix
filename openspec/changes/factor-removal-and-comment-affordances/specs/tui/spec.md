## MODIFIED Requirements

### Requirement: The terminal interface can edit and remove a comment

The terminal interface SHALL let a reader rewrite the selected comment, opening on that comment's own text, and
SHALL let a reader remove it after confirming against a description of that comment. Where there is no comment
to act on the interface SHALL say why rather than opening an input. The edit SHALL open only on a comment the
reader wrote, and the delete form SHALL offer a comment only to its author or to a tenant admin not pinned to a
project.

#### Scenario: Editing opens on the selected comment's own body

- **WHEN** the reader asks to edit the second comment of a thread, which they wrote
- **THEN** the input opens on that comment's text
- **AND** accepting it rewrites that comment

#### Scenario: A board offers no comment edit

- **WHEN** the reader asks to edit a comment with no task open
- **THEN** no input opens
- **AND** the interface says the task has to be opened

#### Scenario: Somebody else's comment is not offered

- **GIVEN** a member who is not a tenant admin has another person's comment selected
- **WHEN** they ask to edit it, or open the delete form
- **THEN** no input opens and the interface says only its author may edit it
- **AND** the delete form does not offer the comment

## ADDED Requirements

### Requirement: Text from the data cannot drive the terminal from the interface

The terminal interface SHALL draw control characters in text from the data, such as a task title, a comment or
an event, as visible escapes, keeping newlines and tabs, so that text cannot colour, link, retitle or clear the
reader's terminal. Errors and status messages SHALL be drawn the same way. The interface's own styling SHALL be
unaffected.

#### Scenario: A title carrying escape sequences

- **GIVEN** a task whose title holds a colour sequence, a hyperlink and a window title sequence
- **WHEN** the board is drawn locally, remotely or over SSH
- **THEN** the frame carries none of those sequences and shows them as escapes a person can read
