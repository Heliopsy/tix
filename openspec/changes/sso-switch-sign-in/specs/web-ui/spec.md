## ADDED Requirements

### Requirement: A refused single sign-on switch lands on the target's sign-in

When Switch is refused with reason `sso_session_confined`, the browser SHALL be signed out of the session it holds and sent to the target's sign-in screen on this host, which SHALL say why the reader signs in again. A target with exactly one provider SHALL send the browser straight on to it. The target SHALL come only from the service's refusal, never from the request.

#### Scenario: Switching from a single sign-on session

- **WHEN** a reader signed in through a provider presses Switch for tenant test, which has one provider
- **THEN** the browser is signed out, lands on test's sign-in, and is sent on to test's provider, with no session minted in test

#### Scenario: A tenant the reader is not in

- **WHEN** a reader signed in through a provider posts a switch to a tenant they do not belong to
- **THEN** the answer is the not found screen and the browser keeps its session

### Requirement: A refused switch to a tenant at its own address goes there

When Switch is refused with reason `served_elsewhere`, the browser SHALL be sent to the sign-in page at the address the refusal names, keeping the session it holds here.

#### Scenario: Switching to a bound tenant

- **WHEN** a reader posts a switch to a member tenant bound to away.example.test
- **THEN** the browser is sent to that address's sign-in page

### Requirement: The error screen asks for a scope only when one is missing

The error screen SHALL draw "Ask an administrator of this tenant for the scope the message names" only under a refusal that names the scope it lacked. A refusal for another reason SHALL draw no such hint.

#### Scenario: A second factor refusal

- **WHEN** a switch is refused because the target requires a second factor
- **THEN** the error screen draws the refusal without the scope hint

### Requirement: A tenant single sign-on cannot switch to offers Sign in there

For a session signed in through single sign-on, a switcher row with no Switch button because the switch would be refused SHALL offer Sign in there, a form posting the same switch, whose refusal leads to that tenant's own sign-in.

#### Scenario: Signing in to a tenant on another identity provider

- **WHEN** a reader signed in through a provider presses Sign in there on tenant test, which does not trust the same identity provider
- **THEN** the browser is signed out and lands on test's sign-in, with no session minted in test
