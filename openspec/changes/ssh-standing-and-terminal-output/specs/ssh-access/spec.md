## ADDED Requirements

### Requirement: A disabled actor or account opens no SSH session

The listener SHALL refuse an enrolled key whose actor is disabled in its tenant, or whose account
is disabled, whichever tenant the disable was made in, and SHALL refuse a key whose actor holds no
membership in the tenant.

#### Scenario: SCIM deactivation keeps the key and ends its access

- **GIVEN** an enrolled key whose actor SCIM deactivated
- **WHEN** the key connects
- **THEN** the session is refused

#### Scenario: An account disabled in another tenant

- **GIVEN** one account with a key enrolled in two tenants
- **WHEN** the account is disabled from the first tenant
- **THEN** the key is refused in both

#### Scenario: A removed member's key

- **GIVEN** a key whose actor's membership was removed
- **WHEN** the key connects
- **THEN** the session is refused, `whoami` included

### Requirement: An open SSH session is closed when its key loses standing

The listener SHALL resolve the key of an open terminal interface or watch again every recheck
interval, 30 seconds by default, and SHALL close the session when the key no longer resolves to the
same actor, tenant and role.

#### Scenario: A board left open by a deactivated person

- **GIVEN** an open terminal interface
- **WHEN** its actor is disabled
- **THEN** the session is closed within one recheck interval

### Requirement: Removing a member revokes their SSH keys

Removing an actor's membership of a tenant SHALL revoke the SSH keys the actor holds in that tenant
in the same transaction.

#### Scenario: A key does not outlive the membership

- **WHEN** an administrator removes a member who has an enrolled key
- **THEN** the key is listed as revoked

### Requirement: Unauthenticated SSH connections are bounded

The listener SHALL close a connection that has not authenticated within its handshake deadline, 20
seconds by default, and SHALL refuse a new connection before greeting it while 10 connections from
the same source address, or 100 in all, have not authenticated. A connection SHALL stop counting
once it authenticates.

#### Scenario: A connection that never authenticates

- **WHEN** a client connects and sends nothing
- **THEN** the listener closes the connection at the handshake deadline

#### Scenario: Too many waiting connections from one address

- **GIVEN** a source address holding as many unauthenticated connections as its cap
- **WHEN** it opens another
- **THEN** the listener closes it without a greeting

#### Scenario: Signed-in sessions do not count

- **WHEN** one address holds more authenticated connections than the cap
- **THEN** each was admitted

## MODIFIED Requirements

### Requirement: Revoking an enrolled key

An enrolled key SHALL be revocable, after which it SHALL NOT authenticate. Sessions the key already holds
SHALL be closed at the listener's next recheck of their standing.

#### Scenario: A revoked key cannot reconnect

- **WHEN** a key is revoked and its holder connects again
- **THEN** the connection is refused

#### Scenario: Revocation is visible

- **WHEN** enrolled keys are listed after a revocation
- **THEN** the revoked key is reported as revoked rather than omitted

#### Scenario: A session the key holds is closed

- **GIVEN** an open session of a key
- **WHEN** the key is revoked
- **THEN** the session is closed within one recheck interval
