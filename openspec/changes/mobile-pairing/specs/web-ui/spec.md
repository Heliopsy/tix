## ADDED Requirements

### Requirement: Connect the mobile app in the browser

The settings screen SHALL carry a "Connect the mobile app" section whose button creates a sign-in
pairing. A service account's actor screen and the tokens screen SHALL offer a token pairing with
the token form's fields. The QR code and link SHALL appear only in the answer to the creator's own
submission, and never on a screen that can be loaded again.

#### Scenario: The code is shown once

- **WHEN** a person presses "Connect the mobile app" on the settings screen
- **THEN** the answer shows a QR code, the link and when it expires, and loading the settings screen again shows no code
