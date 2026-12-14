## MODIFIED Requirements

### Requirement: It refuses what is not its to replace

The command SHALL determine how the running binary was installed, and SHALL refuse rather than overwrite a
binary owned by another tool, naming the command that would do the upgrade instead.

A target that cannot be written SHALL be reported before anything is downloaded.

#### Scenario: A binary installed with the Go toolchain

- **WHEN** the running binary was installed by the Go module toolchain
- **THEN** the command refuses and names the `go install` command that would upgrade it

#### Scenario: A binary a package manager owns

- **WHEN** the running binary resolves inside a path a package manager controls
- **THEN** the command refuses and says the binary is managed elsewhere

#### Scenario: An unwritable destination is reported first

- **WHEN** the directory holding the binary cannot be written by this user
- **THEN** the command fails before downloading anything and says the destination is not writable

## ADDED Requirements

### Requirement: The refusal names the package manager

When the running binary resolves inside a path owned by Homebrew (Cellar, Caskroom or the linuxbrew prefix),
Scoop, WinGet, mise, aqua, asdf, nix, snap, flatpak or the system package manager, the update command SHALL
refuse and SHALL name that package manager and the command that upgrades tix with it. Paths SHALL match with
either the forward or the backward slash as separator.

#### Scenario: A Scoop install on Windows

- **WHEN** the running binary is `C:\Users\ada\scoop\apps\tix\current\tix.exe`
- **THEN** the command refuses, names Scoop, and suggests `scoop update tix`

#### Scenario: A mise install

- **WHEN** the running binary resolves under `~/.local/share/mise/installs/`
- **THEN** the command refuses, names mise, and suggests `mise upgrade tix`

#### Scenario: An aqua root moved with AQUA_ROOT_DIR

- **WHEN** `AQUA_ROOT_DIR` names a directory and the running binary resolves inside it
- **THEN** the command refuses and names aqua
