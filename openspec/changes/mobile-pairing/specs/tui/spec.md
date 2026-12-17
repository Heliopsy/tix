## ADDED Requirements

### Requirement: Pair the mobile app from the account view

The account view's add form SHALL offer the mobile app, locally and over SSH, to a session that may
pair and does not run on an API token. Choosing it SHALL pair the signed-in person's own sign-in and
draw the QR code where the terminal has colour and room, and the link as text always, until `esc`.

#### Scenario: Pair over SSH

- **WHEN** a person signed in over SSH presses `n` on the account view and chooses the mobile app
- **THEN** the view shows a QR code and the `tix://pair` link, or the link alone with the reason no code was drawn

#### Scenario: A token session is not offered pairing

- **WHEN** a session running on an API token presses `n` on the account view
- **THEN** the add form does not offer the mobile app
