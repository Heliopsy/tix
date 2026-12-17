## ADDED Requirements

### Requirement: Renaming a handle over HTTP

`PUT /api/v1/actors/{id}/handle` with `{"handle": NEW}` SHALL rename the actor named by identifier or handle and answer it with 200. It SHALL answer 400 for a malformed handle, 403 without `user:admin`, 404 for an unknown actor and 409 for a handle in use or reserved.

#### Scenario: A taken handle

- **WHEN** an admin renames a person to a handle another person holds
- **THEN** the answer is 409 and nothing changes
