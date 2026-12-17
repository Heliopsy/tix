## ADDED Requirements

### Requirement: Settings sets and removes the reader's own picture

The Profile section of Settings SHALL carry a Picture row showing the reader's picture or
monogram, a file control accepting PNG, JPEG and WebP with an Upload button, and, while a picture
is set, a Remove picture button. A refused upload SHALL come back with its message visible beside
the file control.

#### Scenario: A refused upload says why beside the field

- **WHEN** a person uploads a text file as their picture from Settings
- **THEN** the Profile section is drawn again with the refusal beside the picture's file control, and the picture is unchanged

### Requirement: The actor screen offers the picture to whoever may change it

The actor screen SHALL draw the actor's picture or monogram beside its heading, and SHALL carry
the same upload and remove controls when the reader is that actor or holds `user:admin`, which is
how an administrator sets an agent's picture.

#### Scenario: An admin opens an agent

- **WHEN** a tenant admin opens the actor screen of an agent
- **THEN** the screen carries the picture's file control and Upload button

#### Scenario: A member opens somebody else

- **WHEN** a member opens the actor screen of another person
- **THEN** the screen draws the picture or monogram and carries no picture controls

### Requirement: A picture is drawn wherever the actor's monogram was

The account menu button, the user administration rows, the directory rows, the actor screen,
comment bylines and the task's assignee SHALL draw the actor's picture when one is set, and the
monogram otherwise. A picture SHALL have the actor's name as its alt text and the monogram's size
and round shape, and SHALL be read from `/actors/{id}/avatar?v=DIGEST`.

#### Scenario: Remove falls back to the monogram

- **WHEN** a person removes their picture and opens a task they commented on
- **THEN** the comment's byline draws their monogram and no picture

#### Scenario: The picture's alt text names the person

- **WHEN** a person named Ada Lovelace with a picture commented on a task
- **THEN** the byline draws an image whose alt text is Ada Lovelace's label
