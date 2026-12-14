# Name the package manager that owns a refused binary

## Why

`tix update` refused to replace a binary only under nix, snap, flatpak, `/usr/lib`, `/usr/bin`, `/bin` and
Homebrew's Cellar. A tix installed by Homebrew Cask, linuxbrew, Scoop, WinGet, mise, aqua or asdf was
overwritten, which leaves that tool's records describing a file that is no longer there and reverts the
upgrade on its next run. Where it did refuse, it said only "a package manager", so the user had to work out
which one.

## What Changes

- The refusal covers Homebrew Cask (`/Caskroom/`) and the linuxbrew prefix, Scoop (`\scoop\apps\`), WinGet
  (`\WinGet\Packages\` and `\WinGet\Links\`), mise installs, aqua (its default root and `AQUA_ROOT_DIR`) and
  asdf (its default data directory and `ASDF_DATA_DIR`).
- Paths are matched with either separator, so Windows paths are recognised on every platform.
- The refusal names the package manager and the command that upgrades tix with it.

## Capabilities

### Modified Capabilities

- `cli`: the self-update refusal recognises more package managers and names the one that owns the binary.

## Impact

`internal/selfupdate/selfupdate.go`, `cmd/update.go`, `docs/upgrading.md`.
