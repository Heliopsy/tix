## ADDED Requirements

### Requirement: The switcher offers no switch the session would be refused

For a session signed in through single sign-on, the switcher and the Choose a tenant screen SHALL draw no Switch button for a tenant the switch would be refused, and SHALL say that the session's single sign-on does not reach it.

#### Scenario: Tenant on another identity provider

- **WHEN** a person signed in to HO through single sign-on opens the switcher and `test` has no provider of the same identity provider and client
- **THEN** `test` is listed without a Switch button and with the reason

#### Scenario: Tenant on the same identity provider

- **WHEN** `test` has an enabled provider of the same issuer and client that admits the person
- **THEN** `test` is listed with a Switch button
