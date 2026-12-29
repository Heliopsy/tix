## ADDED Requirements

### Requirement: Instance defaults for feature flags

`features.on` and `features.off` SHALL each take a list of declared flag names and set the instance
default of each named flag to on or off. A name that is not declared, or that appears in both lists,
SHALL be refused at start-up naming the key.

#### Scenario: An unknown flag name is refused

- **WHEN** `TIX_FEATURES_ON` names a flag the code does not declare
- **THEN** configuration fails naming `features.on` and the value

#### Scenario: A flag in both lists is refused

- **WHEN** one flag name appears in both `features.on` and `features.off`
- **THEN** configuration fails naming `features.off`
