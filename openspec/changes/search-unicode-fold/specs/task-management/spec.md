## ADDED Requirements

### Requirement: Text matching folds case beyond ASCII

Free-text search, weak and exact text terms and the audit listing's free text SHALL ignore case for every letter Unicode lower-cases, not only ASCII, on every storage engine, and SHALL select the same tasks the in-memory filter selects. A storage engine whose builtin case folding covers ASCII alone SHALL fold through a Unicode-aware function instead.

#### Scenario: Cyrillic free text in another case

- **GIVEN** a task titled `Имейли за поемане` on a SQLite store
- **WHEN** tasks are listed with the free text `имейли`, and again with `ПОЕМАНЕ`
- **THEN** both listings return the task

#### Scenario: Cyrillic weak term in another case

- **GIVEN** a task whose body holds `Прехвърляне на пощата`
- **WHEN** tasks are listed with `body~ПОЩАТА`
- **THEN** the task is returned, and the in-memory filter matches it too

#### Scenario: Folding keeps wildcards literal

- **WHEN** tasks are listed with a weak term holding `_` in Cyrillic text of another case
- **THEN** the underscore matches itself and not any character
