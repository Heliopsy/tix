## ADDED Requirements

### Requirement: The CLI manages project access

`tix project access KEY` SHALL print whether the project is restricted and its grants. `tix project grant KEY SUBJECT ROLE` SHALL set a grant, `tix project ungrant KEY SUBJECT` SHALL remove one, and `tix project restrict KEY` and `tix project unrestrict KEY` SHALL restrict and open the project. An unknown or hidden project SHALL exit 3, and a refusal SHALL exit 5, the permission denied code.

#### Scenario: Granting and listing

- **WHEN** `tix project grant ops bob member` and then `tix project access ops` are run
- **THEN** the listing names bob with role member

#### Scenario: A hidden project and a refusal

- **WHEN** a member with no grant on restricted project ops runs `tix project access ops`, and a member who is not a manager of web runs `tix project grant web bob member`
- **THEN** the first exits 3 and the second exits 5, and nothing is written
