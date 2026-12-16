## ADDED Requirements

### Requirement: Sign-up endpoint

`POST /api/v1/auth/signup` SHALL take `email`, `password` and optional `handle` and `display_name`, without a
credential, and SHALL answer 200 with `email` and `message` when accepted, 400 naming a field for invalid
input, 404 when sign-up is not offered, and 429 when throttled.

#### Scenario: Accepted

- **WHEN** a client posts a valid sign-up while sign-up is open
- **THEN** the answer is 200 with the normalised `email` and a `message`

### Requirement: Clients discover sign-up from sign-in options

`GET /api/v1/auth/sso/options` SHALL carry `sign_up` with the `role` new accounts get and, in `domains` mode,
the accepted `domains`, only while sign-up is offered on the tenant.

#### Scenario: Discovery

- **WHEN** sign-up is open as viewer and a client reads sign-in options
- **THEN** the answer carries `sign_up` with `role` `viewer`
