## ADDED Requirements

### Requirement: Sign-up keys

`auth.signup.mode` (`TIX_AUTH_SIGNUP_MODE`, `tix serve --signup`) SHALL take `off`, the default, `open` or
`domains`. `auth.signup.tenant`, `auth.signup.role` and `auth.signup.domains` SHALL each have their generated
variable and a `tix serve` flag. `auth.signup.role` SHALL default to `viewer`.

#### Scenario: Turned on from the environment

- **WHEN** `TIX_AUTH_SIGNUP_MODE=open` and `TIX_AUTH_SIGNUP_TENANT=acme` are set
- **THEN** `tix config show --sources` reports both keys from the environment

### Requirement: Sign-up configuration is validated

Configuration SHALL be refused, naming the key, when `auth.signup.mode` is not one of its values, when the
mode is not `off` and `auth.signup.tenant` is empty, when `auth.signup.role` is anything but `viewer` or
`member`, when `domains` mode has no domains, when domains are listed under `open`, or when a listed domain is
not a bare domain.

#### Scenario: Admin role

- **WHEN** `auth.signup.role` is `admin`
- **THEN** the configuration is refused naming `auth.signup.role`

#### Scenario: No tenant

- **WHEN** `auth.signup.mode` is `open` and no tenant is set
- **THEN** the configuration is refused naming `auth.signup.tenant`
