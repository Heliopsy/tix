## ADDED Requirements

### Requirement: Project access routes

`GET /api/v1/projects/{ref}/access` SHALL return whether the project is restricted and its grants. `PUT /api/v1/projects/{ref}/grants` SHALL take a subject and a role and return the grant. `DELETE /api/v1/projects/{ref}/grants/{subject}` SHALL answer 204. `PUT /api/v1/projects/{ref}/restriction` SHALL take `restricted` and return the project.

#### Scenario: Granting over HTTP

- **WHEN** a tenant admin PUTs `{"subject":"group:eng","role":"viewer"}` to the grants route of ops
- **THEN** the answer is 200 with subject group:eng and role viewer, and the access route lists it

#### Scenario: A hidden project over HTTP

- **WHEN** a caller ops is hidden from reads its access route
- **THEN** the answer is 404 with code not_found

### Requirement: A project carries restriction and the reader's role

A project returned to a known reader SHALL carry `restricted: true` when it is restricted, and `your_role` naming the reader's project role in it.

#### Scenario: A member reads a project

- **WHEN** a tenant member with no grant reads ops
- **THEN** `your_role` is member
