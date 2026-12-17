## ADDED Requirements

### Requirement: tix pair

`tix pair` SHALL create a pairing and print its link on standard output, drawing the QR code on
standard error where the terminal has colour. `--scope`, `--actor`, `--project`, `--expires`,
`--name` and `--require-claim` SHALL make it a token pairing; `--public-url` SHALL name the address
the app reaches; `-o json` SHALL print the issued pairing. It SHALL run over SSH as the session's actor.

#### Scenario: Pair yourself

- **WHEN** a person signed in over SSH runs `ssh acme@host pair`
- **THEN** a QR code and the `tix://pair` link are printed, with when the code expires

#### Scenario: No address for the link

- **WHEN** `tix pair` runs where no public address is known and `--public-url` is not given
- **THEN** it exits 6 naming `--public-url` and prints no link

#### Scenario: Pair a service account as JSON

- **WHEN** an admin runs `tix pair --actor ci --scope task:read -o json`
- **THEN** the output is the issued pairing with `kind` `token`, the code and the link
