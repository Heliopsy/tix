## ADDED Requirements

### Requirement: Instance providers in the browser

The global admin screen SHALL list instance providers with an add dialog, an edit dialog and a red remove
that asks first. The Single sign-on screen SHALL, while the flag is on, list the instance providers with
the tenant's opt-in state, an opt-in or edit dialog for the mapping, and a red opt-out that asks first.

#### Scenario: Opting in from the browser

- **WHEN** a tenant admin opens the opt-in dialog of an instance provider and submits a mapping
- **THEN** the provider is listed as opted in with that mapping
