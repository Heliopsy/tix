## ADDED Requirements

### Requirement: The skill's front matter follows the Agent Skills specification

Every skill under `skills/` SHALL carry only the front matter keys the Agent Skills specification allows at the
top level: `name`, `description`, `license`, `compatibility`, `metadata` and `allowed-tools`. Its `version` and
`verified-against` markers SHALL sit under `metadata` as strings.

#### Scenario: A marker at the top level

- **WHEN** a skill's front matter carries `version` as a top-level key
- **THEN** the skill's guards fail and say to put it under `metadata`

### Requirement: The loaded skill file stays under the recommended length

The file an agent loads for the main skill SHALL stay under 500 lines, the length the Agent Skills
specification recommends. Material past that SHALL move into reference files it links, without being dropped.

#### Scenario: The loaded file grows past the limit

- **WHEN** `skills/tix/SKILL.md` reaches 500 lines
- **THEN** the skill's guards fail and name its length
