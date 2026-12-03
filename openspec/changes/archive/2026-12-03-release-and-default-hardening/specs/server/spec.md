## ADDED Requirements

### Requirement: An untrusted proxy reporting https is logged

While cookie security is auto and the server holds no certificate, the server SHALL log a warning, once per process, when a peer that is not a configured trusted proxy sends a forwarded scheme of https, naming the peer and the two settings that would mark session cookies Secure.

#### Scenario: A TLS proxy left out of the trusted list

- **WHEN** requests arrive from a peer outside the trusted proxies carrying a forwarded scheme of https
- **THEN** one warning is logged, and the cookies issued stay without Secure

#### Scenario: Nothing to warn about

- **WHEN** the peer is a trusted proxy, the forwarded scheme is http or absent, or cookie security is always
- **THEN** no warning is logged
