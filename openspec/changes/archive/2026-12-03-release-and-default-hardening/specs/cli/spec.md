## ADDED Requirements

### Requirement: A self-update verifies the release signature

The command line SHALL verify the release's signature over its checksum file before trusting it, and SHALL refuse to install a release whose signature is missing, does not cover the downloaded checksum file, was not made by the project's release workflow through the GitHub Actions issuer, or does not chain to the pinned Sigstore roots with a transparency log entry from a pinned log.

#### Scenario: A release with no signature is refused

- **WHEN** the release publishes a checksum file but no signature bundle beside it
- **THEN** nothing is installed and the failure says the release is not signed by the release workflow

#### Scenario: A signature over another checksum file is refused

- **WHEN** the signature bundle is genuine but was made over a different checksum file
- **THEN** nothing is installed

#### Scenario: A signature by another identity is refused

- **WHEN** the signing certificate names another repository, another workflow, a branch other than main, or another issuer
- **THEN** nothing is installed and the failure names the identity that signed

#### Scenario: A published release verifies

- **WHEN** the checksum file and bundle of a published release are checked against the pinned roots
- **THEN** the signature verifies

### Requirement: The seeded password is made up per seed unless the caller names one

The demo seed SHALL give its sign-in accounts a password generated for that seed when the caller names none, and SHALL report it with the credentials, because a published password opens every demo store left reachable. A caller MAY name the password with a flag. A database that already holds work or accounts SHALL be refused before any of it is written.

#### Scenario: Two seeds make different passwords

- **WHEN** two databases are seeded without a password
- **THEN** each reports its own password, and neither is a published default

#### Scenario: Re-seeding leaves a working sign-in

- **WHEN** the command is run with the reset flag against a database seeded before
- **THEN** the accounts are re-credentialed with the password the run reports, and signing in with it succeeds

## REMOVED Requirements

### Requirement: The seeded password is a documented default the caller may replace

**Reason**: A documented password opens any demo store somebody leaves reachable, and the summary already prints
the password, so a generated one leaves the demonstration just as easy to open.

**Migration**: See "The seeded password is made up per seed unless the caller names one". Scripts that need a
known password pass `--password`.
