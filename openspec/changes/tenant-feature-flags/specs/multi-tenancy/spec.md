## ADDED Requirements

### Requirement: Feature flags are declared in code

A feature flag SHALL exist only when the code declares it, with a name, a description, a built-in
default and a stage of `experimental`, `beta` or `stable`. A flag name an API call, a command or the
configuration names that is not declared SHALL be refused as invalid.

#### Scenario: An undeclared flag is refused

- **WHEN** a tenant admin sets a flag the code does not declare
- **THEN** the call is refused as invalid and nothing is stored or audited

### Requirement: A tenant overrides the instance default

A flag SHALL be on for a tenant when the tenant's override says so, or, with no override, when the
instance default does. The instance default SHALL be the configured value when the operator names
the flag, and the declared default otherwise. Clearing an override SHALL return the tenant to the
instance default.

#### Scenario: Clearing an override follows the instance

- **WHEN** a flag is off by default, a tenant turns it on, and then clears the override
- **THEN** the flag reads on while the override stands and off once it is cleared

#### Scenario: The instance default applies to a tenant without an override

- **WHEN** the operator lists a flag under `features.on` and a tenant has no override
- **THEN** the flag is on for that tenant

### Requirement: Who may change a tenant's flags

Listing, setting and clearing a tenant's flags SHALL require `tenant:admin` in that tenant, and a
project-pinned token SHALL be refused. A global admin SHALL reach any tenant's flags, and the change
SHALL be recorded in the tenant it changes, naming the global admin.

#### Scenario: A member cannot set a flag

- **WHEN** a member of a tenant sets a declared flag
- **THEN** the call is refused as forbidden and the flag is unchanged

#### Scenario: A global admin sets another tenant's flag

- **WHEN** a global admin sets a flag on a tenant they are not a member of
- **THEN** the flag changes in that tenant and its audit log records the change by the global admin

### Requirement: Clients learn which flags are on

`whoami` SHALL carry `features`, the sorted names of the flags on for the caller's tenant, for any
signed-in caller, so a client can hide a feature that is off.

#### Scenario: A member sees the flags that are on

- **WHEN** an admin turns a flag on and a member of the same tenant asks `whoami`
- **THEN** the answer's `features` names the flag
