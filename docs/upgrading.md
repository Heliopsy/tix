# Upgrading

```sh
tix update            # replace this binary with the newest release
tix update --check    # is there a newer one? write nothing
tix update --version v0.2.0   # install a named release, including an older one
```

## What it does

Looks up the release, downloads the archive built for this operating system and architecture, checks the
signature over the release's `checksums.txt`, checks the archive against that file, and replaces this binary
with the one inside.

The replacement is written next to the binary and then moved over it. A rename within one directory is
atomic, so an interrupted download or a full disk cannot leave a truncated file where tix used to be. That
failure mode, a machine with a `tix` on `PATH` that no longer runs, is the reason it is not written in
place.

## What is checked

**The checksum** proves the bytes that arrived are the bytes `checksums.txt` lists. That catches a truncated
download, a corrupted one, and a mirror or proxy serving something else.

**The signature** proves `checksums.txt` is the file the release workflow in this repository signed. Releases
are signed keyless with cosign: the release workflow's GitHub Actions identity gets a short-lived certificate
from Sigstore's Fulcio, signs the file, and the signature is recorded in Sigstore's Rekor transparency log.
`tix update` reads `checksums.txt.bundle` beside it and refuses the release unless:

- the certificate chains to Fulcio's root, and was valid when Rekor logged the signature;
- it was issued to `https://github.com/Heliopsy/tix/.github/workflows/release.yaml` on `refs/heads/main` or a
  `v` tag, by the GitHub Actions token issuer;
- the signature by that certificate's key covers exactly the `checksums.txt` that was downloaded;
- Rekor signed the log entry, and the entry records that same signature, certificate and digest.

The Fulcio root and the Rekor key are built into the binary rather than fetched, so the check needs nothing
beyond the release host. The flip side: a release signed through roots this binary does not know, such as a
future Rekor shard, is refused with a message naming the log, and installing it takes `install.sh` or a newer
binary. A release with no `checksums.txt.bundle` is refused the same way.

To check a release by hand, which is also what to do for an archive you downloaded yourself:

```sh
cosign verify-blob --bundle checksums.txt.bundle \
  --certificate-identity 'https://github.com/Heliopsy/tix/.github/workflows/release.yaml@refs/heads/main' \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com \
  checksums.txt
```

The container image is signed by the same workflow, and [deployment.md](deployment.md#verifying-the-image)
explains each part of that identity, including why the ref is a branch and not the tag.

## What it refuses, and why

`tix update` replaces only a binary it installed or that came from a release archive.

| Situation | What happens |
| --- | --- |
| Installed with `install.sh`, or unpacked by hand | Replaced in place |
| Installed with `go install` | Refused; it names the `go install` command to re-run |
| Under a package manager's prefix | Refused; it names the package manager and its upgrade command |
| The directory cannot be written | Refused **before** downloading anything |

The package managers it recognises, by where the resolved binary lives. Either path separator matches, so a
Windows path is recognised as one.

| Package manager | Path | Upgrade with |
| --- | --- | --- |
| Homebrew | `/Cellar/`, `/Caskroom/`, `/home/linuxbrew/.linuxbrew/` | `brew upgrade tix` |
| Scoop | `\scoop\apps\` | `scoop update tix` |
| WinGet | `\WinGet\Packages\`, `\WinGet\Links\` | `winget upgrade tix` |
| mise | `~/.local/share/mise/installs/`, or `installs/` under `MISE_DATA_DIR` | `mise upgrade tix` |
| aqua | `~/.local/share/aquaproj-aqua/`, or `AQUA_ROOT_DIR` | `aqua update tix`, then `aqua install` |
| asdf | `~/.asdf/installs/`, or `installs/` under `ASDF_DATA_DIR` | `asdf install tix latest`, then `asdf set tix latest` |
| nix | `/nix/store/` | `nix profile upgrade`, or the configuration that installed it |
| snap | `/snap/` | `snap refresh tix` |
| flatpak | `/var/lib/flatpak/` | `flatpak update` |
| the system package manager | `/usr/bin/`, `/usr/lib/`, `/bin/` | `apt`, `dnf`, `pacman` or whichever installed it |

Overwriting a file another tool owns leaves that tool's database describing something that is no longer
there, and the next upgrade from that tool silently reverts you.

The unwritable case is checked first on purpose. Finding out after the download wastes it, and reports a
permission error at the exact moment the binary is being replaced, which reads like the replacement half
happened.

## Going back to an older release

`tix update --version` installs an older release as readily as a newer one, but a database that a newer
release migrated is not migrated back: no migration here has a down step. Most of the time the older binary
simply ignores the columns it does not know. One case needs care.

**After one person belongs to several tenants.** The release that let one account join several tenants
linked every actor to its account (`actors.user_id`), and existing rows kept their identifiers, so for every
person who existed before it the actor and the account share one. Rolling back is safe while that is still
true of everybody. Once a global admin adds somebody to a second tenant, or an invite to an existing account
is accepted, that person has an actor whose identifier differs from their account's. An older binary finds a
person only through the actor sharing their account's identifier, so after a rollback they can sign in only
to the tenant they were in first, and the other memberships, with their tokens and SSH keys, stop working
until the newer release is back. Nothing is deleted. Before rolling back, check with
`tix global-admin account-log EMAIL` or `GET /api/v1/whoami` whether anybody holds more than one membership.

## Restarting a server

`tix update` does not restart anything. If a `tix serve` is running from the binary you just replaced, it
keeps running the old code until you restart it yourself.

This is deliberate. A tracker that restarts itself because it noticed an open file handle is worse than one
that leaves the decision to whoever knows whether anybody is mid-transition.

## If you would rather not

Nothing here is required. `install.sh` re-run over an existing install does the same job, and every release
is downloadable by hand:

```sh
curl -fsSL https://tix.red/install.sh | sh
```

## See also

- [deployment.md](deployment.md) for running a server
- [statistics.md](statistics.md) and [theming.md](theming.md) for what the newer releases added
