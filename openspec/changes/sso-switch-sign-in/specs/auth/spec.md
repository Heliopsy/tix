## ADDED Requirements

### Requirement: A refused single sign-on switch names how to sign in to the target

A switch from a session signed in through single sign-on that is refused SHALL be forbidden with reason `sso_session_confined` and detail `tenant` holding the target's key, and its message SHALL name the target's browser sign-in screen and `tix login --tenant KEY`. It SHALL mint no session in the target and record nothing there.

#### Scenario: The refusal names the target

- **WHEN** a session signed in through a provider asks to switch to tenant other, of which the person is a member
- **THEN** the answer is forbidden with reason `sso_session_confined` and tenant `other`, its message names `tix login --tenant other`, and the target holds no new session for the person

### Requirement: A single sign-on switch to a tenant the person is not in reads as not found

A switch from a session signed in through single sign-on to a tenant the person is not a member of, or to no tenant, SHALL be not found with no `reason` or `tenant` detail, exactly as for any other session.

#### Scenario: No membership leaks through the refusal

- **WHEN** a session signed in through a provider asks to switch to a tenant the person does not belong to
- **THEN** the answer is a bare not found that does not mention single sign-on

### Requirement: A refused switch to a tenant at its own address names it

A switch to a tenant served at an address of its own SHALL be invalid with reason `served_elsewhere` and detail `host` holding that address.

#### Scenario: The address is named

- **WHEN** a session asks to switch to a member tenant bound to other.example.test
- **THEN** the answer carries reason `served_elsewhere` and host `other.example.test`
