## MODIFIED Requirements

### Requirement: Session cookies

When a session is delivered as a browser cookie, the cookie SHALL be set HttpOnly and SHALL carry a SameSite attribute. The cookie SHALL be set Secure whenever the session was established over TLS, and then SHALL be named `__Host-tix_session` with Path `/` and no Domain. A request carrying both names SHALL be authenticated by the `__Host-` cookie; `tix_session` alone SHALL still be accepted.

#### Scenario: Cookie attributes over plain HTTP on loopback

- **WHEN** a session cookie is issued over a non-TLS loopback connection
- **THEN** the cookie is `tix_session` and carries HttpOnly and SameSite and omits Secure

#### Scenario: Cookie attributes over TLS

- **WHEN** a session cookie is issued over a TLS connection
- **THEN** the cookie is `__Host-tix_session` and carries HttpOnly, SameSite, and Secure

#### Scenario: A planted plain cookie

- **GIVEN** a browser holding `__Host-tix_session` for its own session
- **WHEN** a request also carries a `tix_session` cookie another host set
- **THEN** the request is authenticated as the `__Host-` cookie's session

#### Scenario: A client sends the plain name

- **WHEN** the CLI or the mobile app sends its session as `tix_session`
- **THEN** the request is authenticated as before
