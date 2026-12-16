## ADDED Requirements

### Requirement: The sign-up page

While sign-up is offered on the tenant, `/signup` SHALL draw a form for the address, an optional handle and
display name, a password and the password again, and the sign-in screen SHALL link to it. While it is not,
`/signup` SHALL answer 404 for both GET and POST and the sign-in screen SHALL draw no link.

#### Scenario: Sign-up off

- **WHEN** a browser opens the sign-in screen of a server with sign-up off
- **THEN** there is no link to `/signup`, and `/signup` answers 404

### Requirement: A refused sign-up is shown under its field

A sign-up refused for its input SHALL redraw the form with the typed address, handle and display name kept,
and the refusal shown beside the field it names. A refusal naming no field the form draws SHALL be shown
above the form, never dropped.

#### Scenario: Passwords differ

- **WHEN** the two passwords differ
- **THEN** the form comes back with the message under the second password field

### Requirement: A completed sign-up lands on sign-in

A sign-up the service accepted SHALL redirect to the sign-in screen, which SHALL say that the person can now
sign in if the address was not already registered, the same words whatever happened.

#### Scenario: After signing up

- **WHEN** a sign-up is accepted
- **THEN** the browser is sent to `/login` and the notice is drawn above the sign-in form

### Requirement: Administrators see that sign-up is on

The People screen of the tenant sign-up joins SHALL say that anyone who can reach the server can create an
account there, and at which role.

#### Scenario: People screen

- **WHEN** sign-up is open as viewer and an administrator opens the People screen
- **THEN** the screen says self sign-up is on and names the viewer role
