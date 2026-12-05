## ADDED Requirements

### Requirement: Removing a confirmed factor needs the factor

Removing the caller's own confirmed second factor SHALL require its current code or an unused recovery code,
checked under the replay and lockout rules of sign-in. A missing or wrong code SHALL be refused as invalid on the
code field and leave the enrolment in place. An enrolment that was never confirmed SHALL be dropped without a
code.

#### Scenario: A session alone cannot remove the factor

- **GIVEN** ada holds a confirmed second factor and a signed-in session
- **WHEN** she asks to remove it with no code, or with a wrong one
- **THEN** it is refused and her sign-in still asks for a code

#### Scenario: A recovery code removes the factor

- **GIVEN** ada holds a confirmed second factor
- **WHEN** she asks to remove it with an unused recovery code
- **THEN** the factor and every recovery code are removed

#### Scenario: A pending enrolment is dropped without a code

- **GIVEN** ada began an enrolment and never confirmed it
- **WHEN** she asks to remove it with no code
- **THEN** it is removed
