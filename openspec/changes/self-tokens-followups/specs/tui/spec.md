## ADDED Requirements

### Requirement: The people edit form renames a person

The people view's edit form SHALL offer a reader who may rename a handle field opening on the person's current handle, and SHALL rename the person when it is changed, before sending any other field that changed. A field left as it was SHALL send no rename. A refused rename SHALL say why in the status line.

#### Scenario: Renaming from the edit form

- **GIVEN** an admin on the people view with ada selected
- **WHEN** they change the handle field to `lovelace` and apply the form
- **THEN** ada is renamed to `lovelace` and nothing else is sent

#### Scenario: An untouched handle sends nothing

- **WHEN** an admin changes only ada's role in the edit form
- **THEN** no rename is sent
