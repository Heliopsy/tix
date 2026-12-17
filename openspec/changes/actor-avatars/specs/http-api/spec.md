## ADDED Requirements

### Requirement: Actor picture endpoints

The API SHALL expose `PUT`, `DELETE` and `GET /api/v1/actors/{id}/avatar`, where `{id}` is an
actor identifier, a handle, or `~` for the caller. `PUT` SHALL take `name`, `content_type` and
`data` (base64) and answer with the actor. `DELETE` SHALL answer 204. `Actor` and `User` objects
SHALL carry `avatar_image`, the picture's digest, when one is set.

#### Scenario: Upload and read back

- **WHEN** a person puts a PNG to `/api/v1/actors/~/avatar` and reads `GET /api/v1/actors/~`
- **THEN** the put answers 200 with `avatar_image` set and the read carries the same `avatar_image`

### Requirement: A picture is served as a typed, fingerprinted image

`GET /api/v1/actors/{id}/avatar` SHALL answer with the PNG bytes, `Content-Type: image/png`,
`X-Content-Type-Options: nosniff`, a sandboxing content security policy, `Cache-Control:
private, no-cache` and a strong ETag of the digest, and SHALL answer 304 with no body to an
`If-None-Match` naming that ETag.

#### Scenario: A cached picture is not sent again

- **WHEN** a client requests a picture with `If-None-Match` set to the ETag it was last given
- **THEN** the response is 304 with no body

### Requirement: The picture upload route has its own body limit

A `PUT` of a picture SHALL be accepted up to the base64 size of a 1 MiB image plus its JSON
envelope, in place of the general request body limit, and refused with 413 above it.

#### Scenario: A full size picture fits

- **WHEN** a valid 1 MiB image is put as base64 JSON
- **THEN** the body is read and the image checked, rather than refused for the general 1 MiB body limit
