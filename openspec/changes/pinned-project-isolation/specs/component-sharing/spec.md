## ADDED Requirements

### Requirement: Bundles stay inside a pinned token's project

Bundle export and import SHALL authorize every project they read or change. A project-pinned token SHALL export only its own project, SHALL apply a project template or loose field definitions only onto its own project, and SHALL NOT create a project, previews included.

#### Scenario: Exporting another project

- **GIVEN** a token pinned to fin
- **WHEN** it exports project secret
- **THEN** the export is refused, and an export naming no project carries fin alone

#### Scenario: Replacing another project from a template

- **GIVEN** a token pinned to fin
- **WHEN** it imports a template for secret, or for a project that does not exist, with replace
- **THEN** the import is refused and nothing changes

### Requirement: Imported webhook endpoints meet the registration rules

A webhook endpoint in a bundle SHALL be refused unless its URL, transport and event filters pass the checks registering an endpoint applies, signing secret aside.

#### Scenario: A loopback endpoint in a bundle

- **WHEN** a bundle carrying an endpoint at a loopback or non-http address is imported
- **THEN** the import is refused as invalid and no endpoint is stored
