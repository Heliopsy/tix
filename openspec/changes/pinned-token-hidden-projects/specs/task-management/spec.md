## MODIFIED Requirements

### Requirement: Authority to copy

Copying SHALL require read authority on the source task and create authority on the target
project, comment authority on the target when comments are copied, and update authority over
both ends of each copied dependency edge. A caller confined to one project SHALL NOT copy into
another, and SHALL be told that project is not found.

#### Scenario: Project-confined caller

- **WHEN** a token confined to OPS copies OPS-3 to WEB
- **THEN** the copy is refused as not found and nothing is written
