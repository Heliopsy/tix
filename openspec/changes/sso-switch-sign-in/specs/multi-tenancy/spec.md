## ADDED Requirements

### Requirement: A browser names the tenant it signs in to on a shared host

On a shared host, a request to `/login` or a path under it that presents neither the tenant header nor a credential SHALL be served in the tenant the `tix_signin_tenant` cookie names, when this host serves that tenant. A cookie naming no tenant, or one served at its own address, SHALL be ignored and the host's own tenant served. The cookie SHALL be cleared once a sign-in lands.

#### Scenario: The cookie picks the provider's tenant

- **WHEN** a browser with no session and the cookie naming tenant test starts provider gh, which only test has
- **THEN** it is sent to that provider, where without the cookie the provider is not found

#### Scenario: A stale cookie does not lock the browser out

- **WHEN** the cookie names a tenant that does not exist or is served at its own address
- **THEN** the sign-in screen is drawn for the host's own tenant
