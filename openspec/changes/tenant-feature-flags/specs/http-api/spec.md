## ADDED Requirements

### Requirement: Feature flag endpoints

The API SHALL expose `GET /api/v1/tenants/{ref}/features`, listing every declared flag with its
declared default, instance default, the tenant's override when there is one and whether it is on,
`PUT /api/v1/tenants/{ref}/features/{name}` taking `{"enabled": bool}` and answering with the flag,
and `DELETE /api/v1/tenants/{ref}/features/{name}` clearing the override with 204. `~` names the
caller's own tenant.

#### Scenario: Set and list over HTTP

- **WHEN** a tenant admin puts `{"enabled": true}` to a declared flag and then lists the tenant's flags
- **THEN** the put answers 200 with `enabled` and `override` true, and the list shows the same

#### Scenario: Clearing a flag with no override

- **WHEN** a tenant admin deletes the override of a declared flag that has none
- **THEN** the response is 204
