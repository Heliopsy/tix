## ADDED Requirements

### Requirement: Actor pictures are stored on every engine

Actor pictures SHALL be stored in the tix store on SQLite and on PostgreSQL alike, in a
tenant-scoped table read and written through the tenant-scoped builder, with one portable
migration for both engines. No external object storage SHALL be used. A picture SHALL be deleted
with its actor and with its tenant.

#### Scenario: Put, read and remove on both engines

- **WHEN** a picture is stored, read back and removed for an actor on SQLite and on PostgreSQL
- **THEN** each engine returns the same bytes, digest and content type, and reports the picture missing after removal

#### Scenario: Another tenant's picture is invisible to the store

- **WHEN** a transaction scoped to tenant B reads the picture of an actor of tenant A
- **THEN** the store reports it not found
