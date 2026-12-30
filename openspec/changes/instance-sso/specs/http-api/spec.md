## ADDED Requirements

### Requirement: Instance provider routes

The API SHALL serve instance providers at `/api/v1/instance/sso/providers` and
`/api/v1/instance/sso/providers/{id}`, and a tenant's opt-ins at `GET /api/v1/sso/instance` and `PUT` and
`DELETE /api/v1/sso/instance/{id}`, the delete answering what the opt-out cleared.

#### Scenario: Opting out over the API

- **WHEN** a tenant admin sends `DELETE /api/v1/sso/instance/corp`
- **THEN** the answer counts the roles restored, ceilings cleared and grants removed
