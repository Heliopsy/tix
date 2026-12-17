## ADDED Requirements

### Requirement: Renaming a handle from the command line

`tix actor rename OLD NEW` and `tix user rename OLD NEW` SHALL both give a person or an agent a new handle through the same operation, printing the renamed actor. A malformed handle SHALL exit 2, an unknown actor 3, a handle in use 4, and a caller without `user:admin` 5.

#### Scenario: Renaming a person

- **WHEN** an admin runs `tix user rename bob robert`
- **THEN** the person formerly `bob` is printed with the handle `robert` and the same identifier
