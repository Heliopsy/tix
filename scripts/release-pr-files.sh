#!/usr/bin/env bash
# SPDX-License-Identifier: AGPL-3.0-or-later
#
# Reads the paths a pull request changes, one per line, and fails unless every
# one is a file release-please writes. CI skips the test suite on
# release-please's branch on the strength of this check, so a code change
# pushed to that branch has to fail here or it would merge untested.
#
# The release type is "go", which writes the changelog and the manifest (#234,
# #242, #253). release-please-config.json also lists JSON "extra-files" whose
# version it bumps (server.json and the plugin manifests). Those may change
# only in their "version" field: with RELEASE_PR_BASE set to the base commit,
# each one is compared with the base with "version" removed, and the list of
# them is read from the base's config, so the branch cannot widen it. Without
# RELEASE_PR_BASE an extra file fails. A path git had to quote, an empty list
# and anything not named above all fail.
set -euo pipefail

allowed='^(CHANGELOG\.md|\.release-please-manifest\.json)$'
base=${RELEASE_PR_BASE:-}

extra=()
if [ -n "$base" ]; then
  mapfile -t extra < <(git show "$base:release-please-config.json" |
    jq -r '.packages["."]["extra-files"] // [] | .[] | select(.type == "json" and .jsonpath == "$.version") | .path')
fi

is_extra() {
  local f=$1 e
  for e in "${extra[@]}"; do [ "$f" = "$e" ] && return 0; done
  return 1
}

# Same JSON as the base apart from "version", and both sides parse.
only_version() {
  local f=$1 old new
  old=$(git show "$base:$f" | jq -S 'del(.version)') || return 1
  new=$(jq -S 'del(.version)' "$f") || return 1
  [ "$old" = "$new" ]
}

n=0
bad=0
while IFS= read -r f; do
  [ -n "$f" ] || continue
  n=$((n + 1))
  if grep -qE "$allowed" <<<"$f"; then
    continue
  fi
  if [ ${#extra[@]} -gt 0 ] && is_extra "$f"; then
    if only_version "$f"; then
      continue
    fi
    echo "release file changed outside its version: $f" >&2
    bad=1
    continue
  fi
  echo "not a release file: $f" >&2
  bad=1
done

if [ "$n" -eq 0 ]; then
  echo "no changed files read; a release pull request changes at least the manifest" >&2
  exit 1
fi
if [ "$bad" -ne 0 ]; then
  echo "a release-please pull request may change only CHANGELOG.md, .release-please-manifest.json" >&2
  echo "and the version of the JSON extra-files in release-please-config.json, because CI skips the" >&2
  echo "test suite for it; land other changes through an ordinary pull request" >&2
  exit 1
fi
echo "release files only ($n changed)"
