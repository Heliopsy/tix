## ADDED Requirements

### Requirement: Picture commands

`tix account avatar set FILE` SHALL upload FILE as the caller's picture, and `tix account avatar
rm` SHALL remove it, each taking `--actor REF` to act on another actor. `tix actor avatar [REF]`
SHALL write an actor's picture, the caller's without REF, to `--out`, or to standard output
when that is not a terminal.

#### Scenario: Set and save a picture

- **WHEN** a person runs `tix account avatar set me.png` and then `tix actor avatar --out got.png`
- **THEN** got.png holds a 128 by 128 PNG

#### Scenario: A refused file exits with the invalid code

- **WHEN** a person runs `tix account avatar set notes.txt`
- **THEN** the command exits with the invalid input code and names the refusal

### Requirement: Picture commands work over SSH through standard input and output

`tix account avatar set -` SHALL read the image from standard input, so an SSH session uploads
with `ssh HOST account avatar set - < FILE`. Naming a file over SSH SHALL be refused, pointing to
`-`, because the server opens no file of the caller's. `tix actor avatar REF` SHALL write to
standard output over SSH.

#### Scenario: Upload over SSH

- **WHEN** a person runs `ssh HOST account avatar set - < me.png`
- **THEN** their picture is set from the piped bytes

#### Scenario: A file name over SSH is refused

- **WHEN** a person runs `ssh HOST account avatar set me.png`
- **THEN** the command is refused as invalid, telling them to pass - and redirect the file
