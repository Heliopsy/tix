## ADDED Requirements

### Requirement: Audit entries are withheld with their project

An audit entry SHALL record the project of the record it changed, and the audit log SHALL leave out entries of projects hidden from the reader. An entry whose project could not be found when this was introduced SHALL be read only by a reader who sees every project.

#### Scenario: Reading the log with a hidden project

- **GIVEN** secret is hidden from the viewer bob and a task was created there
- **WHEN** bob lists the audit log
- **THEN** no entry of that task is listed
