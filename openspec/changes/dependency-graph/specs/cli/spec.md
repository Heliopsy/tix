## ADDED Requirements

### Requirement: tix dep graph

`tix dep graph REF` SHALL print the dependency graph around a task, one row per task by layer with the
tasks each waits on, and SHALL print the graph document under `-o json` and `-o yaml`.

#### Scenario: JSON output

- **GIVEN** default-2 waits on default-1
- **WHEN** `tix dep graph default-2 -o json` runs
- **THEN** it prints nodes default-1 and default-2 and the edge between them
