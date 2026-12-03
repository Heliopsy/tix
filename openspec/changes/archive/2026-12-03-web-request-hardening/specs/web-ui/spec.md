## MODIFIED Requirements

### Requirement: A form's CSRF value differs on every response

Every form on a rendered screen SHALL carry the browser's CSRF value masked with a one-time pad drawn
for that response, and the cookie's own value SHALL NOT appear in any page. For a signed-in browser
the value SHALL be a MAC of its session under the CSRF secret. A submission SHALL be accepted only
when its value unmasks to the value for this browser's secret and session, and refused otherwise.

#### Scenario: Two renders of the same screen

- **WHEN** the task list is rendered twice for one browser
- **THEN** the form token differs between the two, and both are accepted on a post

#### Scenario: A tampered token

- **WHEN** a form is posted with one character of its token changed
- **THEN** the post is refused as forbidden

#### Scenario: The cookie's own value

- **WHEN** a form is posted with the CSRF cookie's value, masked or not, by a signed-in browser
- **THEN** the post is refused as forbidden

## ADDED Requirements

### Requirement: The CSRF secret is replaced at sign-in and sign-out

Signing in and signing out SHALL set a new CSRF secret. Over HTTPS the CSRF cookie SHALL be named `__Host-tix_csrf`.

#### Scenario: Signing in

- **WHEN** a browser signs in through the sign-in form
- **THEN** the response sets a CSRF cookie different from the one the form was drawn with

### Requirement: A form from another origin is refused

A web form submission SHALL be refused as forbidden when `Sec-Fetch-Site` is present and is neither `same-origin` nor `none`, or, without it, when `Origin` names neither the request's host nor the configured public URL. Routes that accept a cross-site post, such as a SAML response, SHALL be exempt.

#### Scenario: A sibling subdomain posts a form

- **WHEN** a form with a valid token is posted with `Sec-Fetch-Site: same-site`
- **THEN** the post is refused and nothing changes

### Requirement: The toast's Undo is signed

The toast SHALL draw Undo only when the address carries a signature the server made for this browser and session over the undo and the task it names.

#### Scenario: A crafted link

- **WHEN** a signed-in reader opens `/tasks?flash=x&flashref=INFRA-1&flashundo=doing%3Edone`
- **THEN** the toast offers no Undo

#### Scenario: The server's own undo

- **WHEN** the reader moves a task and follows the redirect
- **THEN** the toast offers Undo, and the same address offers none to another browser
