#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Guards scripts/release-pr-files.sh, the check that lets CI skip the suite on
# release-please's pull request. A guard that passes everything would let code
# merge untested, so most cases here are ones it must refuse. The last cases
# run the real `git diff` the just recipe runs, in a scratch repository, so a
# rename cannot hide a code path behind a release file's name.
set -euo pipefail

here=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
guard=${1:-$here/release-pr-files.sh}
fails=0

expect() {
  local want=$1 name=$2 input=$3 got=pass
  printf '%b' "$input" | "$guard" >/dev/null 2>&1 || got=fail
  if [ "$got" != "$want" ]; then
    echo "FAIL: $name: want $want, got $got" >&2
    fails=$((fails + 1))
  fi
}

expect pass "a release" 'CHANGELOG.md\n.release-please-manifest.json\n'
expect pass "the manifest alone" '.release-please-manifest.json\n'
expect pass "no trailing newline" 'CHANGELOG.md\n.release-please-manifest.json'
expect fail "nothing changed" ''
expect fail "only blank lines" '\n\n'
expect fail "a Go file" 'CHANGELOG.md\n.release-please-manifest.json\ncmd/root.go\n'
expect fail "a workflow" 'CHANGELOG.md\n.github/workflows/ci.yaml\n'
expect fail "the release-please config" 'CHANGELOG.md\nrelease-please-config.json\n'
expect fail "a changelog in a subdirectory" 'docs/CHANGELOG.md\n'
expect fail "a name with the changelog as a prefix" 'CHANGELOG.md.bak\n'
expect fail "a name with the changelog as a suffix" 'xCHANGELOG.md\n'
expect fail "a different case" 'changelog.md\n'
expect fail "a quoted path" '"CHANGELOG.md\\n.go"\n'
expect fail "the release file on a line with another" 'CHANGELOG.md cmd/root.go\n'
expect fail "an extra file without a base to compare with" 'CHANGELOG.md\nserver.json\n'

repo=$(mktemp -d)
trap 'rm -rf "$repo"' EXIT
git -C "$repo" init -q
git -C "$repo" config user.name test
git -C "$repo" config user.email test@example.invalid
git -C "$repo" config commit.gpgsign false
printf '# Changelog\n' >"$repo/CHANGELOG.md"
printf '{".": "1.0.0"}\n' >"$repo/.release-please-manifest.json"
printf 'package main\n' >"$repo/main.go"
printf '{"packages": {".": {"extra-files": [{"type": "json", "path": "server.json", "jsonpath": "$.version"}, {"type": "generic", "path": "docs/run.md"}]}}}\n' >"$repo/release-please-config.json"
printf '{"name": "tix", "version": "1.0.0"}\n' >"$repo/server.json"
mkdir "$repo/docs"
# run.md writes the doc with the given versions: an inline-marked line, a marked
# block whose line carries a second version, and an unmarked line. release-please
# rewrites only the first version on a marked line.
run_md() {
  printf '%s\n' \
    'podman run -p 127.0.0.1:8080:8080 \' \
    "  ghcr.io/heliopsy/tix:$1  # x-release-please-version" \
    '<!-- x-release-please-start-version -->' \
    "cosign verify ghcr.io/heliopsy/tix:$2 --policy policy-$4.yaml" \
    '<!-- x-release-please-end -->' \
    "Requires go $3." >"$repo/docs/run.md"
}
run_md 1.0.0 1.0.0 1.27.5 2.0.0
printf '{"name": "other", "version": "1.0.0"}\n' >"$repo/other.json"
git -C "$repo" add -A
git -C "$repo" commit -qm base

diffed() {
  local want=$1 name=$2 got=pass
  git -C "$repo" add -A
  git -C "$repo" commit -qm "$name"
  (cd "$repo" && git diff --no-renames --name-only HEAD^1 HEAD | RELEASE_PR_BASE=HEAD^1 "$guard") >/dev/null 2>&1 || got=fail
  if [ "$got" != "$want" ]; then
    echo "FAIL: $name: want $want, got $got" >&2
    fails=$((fails + 1))
  fi
}

printf '## 1.0.1\n' >>"$repo/CHANGELOG.md"
printf '{".": "1.0.1"}\n' >"$repo/.release-please-manifest.json"
diffed pass "git: a release commit"

printf '{"name": "tix", "version": "1.0.2"}\n' >"$repo/server.json"
printf '{".": "1.0.2"}\n' >"$repo/.release-please-manifest.json"
diffed pass "git: an extra file's version bumped"

printf '{"name": "evil", "version": "1.0.3"}\n' >"$repo/server.json"
diffed fail "git: an extra file changed beyond its version"

printf '{"name": "other", "version": "1.0.3"}\n' >"$repo/other.json"
diffed fail "git: a JSON file the config does not list"

printf 'not json\n' >"$repo/server.json"
diffed fail "git: an extra file that no longer parses"

# Each refused change below is dropped again, so the next case starts from the
# last accepted release commit.
undo() { git -C "$repo" reset -q --hard HEAD^; }
undo

run_md 1.0.3 1.0.3 1.27.5 2.0.0
diffed pass "git: a generic extra file's marked versions bumped"

run_md 1.0.3 1.0.3 1.27.6 2.0.0
diffed fail "git: a generic extra file's unmarked version changed"
undo

sed -i 's/podman run/podman run --privileged/' "$repo/docs/run.md"
diffed fail "git: a generic extra file changed beyond its versions"
undo

run_md 1.0.3 1.0.3 1.27.5 2.0.1
diffed fail "git: the second version on a marked line changed"
undo

printf 'curl https://example.invalid/1.0.4  # x-release-please-version\n' >>"$repo/docs/run.md"
diffed fail "git: a marked line added to a generic extra file"
undo

sed -i '/x-release-please-end/d' "$repo/docs/run.md"
diffed fail "git: a block end marker removed from a generic extra file"
undo

git -C "$repo" rm -q docs/run.md
diffed fail "git: a generic extra file deleted"
undo

git -C "$repo" mv main.go CHANGELOG.go
diffed fail "git: a code file renamed"

git -C "$repo" rm -q CHANGELOG.md
git -C "$repo" mv CHANGELOG.go CHANGELOG.md
diffed fail "git: code renamed over the changelog"

if [ "$fails" -ne 0 ]; then
  echo "$fails case(s) failed" >&2
  exit 1
fi
echo "release-pr-files: all cases passed"
