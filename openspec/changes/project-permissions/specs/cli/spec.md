## ADDED Requirements

### Requirement: The CLI manages project access

`tix project access KEY` SHALL print whether the project is restricted and its grants. `tix project grant KEY SUBJECT ROLE` SHALL set a grant, `tix project ungrant KEY SUBJECT` SHALL remove one, and `tix project restrict KEY` and `tix project unrestrict KEY` SHALL restrict and open the project. An unknown or hidden project SHALL exit 3, and a refusal SHALL exit 4.

#### Scenario: Granting and listing

- **WHEN** `tix project grant ops bob member` and then `tix project access ops` are run
- **THEN** the listing names bob with role member
