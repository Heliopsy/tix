## ADDED Requirements

### Requirement: A SQLite database tix creates is readable only by its owner

The SQLite engine SHALL create a database file that does not exist yet with owner-only permissions, so its write-ahead log and shared-memory files take the same mode, and SHALL leave the mode of an existing database file unchanged.

#### Scenario: A new database

- **WHEN** the engine opens a path where no file exists
- **THEN** the database, its write-ahead log and its shared-memory file are readable and writable by the owner only

#### Scenario: An existing database

- **WHEN** the engine opens a database file an operator made group-readable
- **THEN** the file keeps that mode
