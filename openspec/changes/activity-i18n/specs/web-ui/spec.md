## ADDED Requirements

### Requirement: A project's activity is reachable on a phone

A project page SHALL lead to the activity feed narrowed to the project at every width. Where the header
line has no room for the link, the project's actions SHALL carry it as an icon with its name for
assistive technology, and a wider screen SHALL show it once.

#### Scenario: A phone

- **WHEN** a reader opens a project page on a screen narrower than 600px
- **THEN** an Activity icon among the project's actions leads to the project's activity

### Requirement: A picture beside a name says nothing of its own

On the activity screen a person's picture drawn beside their written name SHALL have an empty text
alternative and be hidden from assistive technology, so the name is read once.

#### Scenario: A row and a pill

- **WHEN** a person with a picture appears in a feed row and in an actor filter pill
- **THEN** each picture's alt is empty and the name is read from the text beside it
