## ADDED Requirements

### Requirement: A session cookie is not spent from another origin

A state-changing API request authenticated by a session cookie and no `Authorization` header SHALL be refused as forbidden when `Sec-Fetch-Site` is present and is neither `same-origin` nor `none`, or, without it, when `Origin` is present and names neither the request's host nor the configured public URL. Such a request with a body SHALL be refused with 415 when it names no Content-Type. Bearer-authenticated requests SHALL NOT be checked.

#### Scenario: A sibling subdomain posts with the cookie

- **WHEN** a POST to `/api/v1/tasks` carries the session cookie and `Sec-Fetch-Site: same-site`
- **THEN** it is refused as forbidden and no task is created

#### Scenario: A body of no declared type

- **WHEN** a cookie-authenticated POST carries a JSON body and no Content-Type
- **THEN** it is refused with 415

#### Scenario: A client that is not a browser

- **WHEN** the mobile app posts JSON with its session cookie and no Origin or Sec-Fetch-Site
- **THEN** the request is served

#### Scenario: A bearer token from a browser page

- **WHEN** a request carries a bearer token and `Sec-Fetch-Site: cross-site`
- **THEN** the request is served

### Requirement: Responses refuse framing and storage by default

Every response SHALL carry `X-Frame-Options: DENY`, `Content-Security-Policy: frame-ancestors 'none'` unless its handler sets its own policy, and `Cache-Control: no-store` unless its handler sets its own caching.

#### Scenario: API JSON

- **WHEN** a client lists tasks
- **THEN** the response carries `Cache-Control: no-store` and cannot be framed
