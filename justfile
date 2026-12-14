# tix — task management for humans and AI agents
#
# `just check` runs the fast pre-push gate set.
# `just ci`    runs the entire CI suite locally in containers, matching GitHub.

module  := "github.com/heliopsy/tix"
binary  := "tix"
version := `git describe --tags --always --dirty 2>/dev/null || echo "dev"`
commit  := `git rev-parse --short HEAD 2>/dev/null || echo "none"`
date    := `date -u +%Y-%m-%dT%H:%M:%SZ`
ldflags := "-s -w -X " + module + "/internal/version.Version=" + version + " -X " + module + "/internal/version.Commit=" + commit + " -X " + module + "/internal/version.Date=" + date

# Container engine: podman by default, override with CONTAINER_ENGINE=docker
engine   := env("CONTAINER_ENGINE", "podman")
# Tagged by the content of the recipe that builds it, so editing Containerfile.ci
# produces a tag that does not exist yet and _ensure-ci-image rebuilds. Under a
# fixed tag it did not: a new tool added to the image was simply never there,
# and the gate that needed it either fell back to whatever was on PATH or failed
# for a reason that pointed nowhere near the actual cause.
ci_tag   := shell('sha256sum Containerfile.ci | cut -c1-12')
ci_image := "localhost/tix-ci:" + ci_tag
pg_name  := "tix-test-pg"
pg_dsn   := "postgres://tix:tix@127.0.0.1:55432/tix?sslmode=disable"

# Coverage floors. Two of them, because a run without PostgreSQL proves less.
#
# cov_min applies when both engines ran: that is what CI does, and the only
# number worth defending. cov_min_partial applies when the PostgreSQL suite
# skipped, which costs about seven points, so working without a database stays
# possible without the gate becoming either a lie or a wall. Both floors sit
# about three points under what the suite measures today. Every run prints
# which floor applied and how much headroom is left, so a slow decline shows up
# well before it turns CI red.
#
# There is no excluded package. internal/tui used to be excluded as untestable
# View() rendering; it is now covered like everything else, so the exclusion
# only hid a covered package from the total. Its current number comes from the
# coverage profile like any other package, so no figure is frozen here.
cov_min         := "85"
cov_min_partial := "78"

# Where a test run leaves its machine-readable record of what the environment
# did not allow. It is a file rather than the test output because `go test`
# prints nothing at all from a package whose tests pass, so a skip that stays
# on stdout is a skip nobody sees.
env_log := "coverage-env.log"

default:
    @just --list

# ---------------------------------------------------------------- dev loop

build:
    mkdir -p bin
    go build -ldflags '{{ldflags}}' -o bin/{{binary}} .

build-all:
    mkdir -p bin
    GOOS=linux  GOARCH=amd64 go build -ldflags '{{ldflags}}' -o bin/{{binary}}-linux-amd64 .
    GOOS=linux  GOARCH=arm64 go build -ldflags '{{ldflags}}' -o bin/{{binary}}-linux-arm64 .
    GOOS=darwin GOARCH=amd64 go build -ldflags '{{ldflags}}' -o bin/{{binary}}-darwin-amd64 .
    GOOS=darwin GOARCH=arm64 go build -ldflags '{{ldflags}}' -o bin/{{binary}}-darwin-arm64 .

install:
    go install -ldflags '{{ldflags}}' .

# Install to ~/.local/bin, which is already on PATH.
install-local: build
    mkdir -p ~/.local/bin
    install -m 0755 bin/{{binary}} ~/.local/bin/{{binary}}
    @echo "installed $(~/.local/bin/{{binary}} version)"

run *ARGS:
    go run -ldflags '{{ldflags}}' . {{ARGS}}

# By default it seeds and serves a scratch database that is deleted afterwards;
# --url captures a running instance instead. `just screenshots --only /tasks
# --viewports phone` is a quick look. See docs/testing.md#web-screenshots.
# Screenshot every web screen and popup at phone, tablet, Full HD and 4K into out/screenshots.
screenshots *ARGS: build
    #!/usr/bin/env bash
    set -euo pipefail
    cd scripts/screenshots
    [ -d node_modules/playwright ] || npm ci --no-audit --no-fund
    node -e 'import("playwright").then(({chromium}) => process.exit(require("node:fs").existsSync(chromium.executablePath()) ? 0 : 1))' \
      || npx playwright install chromium
    node shoot.mjs --tix ../../bin/{{binary}} --out ../../out/screenshots {{ARGS}}

# Seeds tasks with long titles, tags and Markdown descriptions and fails when a
# task row or card on the listings loses its shape, or a list row or table cell
# breaks a word down to a letter, at phone, tablet, 1280px and laptop. The
# project list and the table screens run again in Bulgarian, whose longer
# labels leave a name less room.
ui-rows *ARGS:
    just screenshots --hostile --strict --only /tasks,/mine,/projects,/admin/tokens,/admin/users,/actors,/sync --viewports phone,tablet,desktop,laptop --theme both --max-popups 0 {{ARGS}}
    just screenshots --hostile --strict --locale bg-BG --only /tasks,/projects,/admin/tokens,/admin/users,/actors,/sync --viewports tablet,desktop,laptop --max-popups 0 {{ARGS}}

# The UI regression gate, run exactly as CI's "UI regression" job runs it: the
# page check over every route on the hostile seed, the task row checks, the
# browser tests in internal/web and the JavaScript suite.
# See docs/testing.md#ui-regression.
ui-regression: ui-check (ui-rows "--jobs 4") ui-browser jstest

# Every route at phone and Full HD, light, dark and OLED, on the hostile seed, with
# --strict. ui-rows covers the task listings at tablet and laptop besides.
# TIX_UI_JOBS sets how many of the four run at once.
ui-check: build
    #!/usr/bin/env bash
    set -euo pipefail
    cd scripts/screenshots
    [ -d node_modules/playwright ] || npm ci --no-audit --no-fund
    node -e 'import("playwright").then(({chromium}) => process.exit(require("node:fs").existsSync(chromium.executablePath()) ? 0 : 1))' \
      || npx playwright install chromium
    node shoot.mjs --tix ../../bin/{{binary}} --out ../../out/ui-regression --hostile --strict \
      --viewports phone,fullhd --theme all --jobs "${TIX_UI_JOBS:-4}" --max-popups 15

# The tests that drive a real browser, named *InABrowser, and the tests of the
# launcher they share, which retries a Chrome that never writes
# DevToolsActivePort with a fresh profile.
ui-browser:
    go test ./internal/web/ -count=1 -run 'InABrowser|ChromeLaunch' -timeout 10m -v

# After a version bump, update the versions and sha256 recorded in REUSE.toml.
# Rebuild the description editor's Rich text library from scripts/vendor/prosemirror.
vendor-prosemirror:
    #!/usr/bin/env bash
    set -euo pipefail
    cd scripts/vendor/prosemirror
    npm ci --no-audit --no-fund
    node build.mjs
    sha256sum ../../../internal/web/assets/prosemirror.min.js

clean:
    rm -rf bin/ dist/ coverage.out coverage.filtered.out coverage.html {{env_log}}

test:
    #!/usr/bin/env bash
    set -euo pipefail
    export TIX_TEST_ENV_LOG=$(mktemp); trap 'rm -f "$TIX_TEST_ENV_LOG"' EXIT
    set +e
    # Go's default is 10 minutes per package, which this suite fits comfortably
    # on an idle machine and does not fit on a busy one: under a load average
    # around 80, cmd took 742s, internal/demo 950s and internal/service 1339s,
    # and `just check` failed three packages that were only slow. A gate whose
    # answer depends on what else the machine is doing is worse than a slow
    # one, so the limit is raised to something no healthy run approaches while
    # still ending a genuine deadlock.
    go test ./... -count=1 -race -shuffle=on -timeout 40m
    rc=$?
    set -e
    just _env-summary "$TIX_TEST_ENV_LOG"
    exit $rc

# Skip container-backed and long-running tests.
test-short:
    #!/usr/bin/env bash
    set -euo pipefail
    export TIX_TEST_ENV_LOG=$(mktemp); trap 'rm -f "$TIX_TEST_ENV_LOG"' EXIT
    set +e
    go test ./... -count=1 -short -race -shuffle=on
    rc=$?
    set -e
    just _env-summary "$TIX_TEST_ENV_LOG"
    exit $rc

# One block for the whole run naming every optional capability it could not
# use. Each test binary prints one marked line per gap; this collects them, so
# seven scattered skips become one thing a person actually reads.
_env-summary LOG:
    #!/usr/bin/env bash
    set -euo pipefail
    gaps=$(grep -h '^tix-test-env: SKIPPED | ' "{{LOG}}" 2>/dev/null | sed 's/^tix-test-env: SKIPPED | //' | sort -u || true)
    echo ""
    if [ -z "$gaps" ]; then
      echo "test environment: complete. Every optional capability was available."
      exit 0
    fi
    echo "======================================================================"
    echo "  PARTIAL RUN: this green does not cover everything"
    echo "======================================================================"
    while IFS='|' read -r name why how; do
      [ -n "$name" ] || continue
      printf '  %s: %s\n' "$(echo $name)" "$(echo $why)"
      printf '      enable with: %s\n' "$(echo $how)"
    done <<< "$gaps"
    echo "======================================================================"

# Coverage mirrors CI, which runs a postgres service, so the engine's tests are
# included rather than skipped. Falls back to sqlite-only when nothing is up.
cover:
    #!/usr/bin/env bash
    set -euo pipefail
    # An already-exported DSN wins: CI sets one and starts no container here.
    if [ -z "${TIX_TEST_POSTGRES_DSN:-}" ] && {{engine}} exec {{pg_name}} pg_isready -U tix -q 2>/dev/null; then
      export TIX_TEST_POSTGRES_DSN='{{pg_dsn}}'
    fi
    if [ -n "${TIX_TEST_POSTGRES_DSN:-}" ]; then
      echo "postgres: included"
    else
      echo "postgres: NOT available, its tests will skip (run: just pg-up)"
    fi
    rm -f {{env_log}}
    # Absolute: a test binary runs with its own package directory as cwd.
    export TIX_TEST_ENV_LOG="$PWD/{{env_log}}"
    set +e
    # -timeout 40m for the same reason `test` and `test-postgres` carry it: a
    # coverage run is slower than a plain one (atomic counters on every block),
    # so internal/service passes go test's 10 minute default under load and the
    # gate reports a panic that says nothing about the code. This recipe was the
    # last full-suite run still on the default.
    go test ./... -count=1 -race -shuffle=on -timeout 40m -coverprofile=coverage.out -covermode=atomic
    rc=$?
    set -e
    [ $rc -eq 0 ] || exit $rc
    go tool cover -func=coverage.out | tail -1
    go tool cover -html=coverage.out -o coverage.html
    echo "report: coverage.html"
    just _env-summary {{env_log}}

# Enforce the coverage floor and name the headroom left above it.
cover-check: cover cover-floor

# The floor against whatever coverage.out and the env log already hold, so CI
# can apply it to the profile it merged from the shards without running the
# suite again. `cover-check` is the same with a fresh run in front.
#
# List the packages nearest the bottom too, so a decline is visible while it is
# still small rather than on the day it turns CI red.
cover-floor:
    #!/usr/bin/env bash
    set -euo pipefail
    total=$(go tool cover -func=coverage.out | awk '/^total:/ {print $3}' | tr -d '%')
    if grep -q '^tix-test-env: SKIPPED | postgres |' {{env_log}} 2>/dev/null; then
      floor='{{cov_min_partial}}'
      echo "coverage: ${total}% over SQLite alone; the postgres suite skipped"
      echo "the full floor of {{cov_min}}% needs both engines: just pg-up && just cover-check"
    else
      floor='{{cov_min}}'
      echo "coverage: ${total}% over both engines"
    fi
    echo "lowest packages:"
    awk 'NR>1 {split($1,a,":"); path=a[1]; sub(/\/[^\/]+$/,"",path);
         total[path]+=$2; if ($3>0) hit[path]+=$2}
         END {for (p in total) printf "  %5.1f%%  %s\n", 100*hit[p]/total[p], p}' coverage.out \
      | sort -n | head -5
    headroom=$(awk "BEGIN {printf \"%.1f\", ${total} - ${floor}}")
    echo "floor: ${floor}%, headroom: ${headroom} points"
    awk "BEGIN {exit !(${total} < ${floor})}" && { echo "FAIL: below the ${floor}% floor"; exit 1; } || true
    awk "BEGIN {exit !(${headroom} < 1.5)}" && echo "WARNING: under 1.5 points of headroom, raise coverage before it turns CI red" || true

# ---------------------------------------------------------------- shards
#
# CI runs the suite as parallel shards, one runner each, and merges their
# coverage before applying the floor. scripts/test-shards.sh says which package
# goes where; these recipes are the same steps locally.

# Fail unless every package is in exactly one shard and CI runs every shard.
shards-check:
    scripts/test-shards.sh check .github/workflows/ci.yaml

# One shard of the suite, with coverage, under the race detector and a shuffled
# order like the whole suite. Leaves out/coverage/SHARD.out and SHARD.env.log.
test-shard SHARD:
    #!/usr/bin/env bash
    set -euo pipefail
    # An already-exported DSN wins: CI sets one and starts no container here.
    if [ -z "${TIX_TEST_POSTGRES_DSN:-}" ] && {{engine}} exec {{pg_name}} pg_isready -U tix -q 2>/dev/null; then
      export TIX_TEST_POSTGRES_DSN='{{pg_dsn}}'
    fi
    pkgs=$(scripts/test-shards.sh list '{{SHARD}}')
    [ -n "$pkgs" ] || { echo "shard {{SHARD}} has no packages"; exit 1; }
    mkdir -p out/coverage
    rm -f 'out/coverage/{{SHARD}}.out' 'out/coverage/{{SHARD}}.env.log'
    export TIX_TEST_ENV_LOG="$PWD/out/coverage/{{SHARD}}.env.log"
    touch "$TIX_TEST_ENV_LOG"
    if [ -n "${TIX_TEST_POSTGRES_DSN:-}" ]; then pg=included; else pg="NOT available, its tests will skip"; fi
    echo "shard {{SHARD}}: $(echo "$pkgs" | wc -l | tr -d ' ') packages, postgres: $pg"
    set +e
    # -timeout 40m, as `cover` carries it: atomic counters on every block make
    # a coverage run slower than a plain one, and a loaded machine slower still.
    # -count=1 so a cached result never stands in for a run: these tests read
    # databases, clocks and browsers that go test cannot see change.
    # shellcheck disable=SC2086 # one import path per word, none has a space
    go test $pkgs -count=1 -race -shuffle=on -timeout 40m \
      -coverprofile='out/coverage/{{SHARD}}.out' -covermode=atomic
    rc=$?
    set -e
    just _env-summary "$TIX_TEST_ENV_LOG"
    exit $rc

# Print "full" when the change between BASE and HEAD can behave differently on
# another operating system, "quick" otherwise. CI's macOS job runs the whole
# suite on "full" and the rest and store shards on "quick": everything that
# touches the operating system lives there, while the four heavy packages are
# database logic that Linux already runs under both engines.
#
# Errs towards "full": a file it cannot read, a build constraint, a syscall or
# terminal import, or anything under the packages that own SSH, terminals,
# paths and filesystems.
# Ordinary PRs must leave the release files alone. A rebase once carried a
# stale CHANGELOG.md and manifest back onto main, release-please read that as
# "0.45.0 never shipped" and opened a second 0.45.0 release. The manifest must
# name the newest tag and the changelog's top section must be that tag's own,
# except on release-please's branch, which is where they legitimately move.
release-files-check HEAD_REF="":
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{HEAD_REF}}" in release-please--*) echo "release-please branch, skipped"; exit 0;; esac
    tag=$(git tag --list 'v[0-9]*' --sort=-v:refname | head -1)
    [ -n "$tag" ] || { echo "no release tag fetched; run git fetch --tags" >&2; exit 1; }
    want=${tag#v}
    got=$(sed -nE 's/.*"\.": *"([^"]+)".*/\1/p' .release-please-manifest.json)
    if [ "$got" != "$want" ]; then
      echo ".release-please-manifest.json says $got but the newest release is $tag; do not change release files outside release-please" >&2
      exit 1
    fi
    top() { awk '/^## \[/{n++} n==1' ; }
    if ! diff -q <(top < CHANGELOG.md) <(git show "$tag:CHANGELOG.md" | top) >/dev/null; then
      echo "CHANGELOG.md's top section differs from $tag's; do not change release files outside release-please" >&2
      diff <(top < CHANGELOG.md) <(git show "$tag:CHANGELOG.md" | top) | head -20 >&2
      exit 1
    fi
    echo "release files match $tag"

# release-please's pull request runs only the Gate job in CI, on the strength
# of this: it fails unless the change since BASE touches nothing but the files
# release-please writes. --no-renames, so code moved onto a release file's name
# still shows its old path. In CI HEAD is the merge commit and HEAD^1 its base.
release-pr-files BASE="origin/main":
    #!/usr/bin/env bash
    set -euo pipefail
    git diff --no-renames --name-only "{{BASE}}" HEAD | RELEASE_PR_BASE="{{BASE}}" scripts/release-pr-files.sh
# The guard above, against the paths it must refuse.
release-pr-files-test:
    @bash scripts/release-pr-files_test.sh

os-scope BASE="origin/main":
    #!/usr/bin/env bash
    set -euo pipefail
    changed=$(git diff --name-only "{{BASE}}" HEAD) || { echo full; exit 0; }
    os_paths='^(go\.(mod|sum)|justfile|scripts/test-shards\.sh|\.github/workflows/ci\.yaml|\.github/actions/|internal/(sshd|sshlogin|storeloc|tui|smoke|selfupdate|config|connect|logging)/)'
    os_files='_(darwin|linux|unix|windows|bsd|freebsd|openbsd|netbsd|other|posix|amd64|arm64)(_test)?\.go$'
    os_code='^//go:build|"(syscall|os/signal|os/exec|os/user|golang\.org/x/sys/[a-z]+|golang\.org/x/term|github\.com/creack/pty|github\.com/charmbracelet/x/term)"'
    while read -r f; do
      [ -n "$f" ] || continue
      if grep -qE "$os_paths" <<<"$f" || grep -qE "$os_files" <<<"$f"; then
        echo "full: $f" >&2; echo full; exit 0
      fi
      if [[ "$f" == *.go ]] && [ -f "$f" ] && grep -qE "$os_code" "$f"; then
        echo "full: $f" >&2; echo full; exit 0
      fi
    done <<<"$changed"
    echo quick

# Every shard one after another, merged, which is the CI suite on one machine.
test-shards:
    #!/usr/bin/env bash
    set -euo pipefail
    rm -rf out/coverage
    for shard in $(scripts/test-shards.sh names); do just test-shard "$shard"; done
    just cover-merge

# Merge the shard profiles in out/coverage into coverage.out, and their env logs
# into the one cover-floor reads. Refuses unless every shard left a profile, so
# a shard that never ran cannot pass for one that covered nothing.
cover-merge DIR="out/coverage":
    #!/usr/bin/env bash
    set -euo pipefail
    for shard in $(scripts/test-shards.sh names); do
      [ -s "{{DIR}}/$shard.out" ] || { echo "no coverage profile for shard $shard in {{DIR}}"; exit 1; }
    done
    # Blocks are keyed by position and statement count. The shards hold
    # disjoint packages, so a block should appear once; if one ever appears
    # twice its counts add up, which is what atomic mode means, rather than
    # the block being counted twice in the total.
    awk 'FNR==1 { if (!mode) { mode=$0 } else if ($0 != mode) { print "mixed modes: " $0 > "/dev/stderr"; exit 1 }; next }
         !($1 SUBSEP $2 in count) { order[++n]=$1 SUBSEP $2 }
         { count[$1 SUBSEP $2]+=$3 }
         END { print mode; for (i=1; i<=n; i++) { split(order[i], k, SUBSEP); print k[1], k[2], count[order[i]] } }' \
      "{{DIR}}"/*.out > coverage.out
    cat "{{DIR}}"/*.env.log > {{env_log}} 2>/dev/null || : > {{env_log}}
    echo "merged $(ls "{{DIR}}"/*.out | wc -l) profiles into coverage.out"
    go tool cover -func=coverage.out | tail -1

# Smoke: build the real binary and drive it as a subprocess. It is a sanity
# pass over the shipped artifact, not a second test suite, so it covers the
# zero-configuration path, what the listings actually render, serve, and the
# SSH surface through a real client. Every bug that reached a person recently
# was found by running a binary rather than by a test.
#
# -count=1 because a cached pass proves nothing about a binary just rebuilt.
smoke:
    #!/usr/bin/env bash
    set -euo pipefail
    export TIX_TEST_ENV_LOG=$(mktemp); trap 'rm -f "$TIX_TEST_ENV_LOG"' EXIT
    set +e
    go test -tags smoke ./internal/smoke/ -count=1 -timeout 10m -v
    rc=$?
    set -e
    just _env-summary "$TIX_TEST_ENV_LOG"
    exit $rc

bench:
    go test ./internal/bench/... -bench=. -benchmem -run '^$'

# ---------------------------------------------------------------- embedding library
#
# The C ABI in embedded/libtix, for apps that run tix in their own process
# (docs/embedding.md). Each recipe leaves the library, its C header and the
# NOTICES.json of exactly the modules it links in out/lib/<platform>/. This is
# the only place cgo is turned on: the tix binary above stays CGO_ENABLED=0.

lib_out     := "out/lib"
android_api := env("ANDROID_API", "21")

# The library for this machine: libtix.so, libtix.dylib or libtix.dll.
lib:
    #!/usr/bin/env bash
    set -euo pipefail
    goos=$(go env GOOS); goarch=$(go env GOARCH)
    case "$goos" in darwin) name=libtix.dylib;; windows) name=libtix.dll;; *) name=libtix.so;; esac
    dir='{{lib_out}}'/"$goos-$goarch"
    extld=""
    [ "$goos" = darwin ] && extld="-extldflags=-Wl,-install_name,@rpath/libtix.dylib"
    CGO_ENABLED=1 go build -trimpath -buildmode=c-shared -ldflags "{{ldflags}} $extld" -o "$dir/$name" ./embedded/libtix
    just lib-notices "$goos" "$goarch" "$dir"
    ls -l "$dir"

# Needs the NDK: ANDROID_NDK_HOME, ANDROID_NDK_LATEST_HOME or ANDROID_NDK_ROOT.
# ANDROID_API sets the minimum API level, 21 by default.
# One Android ABI (arm64-v8a, armeabi-v7a, x86_64 or x86), linked for 16 KB pages.
lib-android ABI="arm64-v8a":
    #!/usr/bin/env bash
    set -euo pipefail
    ndk="${ANDROID_NDK_HOME:-${ANDROID_NDK_LATEST_HOME:-${ANDROID_NDK_ROOT:-}}}"
    [ -d "$ndk" ] || { echo "set ANDROID_NDK_HOME to an Android NDK (r23 or newer)" >&2; exit 1; }
    case "$(uname -s)" in Linux) host=linux-x86_64;; Darwin) host=darwin-x86_64;; *) host=windows-x86_64;; esac
    bin="$ndk/toolchains/llvm/prebuilt/$host/bin"
    export GOARM=
    case "{{ABI}}" in
      arm64-v8a)   goarch=arm64; triple=aarch64-linux-android;;
      armeabi-v7a) goarch=arm;   triple=armv7a-linux-androideabi; export GOARM=7;;
      x86_64)      goarch=amd64; triple=x86_64-linux-android;;
      x86)         goarch=386;   triple=i686-linux-android;;
      *) echo "unknown ABI {{ABI}}: arm64-v8a, armeabi-v7a, x86_64 or x86" >&2; exit 1;;
    esac
    dir='{{lib_out}}/android/{{ABI}}'
    CGO_ENABLED=1 GOOS=android GOARCH=$goarch CC="$bin/${triple}{{android_api}}-clang" \
      go build -trimpath -buildmode=c-shared \
      -ldflags "{{ldflags}} -extldflags=-Wl,-z,max-page-size=16384" -o "$dir/libtix.so" ./embedded/libtix
    just lib-android-check "$dir/libtix.so"
    just lib-notices android "$goarch" "$dir"
    ls -l "$dir"

# Every Android ABI the app ships.
lib-android-all:
    for abi in arm64-v8a armeabi-v7a x86_64 x86; do just lib-android "$abi"; done

# Google Play requires it of apps targeting Android 15 and later.
# Fail unless every LOAD segment of an Android library is 16 KB aligned.
lib-android-check SO:
    #!/usr/bin/env bash
    set -euo pipefail
    ndk="${ANDROID_NDK_HOME:-${ANDROID_NDK_LATEST_HOME:-${ANDROID_NDK_ROOT:-}}}"
    readelf=$(ls "$ndk"/toolchains/llvm/prebuilt/*/bin/llvm-readelf 2>/dev/null | head -1 || true)
    [ -n "$readelf" ] || readelf=$(command -v llvm-readelf || command -v readelf)
    aligns=$("$readelf" -lW "{{SO}}" | awk '$1 == "LOAD" {print $NF}')
    [ -n "$aligns" ] || { echo "no LOAD segments in {{SO}}" >&2; exit 1; }
    for a in $aligns; do
      if [ $((a)) -lt $((0x4000)) ]; then echo "{{SO}}: LOAD segment aligned to $a, want 0x4000" >&2; exit 1; fi
    done
    echo "{{SO}}: every LOAD segment 16 KB aligned ($(echo $aligns | tr ' ' ','))"

# A universal macOS libtix.dylib (arm64 and x86_64). Needs Xcode's clang.
lib-macos:
    #!/usr/bin/env bash
    set -euo pipefail
    dir='{{lib_out}}/macos'
    sdk=$(xcrun --sdk macosx --show-sdk-path)
    for arch in arm64 amd64; do
      CGO_ENABLED=1 GOOS=darwin GOARCH=$arch CC="$(xcrun --sdk macosx -f clang)" \
        CGO_CFLAGS="-isysroot $sdk -mmacosx-version-min=11.0" CGO_LDFLAGS="-isysroot $sdk -mmacosx-version-min=11.0" \
        go build -trimpath -buildmode=c-shared \
        -ldflags "{{ldflags}} -extldflags=-Wl,-install_name,@rpath/libtix.dylib" \
        -o "$dir/$arch/libtix.dylib" ./embedded/libtix
    done
    lipo -create -output "$dir/libtix.dylib" "$dir/arm64/libtix.dylib" "$dir/amd64/libtix.dylib"
    cp "$dir/arm64/libtix.h" "$dir/libtix.h"
    just lib-notices darwin arm64 "$dir"
    ls -l "$dir"

# A static libtix.a for devices (arm64) and one for the simulator (arm64 and
# x86_64), joined into one xcframework. Needs Xcode.
# Tix.xcframework for iOS.
lib-ios:
    #!/usr/bin/env bash
    set -euo pipefail
    dir='{{lib_out}}/ios'
    rm -rf "$dir"
    build() { # GOARCH SDK TARGET OUT
      CGO_ENABLED=1 GOOS=ios GOARCH=$1 CC="$(xcrun --sdk "$2" -f clang)" \
        CGO_CFLAGS="-isysroot $(xcrun --sdk "$2" --show-sdk-path) -target $3" \
        CGO_LDFLAGS="-isysroot $(xcrun --sdk "$2" --show-sdk-path) -target $3" \
        go build -trimpath -buildmode=c-archive -ldflags "{{ldflags}}" -o "$4/libtix.a" ./embedded/libtix
    }
    build arm64 iphoneos arm64-apple-ios13.0 "$dir/device"
    build arm64 iphonesimulator arm64-apple-ios13.0-simulator "$dir/sim-arm64"
    build amd64 iphonesimulator x86_64-apple-ios13.0-simulator "$dir/sim-amd64"
    mkdir -p "$dir/sim" "$dir/headers"
    lipo -create -output "$dir/sim/libtix.a" "$dir/sim-arm64/libtix.a" "$dir/sim-amd64/libtix.a"
    cp "$dir/device/libtix.h" "$dir/headers/libtix.h"
    xcodebuild -create-xcframework \
      -library "$dir/device/libtix.a" -headers "$dir/headers" \
      -library "$dir/sim/libtix.a" -headers "$dir/headers" \
      -output "$dir/Tix.xcframework"
    just lib-notices ios arm64 "$dir"
    ls -l "$dir" "$dir/device"

# Cross-builds from Linux or macOS with mingw-w64; on Windows itself, set
# CC=gcc (MSYS2 or the runner's mingw).
# libtix.dll for Windows.
lib-windows ARCH="amd64":
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{ARCH}}" in amd64) cc=x86_64-w64-mingw32-gcc;; arm64) cc=aarch64-w64-mingw32-clang;; *) echo "ARCH is amd64 or arm64" >&2; exit 1;; esac
    dir='{{lib_out}}/windows-{{ARCH}}'
    CGO_ENABLED=1 GOOS=windows GOARCH={{ARCH}} CC="${CC:-$cc}" \
      go build -trimpath -buildmode=c-shared -ldflags "{{ldflags}}" -o "$dir/libtix.dll" ./embedded/libtix
    just lib-notices windows {{ARCH}} "$dir"
    ls -l "$dir"

# Module, version, SPDX licence and licence text, the Go standard library
# included.
# NOTICES.json for the modules the library links on one target.
lib-notices GOOS GOARCH DIR:
    go run ./internal/notices/gen -goos {{GOOS}} -goarch {{GOARCH}} -version '{{version}}' -o '{{DIR}}/NOTICES.json'

# Includes the test that builds the shared library and drives it from C.
# Test the embedding package, the C ABI and the notices generator.
lib-test:
    go test ./embedded/... ./internal/serving/ ./internal/notices/... -count=1

# ---------------------------------------------------------------- gates (host)

fmt:
    gofmt -s -w .

fmt-check:
    #!/usr/bin/env bash
    set -euo pipefail
    files=$(gofmt -s -l .)
    if [ -n "$files" ]; then echo "not gofmt'd:"; echo "$files"; exit 1; fi

vet:
    go vet ./...

tidy-check:
    go mod tidy
    git diff --exit-code go.mod go.sum

# ---------------------------------------------------------------- gates

# Run a gate tool, in the pinned toolbox image when that is possible.
#
# Two environments have to agree on tool versions and they get there by
# different routes. A developer has a container engine, so the toolbox image is
# the surer answer: it pins every linter and scanner at once and needs nothing
# installed on the host. The CI runner has no engine at all, so it falls back to
# whatever .tool-versions has put on PATH.
#
# The fallback is announced rather than silent. Running a different set of tools
# than you think you are running is how a gate stops meaning anything, and a
# quiet fallback is exactly the shape of the four silent skips this repository
# has already been bitten by.
#
# TIX_TOOL_MODE forces the choice: "container" fails rather than falling back,
# "direct" skips the engine entirely.
tool +ARGS:
    #!/usr/bin/env bash
    set -euo pipefail
    mode="${TIX_TOOL_MODE:-auto}"
    if [ "$mode" != "direct" ] && command -v {{engine}} >/dev/null 2>&1 && {{engine}} info >/dev/null 2>&1; then
      just _ensure-ci-image
      # -buildvcs=false: the repository is bind-mounted, so git inside the
      # container sees an ownership mismatch and the VCS stamp fails.
      exec {{engine}} run --rm -v "$PWD":/src:z -w /src -e GOFLAGS=-buildvcs=false {{ci_image}} {{ARGS}}
    fi
    if [ "$mode" = "container" ]; then
      echo "TIX_TOOL_MODE=container but {{engine}} is unavailable" >&2
      exit 1
    fi
    if [ "$mode" != "direct" ]; then
      echo "note: no container engine, running {{ARGS}} from PATH at whatever version is installed" >&2
    fi
    exec {{ARGS}}

lint: (tool "golangci-lint" "run" "./...")
actionlint: (tool "actionlint")
# The shell scripts, which until now had no gate at all. bash -n is not one: it
# parses, and the thing it cannot see is a comment placed between a line ending
# in a backslash and the line it continues. That splices into the command and
# ends it, so the pipeline after it becomes a separate command reading from the
# terminal. It parses cleanly and does the wrong thing, and it shipped once in
# demo/scene/agent.sh, where the severed pipe was the one redacting lease
# tokens out of the recording. shellcheck calls it SC2189, an error.
#
# --severity=warning because the gate is here for correctness, not style. The
# scene's cleanup is full of `[ -n "$pid" ] && kill "$pid" || true`, which
# shellcheck notes at info level as not being if-then-else. It is not meant to
# be: the trailing `|| true` is there so a cleanup never fails a take. Leaving
# info on made the gate depend on which shellcheck release the runner had,
# which is how it failed on a machine where it had just passed. SC2189 is an
# error and is still caught, verified against the commit that motivated this.
shellcheck: (tool "shellcheck" "--severity=warning" "demo/scene/agent.sh" "demo/scene/agent-stub.sh" "demo/scene/board.sh" "demo/scene/planner.sh" "demo/scene/planner-stub.sh" "demo/scene/run.sh" "demo/scene/stream_test.sh" "demo/scene/watch.sh" "demo/encode.sh" "scripts/test-shards.sh" "scripts/release-pr-files.sh" "scripts/release-pr-files_test.sh" ".github/actions/fetch-release-asset.sh" "examples/sh/tix-example.sh")
hadolint: (tool "hadolint" "Containerfile" "Containerfile.ci")
# The jq filter that renders the agent panes, which is the only thing between a
# lease token and a published video. shellcheck cannot read it and bash -n
# cannot either: it is valid jq either way, and it printed the narration
# unredacted from the day it was written. The guard runs it over synthetic
# stream-json and asserts no token survives. It takes a filter path, so it can
# be pointed at an older revision and watched to fail.
streamtest:
    @bash demo/scene/stream_test.sh
# The scene's JavaScript half. shellcheck covers its shell scripts and
# streamtest covers its jq filter, but browser.mjs is baked into the demo image
# and first parsed mid-take, so a syntax error in it surfaces as a lost
# recording. jstest covers internal/web/jstest only and never looks here.
scenecheck: (tool "node" "--check" "demo/scene/browser.mjs")
yamllint: (tool "yamllint" ".")
# Two passes: specs are prose and exempt from line length, everything else is not.
#
# CHANGELOG.md is exempt from both because release-please writes it. It puts
# two blank lines before each version and a breaking-change note runs to
# whatever length the commit footer was, so the file arrives failing and the
# only way to make it pass is to edit a file that is regenerated on the next
# release. Linting generated output teaches people to ignore the linter.
mdlint: (tool "markdownlint" "--ignore" "node_modules" "--ignore" "scripts/screenshots/node_modules" "--ignore" "scripts/vendor/prosemirror/node_modules" "--ignore" "openspec" "--ignore" "CHANGELOG.md" ".") \
        (tool "markdownlint" "--config" ".markdownlint-specs.yaml" "openspec")
# A glob, not a directory: node resolves a directory argument as a module. The
# CI image already carries node for markdownlint and openspec, so a developer
# without node installed still gets the gate through the container.
# The web assets' JavaScript suite, on node's own runner: no npm, no build step.
jstest: (tool "node" "--test" "--test-reporter=tap" "internal/web/jstest/*.test.mjs")
sec: (tool "gosec" "./...")
vuln: (tool "govulncheck" "./...")
# Secret scan over the whole history, not just the current tree. A credential
# that was committed and later removed is still published the moment the
# repository is, so the working tree alone proves nothing. --all reaches every
# ref; --full-history is omitted because it only changes anything under path
# filtering, which this does not use.
#
# The tree itself is deliberately not scanned. .env is gitignored and is meant
# to hold real tokens locally, and failing a gate on a file that will never be
# published would train people to ignore the gate. What is committed is what
# matters here.
#
# .gitleaks.toml keeps the default ruleset and adds only allowlist entries, each
# carrying the argument for why the thing it exempts is not a secret.
secrets:
    #!/usr/bin/env bash
    set -euo pipefail
    # A shallow clone has one commit, so the scan would pass in under a second
    # having looked at almost nothing, and report success. Refuse instead: a
    # history gate that cannot see the history is worse than no gate, because
    # it produces a green tick nobody re-examines.
    if [ "$(git rev-parse --is-shallow-repository)" = "true" ]; then
      echo "refusing to scan a shallow clone: this gate reads the whole history." >&2
      echo "in CI, give the checkout step fetch-depth: 0." >&2
      exit 1
    fi
    # In a linked worktree .git is a file pointing at the real directory, which
    # the container cannot follow, so gitleaks found no repository, scanned zero
    # commits and exited 0. Same failure as the shallow clone above and caught
    # the same way: this ran green in a worktree while CI, which checks out the
    # repository proper, failed on four findings.
    if [ ! -d .git ]; then
      echo "refusing to scan from a linked worktree: .git is a file here and the" >&2
      echo "scanner container cannot follow it, so it would see no history." >&2
      echo "run this from $(git rev-parse --path-format=absolute --git-common-dir | sed 's#/\.git$##')" >&2
      exit 1
    fi
    just tool gitleaks git --log-opts=--all --config=.gitleaks.toml --redact .

trivy: (tool "trivy" "fs" "--severity" "CRITICAL,HIGH" "--exit-code" "1" "--ignorefile" ".trivyignore" "--scanners" "vuln,secret" ".")
trivy-sarif: (tool "trivy" "fs" "--format" "sarif" "--output" "trivy.sarif" "--severity" "CRITICAL,HIGH" "--ignorefile" ".trivyignore" ".")
# OPENSPEC_TELEMETRY=0 because the toolbox image and the CI job both set it, and
# the PATH fallback did not. A contributor with no container engine was sending
# anonymous usage data to a third party by following the documented workflow,
# without being told. It is disabled everywhere now, not only where somebody
# happened to remember.
spec:
    #!/usr/bin/env bash
    set -euo pipefail
    # Every change under openspec/changes/, not just tix-v1. The gate named one
    # change by hand, so v0-5-0-polish collected a release worth of deltas that
    # nothing validated: the recipe was watching the change that was already
    # finished rather than the one being written.
    for dir in openspec/changes/*/; do
        name=$(basename "$dir")
        [ "$name" = "archive" ] && continue
        echo "validating $name"
        OPENSPEC_TELEMETRY=0 just tool openspec validate "$name" --strict
    done
    # The loop above passes when openspec/changes/ holds nothing but archive/,
    # which is the state a finished backlog is in. On its own it is a gate that
    # reports success having validated nothing, so the baseline is checked too
    # and its absence is a failure rather than a skip. openspec/specs/ went
    # missing for fifteen archives because --skip-specs never wrote it and
    # nothing noticed.
    if [ ! -d openspec/specs ] || [ -z "$(ls -A openspec/specs 2>/dev/null)" ]; then
      echo "openspec/specs/ is missing or empty: archive without --skip-specs" >&2
      exit 1
    fi
    echo "validating the baseline specs"
    OPENSPEC_TELEMETRY=0 just tool openspec validate --specs --strict
    # A change is only archivable once its tasks are ticked. Checking it here
    # means the rule is enforced rather than remembered: an archive carrying
    # unfinished tasks fails the gate that let it through.
    echo "validating archived changes are complete"
    OPENSPEC_TELEMETRY=0 just tool openspec validate --archived

# Every file in docs/ must be linked from docs/README.md, and every screenshot
# from screenshots/README.md. Both indexes have drifted from their own
# directory before: a page nobody links is a page nobody reads, and an image
# nobody lists is one nobody knows to regenerate when it goes stale.
#
# The tables inside the pages are checked by `just test` instead, because what
# they have to agree with is Go: the bindings table against DefaultKeyMap and
# the views table against the view list (internal/tui/docs_test.go), the gap
# figure against the registry (internal/capability/docs_test.go), and README's
# command block against the Cobra tree (cmd/docs_readme_test.go).
# The Claude Code and Codex plugin carries its own copy of skills/, so that
# installing it copies a few files rather than the whole repository.
# listing_test.go fails while the copy differs from skills/.
plugin-sync:
    rm -rf integrations/claude-code/tix/skills
    cp -R skills integrations/claude-code/tix/skills

# server.json and glama.json against the schemas they name. The MCP Registry
# refuses a server.json its schema rejects, and only at publish time, after the
# release is out; this finds it on the pull request. The schema is read from
# the file's own $schema, so moving to a new one is a one-line change.
listing-check:
    #!/usr/bin/env bash
    set -euo pipefail
    spec="check-jsonschema==0.40.0"
    if command -v uvx >/dev/null; then run=(uvx --from "$spec" check-jsonschema); else run=(pipx run --spec "$spec" check-jsonschema); fi
    for f in server.json glama.json; do
      "${run[@]}" --schemafile "$(jq -r '."$schema"' "$f")" "$f"
    done

docs-check:
    #!/usr/bin/env bash
    set -euo pipefail
    rc=0
    if [ -d docs ]; then
      for f in docs/*.md; do
        base=$(basename "$f")
        [ "$base" = "README.md" ] && continue
        grep -q "$base" docs/README.md || { echo "docs/README.md does not link $base"; rc=1; }
      done
    fi
    if [ -d screenshots ]; then
      for f in screenshots/*.png; do
        [ -e "$f" ] || continue
        base=$(basename "$f")
        grep -q "$base" screenshots/README.md || { echo "screenshots/README.md does not list $base"; rc=1; }
      done
    fi
    # api/openapi.yaml and the routes table of docs/api.md are generated from
    # the capability registry. The test regenerates both in memory and names
    # the first line that differs from what is committed.
    go test ./internal/openapi -run '^TestTheCommittedDocumentIsGenerated$' -count=1 || { echo "run: just openapi"; rc=1; }
    # Every snippet in docs/examples.md is a marked region of a file under
    # examples/, and the smoke suite runs those files against a server.
    go test ./internal/docsmd -run '^TestTheExamplesPageShowsTheExampleFiles$' -count=1 || { echo "copy the region back into docs/examples.md"; rc=1; }
    exit $rc

# Create a migration named by the current UTC time, so two branches never
# collide on a number. There is one portable file: the PostgreSQL engine
# translates it on the way in. See docs/development.md#migrations.
migration NAME:
    #!/usr/bin/env bash
    set -euo pipefail
    [[ "{{NAME}}" =~ ^[a-z0-9_]+$ ]] || { echo "NAME must be lowercase letters, digits and underscores" >&2; exit 1; }
    f="internal/store/migrations/$(date -u +%Y%m%d%H%M%S)_{{NAME}}.sql"
    [ ! -e "$f" ] || { echo "$f already exists" >&2; exit 1; }
    printf -- '-- SPDX-License-Identifier: AGPL-3.0-or-later\n\n-- What this changes and why.\n\n' > "$f"
    echo "$f"

# Never edit either file by hand; docs-check and the tests fail while the
# committed files differ from what this writes.
# Regenerate api/openapi.yaml and the docs/api.md routes table from the registry.
openapi:
    go run ./internal/openapi/gen

# Capability registry parity: every operation reachable from CLI, HTTP and web.
#
# The whole package, not `-run TestParity`. No test here has ever been named
# that, so the filter matched nothing and the recipe reported "ok ... [no tests
# to run]" and passed. A gate that watches nothing is worse than no gate,
# because its green tick is read as evidence.
#
# The count check is the other half. Running the package would silently go
# vacuous again if the tests were renamed or moved, so the recipe asserts it
# actually ran them.
parity:
    #!/usr/bin/env bash
    set -euo pipefail
    out=$(go test ./internal/capability/... -count=1 -v 2>&1)
    echo "$out" | grep -E '^(ok|FAIL|---)' || true
    ran=$(echo "$out" | grep -c '^=== RUN   Test' || true)
    if [ "$ran" -lt 10 ]; then
      echo "parity ran $ran tests, expected at least 10: the suite has moved or been renamed" >&2
      exit 1
    fi
    echo "parity: $ran tests"

# Cross-tenant isolation suite: the scoped builder on both engines, and the
# PostgreSQL row-level security policies. Layer 4 only exists on PostgreSQL, so
# the recipe starts one and passes the DSN rather than skipping it in silence.
# -v is deliberate: a suite that proves isolation has to show what it ran.
leak: pg-up
    TIX_TEST_POSTGRES_DSN='{{pg_dsn}}' go test ./... -count=1 -v \
      -run 'TestTenantIsolation|TestRowLevelSecurity|TestPoliciesExistForEveryScopedTable|TestPruningStaysInsideTheTenant|TestTenantSettingDoesNotLeakOntoTheNextTransaction|TestProjectAppearanceStaysInsideTheTenant'

# ---------------------------------------------------------------- mutation

# gremlins, pinned, installed into bin/ rather than added to the toolbox image.
#
# Every other tool in this file is a linter or a scanner: it reads the tree once
# and the container costs nothing. This one re-runs `go test` once per mutant,
# so it lives or dies on a warm build cache. Through `just tool` internal/output
# took 99 seconds against 30 on the host, and the CI runner has no container
# engine at all, so the containerised path would never be the one CI ran.
gremlins_version := "v0.6.0"

# The packages the sweep covers. These are where a guard has already passed over
# broken behaviour, minus the two whose suites are too slow to mutate whole:
# internal/service takes about 185 seconds a run and internal/web about 25, and
# a mutant is one run. Aim `just mutate` at a file of those instead; the
# arithmetic is in docs/testing.md.
# The packages the weekly sweep covers. internal/tui, internal/web and
# internal/service are deliberately absent: they are too large for one
# scheduled job, not clean. See docs/testing.md.
mutate_packages := "internal/sshd internal/capability internal/core internal/output internal/authz"

# gremlins reports its own version as "dev" whatever it was built from, so the
# pin is recorded beside the binary. Without the stamp a bin/gremlins left by an
# older pin is reused silently for good.
_gremlins:
    #!/usr/bin/env bash
    set -euo pipefail
    want='{{gremlins_version}}'
    if [ "$(cat bin/.gremlins-version 2>/dev/null)" != "$want" ] || [ ! -x bin/gremlins ]; then
      mkdir -p bin
      GOBIN="$PWD/bin" go install "github.com/go-gremlins/gremlins/cmd/gremlins@$want"
      echo "$want" > bin/.gremlins-version
    fi

# EXCLUDE is a Go regexp, matched against each file's name inside the package
# directory, not its path from the repository root. It names what to leave out
# rather than what to keep, because RE2 has no negative lookahead, so cutting a
# package down to one file means listing the others:
#
#     just mutate internal/web '^(?:activity|actors|admin|assets)\.go$'
#
# --config is explicit because gremlins searches /etc/gremlins and $HOME before
# the module root, so a file on the machine would otherwise win over this
# repository's and nothing would say so.
#
# Break one thing at a time in PKG and report every break its tests missed.
mutate PKG EXCLUDE="": _gremlins
    #!/usr/bin/env bash
    set -euo pipefail
    report=$(mktemp); trap 'rm -f "$report"' EXIT
    # gremlins sizes every mutant's budget from how long its own coverage run
    # took, and that run is an ordinary `go test` which Go will serve from the
    # build cache. A cached coverage run of internal/web took 237ms against
    # 5.9s cold, so the budget came out at 23.7s rather than 590s and mutants
    # expired before they finished building: 17 of the first 22 "timed out" on
    # plain `if err != nil` lines. The coefficient was never the problem, and
    # raising it would not have helped. Defeat the cache instead.
    export GOFLAGS="${GOFLAGS:-} -count=1"
    args=(unleash './{{PKG}}' --config .gremlins.yaml -o "$report")
    if [ -n '{{EXCLUDE}}' ]; then args+=(--exclude-files '{{EXCLUDE}}'); fi
    bin/gremlins "${args[@]}"
    just _mutate-report "$report" '{{PKG}}'

# Not part of `just check` or `just ci`: it takes tens of minutes and it produces
# a list to read rather than a pass or a fail. The scheduled workflow runs this.
#
# Mutate every package in mutate_packages, reporting each on its own.
mutate-sweep:
    #!/usr/bin/env bash
    set -euo pipefail
    rc=0
    for pkg in {{mutate_packages}}; do
      echo ""
      echo "=============================== $pkg"
      just mutate "$pkg" || rc=1
    done
    exit $rc

# The failure conditions here are operational, not qualitative. A surviving
# mutant is a question for a person, so it does not fail the recipe. A timeout
# or an empty run does, because gremlins is happy to report "Test efficacy:
# 100.00%" and exit 0 over a run where every mutant timed out and nothing was
# tested at all: at its default timeout, which is derived from how long the
# coverage run took, internal/core reported 240 timeouts, 4 kills and perfect
# efficacy. That is the exact shape of the four silent skips this repository has
# already been bitten by, so it is refused here rather than read as evidence.
#
# Read one gremlins report and name what survived.
_mutate-report FILE PKG:
    #!/usr/bin/env bash
    set -euo pipefail
    python3 - '{{FILE}}' '{{PKG}}' <<'EOF'
    import collections, json, sys

    report, pkg = sys.argv[1], sys.argv[2]
    with open(report) as fh:
        data = json.load(fh)
    counts = collections.Counter(
        m["status"] for f in data["files"] for m in f["mutations"]
    )
    def at(status):
        return [
            (f["file_name"], m["line"], m["column"], m["type"])
            for f in data["files"]
            for m in f["mutations"]
            if m["status"] == status
        ]

    lived, timed_out = at("LIVED"), at("TIMED OUT")
    tested = counts["KILLED"] + counts["LIVED"]
    print(f"{pkg}: {counts['KILLED']} killed, {counts['LIVED']} survived, "
          f"{counts['NOT COVERED']} uncovered, {counts['SKIPPED']} out of scope, "
          f"{counts['TIMED OUT']} timed out")
    # Pointed at the root, gremlins already reports paths from the root.
    where = "" if pkg == "." else pkg + "/"
    for name, line, col, kind in sorted(lived):
        print(f"  survived  {where}{name}:{line}:{col}  {kind}")
    # A handful of timeouts are mutants that hang, usually an inverted loop
    # condition, and a hang is a change the suite would notice. A large share of
    # them is the other thing entirely: a timeout budget too small to compile in,
    # which reports every mutant as neither killed nor survived and still prints
    # perfect efficacy. Five percent separates the two in practice.
    for name, line, col, kind in sorted(timed_out):
        print(f"  timed out {where}{name}:{line}:{col}  {kind}")
    if len(timed_out) * 20 > tested:
        sys.exit(f"{len(timed_out)} of {tested + len(timed_out)} mutants timed "
                 f"out, which is too many to be hangs: the timeout budget is "
                 f"too small, so this run proves far less than it reports. "
                 f"Raise unleash.timeout-coefficient in .gremlins.yaml.")
    # Under --diff a run with nothing to do is the answer, not a fault: the
    # changed lines carried no mutant. With no filter in play it is a fault.
    if tested == 0 and counts["SKIPPED"] == 0:
        sys.exit("no mutant was tested: the package matched nothing, or its "
                 "tests do not run.")
    if tested == 0:
        print("nothing in scope carried a mutant.")
    EOF

# ---------------------------------------------------------------- postgres

pg-up:
    #!/usr/bin/env bash
    set -euo pipefail
    # An existing container is not a running one: a stopped {{pg_name}} used to
    # count as success here, and the suite then failed to connect rather than
    # skipping, which reads as broken code instead of a stopped database.
    if {{engine}} inspect {{pg_name}} >/dev/null 2>&1; then
      {{engine}} start {{pg_name}} >/dev/null
    else
      {{engine}} run -d --name {{pg_name}} \
        -e POSTGRES_USER=tix -e POSTGRES_PASSWORD=tix -e POSTGRES_DB=tix \
        -p 55432:5432 docker.io/library/postgres:18-alpine
    fi
    echo "waiting for postgres..."
    for i in $(seq 1 60); do
      {{engine}} exec {{pg_name}} pg_isready -U tix -q && { echo "ready"; exit 0; }
      sleep 1
    done
    echo "postgres did not become ready in time"; exit 1

pg-down:
    -{{engine}} rm -f {{pg_name}}

pg-psql:
    {{engine}} exec -it {{pg_name}} psql -U tix -d tix

# Run the suite against postgres as well as sqlite.
test-postgres: pg-up
    #!/usr/bin/env bash
    set -euo pipefail
    export TIX_TEST_ENV_LOG=$(mktemp); trap 'rm -f "$TIX_TEST_ENV_LOG"' EXIT
    set +e
    # -timeout 40m for the same reason `just test` carries it: under load
    # internal/service, cmd and internal/demo each run past go test's 10 minute
    # default and the gate reports a panic that says nothing about the code.
    TIX_TEST_POSTGRES_DSN='{{pg_dsn}}' go test ./... -count=1 -race -shuffle=on -timeout 40m
    rc=$?
    set -e
    just _env-summary "$TIX_TEST_ENV_LOG"
    exit $rc

# ---------------------------------------------------------------- images

# Every image recipe builds and inspects a localhost tag, never the registry
# name. A local tag that already read ghcr.io/... would be one `push` away from
# publishing a dirty working tree over a release.
image_local  := "localhost/tix"
image_latest := image_local + ":latest"
image_amd64  := image_local + ":latest-amd64"
image_arm64  := image_local + ":latest-arm64"
image_list   := image_local + ":multiarch"
# Not 8080. That is the port a developer is most likely to already have
# something on, and the failure then looks like a broken image.
image_port   := "18080"
image_ctr    := "tix-image-verify"
image_vol    := "tix-image-verify-data"
image_tar    := "tix-image.tar"

# One build path for every image this project produces, so the tag a person
# inspects locally and the tag the release workflow pushes cannot be assembled
# from different arguments. An empty PLATFORM means the host's.
_image-build PLATFORM TAG:
    #!/usr/bin/env bash
    set -euo pipefail
    # Read from go.mod rather than written here, so the runtime image's toolchain
    # cannot drift from the one the tests ran under.
    go_version=$(go mod edit -json | python3 -c 'import sys,json;print(json.load(sys.stdin)["Go"])')
    args=(build -f Containerfile
          --build-arg "GO_VERSION=$go_version"
          --build-arg "VERSION={{version}}"
          --build-arg "COMMIT={{commit}}"
          --build-arg "DATE={{date}}"
          -t "{{TAG}}")
    if [ -n "{{PLATFORM}}" ]; then
      args+=(--platform "{{PLATFORM}}")
    fi
    {{engine}} "${args[@]}" .

# The runtime image for this host.
image: (_image-build "" image_latest)

# Both published architectures, and a manifest list over them.
#
# No QEMU and no registry: the builder stage runs on the host architecture and
# Go cross-compiles to TARGETARCH, and the list is assembled from local storage.
# It is assembled here rather than only while publishing because a step that
# first runs during a release is a step nobody has ever run.
image-multiarch: (_image-build "linux/amd64" image_amd64) (_image-build "linux/arm64" image_arm64)
    #!/usr/bin/env bash
    set -euo pipefail
    if [ "{{engine}}" != "podman" ]; then
      echo "image-multiarch assembles the list with 'podman manifest'. docker cannot do" >&2
      echo "that from local images: 'docker manifest create' resolves names in a registry." >&2
      echo "run this with the default engine, or unset CONTAINER_ENGINE." >&2
      exit 1
    fi

    # The architecture of the binary inside each image, read from the ELF header
    # rather than from the image's own metadata. The metadata comes straight from
    # --platform, so it says arm64 whether or not the cross-compile happened: an
    # image built with TARGETARCH lost carries an amd64 binary and still labels
    # itself arm64, and the manifest list below would still look correct.
    probe=$(mktemp -d); trap 'rm -rf "$probe"' EXIT
    for spec in "{{image_amd64}}=62" "{{image_arm64}}=183"; do
      tag=${spec%=*}; want=${spec#*=}
      cid=$(podman create "$tag")
      podman cp "$cid:/usr/local/bin/tix" "$probe/tix"
      podman rm "$cid" >/dev/null
      got=$(python3 -c 'import sys,struct;f=open(sys.argv[1],"rb").read(20);print(struct.unpack_from("<H",f,18)[0])' "$probe/tix")
      if [ "$got" != "$want" ]; then
        echo "$tag holds an ELF e_machine $got binary, expected $want" >&2
        exit 1
      fi
      echo "$tag: e_machine $got"
      rm -f "$probe/tix"
    done

    podman manifest rm {{image_list}} >/dev/null 2>&1 || true
    podman manifest create {{image_list}} >/dev/null
    podman manifest add {{image_list}} containers-storage:{{image_amd64}} >/dev/null
    podman manifest add {{image_list}} containers-storage:{{image_arm64}} >/dev/null
    got=$(podman manifest inspect {{image_list}} | python3 -c \
      'import sys,json;print(" ".join(sorted(m["platform"]["os"]+"/"+m["platform"]["architecture"] for m in json.load(sys.stdin)["manifests"])))')
    if [ "$got" != "linux/amd64 linux/arm64" ]; then
      echo "manifest list holds [$got], expected [linux/amd64 linux/arm64]" >&2
      exit 1
    fi
    echo "manifest list {{image_list}}: $got"

# Run the image and prove it serves, rather than only that it built.
#
# The image published before this gate existed started, logged "listening" and
# reset every connection, because serve defaults to loopback and a loopback bind
# inside a network namespace reaches nobody. A build that succeeds proves
# nothing about that.
image-verify: image
    #!/usr/bin/env bash
    set -euo pipefail
    cleanup() {
      {{engine}} rm -f {{image_ctr}} >/dev/null 2>&1 || true
      {{engine}} volume rm -f {{image_vol}} >/dev/null 2>&1 || true
    }
    trap cleanup EXIT
    cleanup

    base="http://127.0.0.1:{{image_port}}"
    await() {
      for _ in $(seq 1 60); do
        if curl -fsS --max-time 2 "$base/healthz" >/dev/null 2>&1; then return 0; fi
        sleep 1
      done
      echo "the container never answered $base/healthz" >&2
      {{engine}} logs {{image_ctr}} >&2 || true
      return 1
    }

    # A volume, not a host bind mount: rootless podman maps the container's
    # 65532 to a subuid that cannot write a directory owned by the host user,
    # and the failure reads as the image being broken.
    {{engine}} volume create {{image_vol}} >/dev/null
    {{engine}} run -d --name {{image_ctr}} -v {{image_vol}}:/data \
      -p {{image_port}}:8080 {{image_latest}} >/dev/null
    await

    # The version the ldflags stamped, so neither a stale image nor something
    # else already listening on this port can satisfy this check.
    curl -fsS --max-time 5 "$base/healthz" | python3 -c \
      'import json,sys; d=json.load(sys.stdin); want={"status":"ok","version":sys.argv[1]}; bad={k:d.get(k) for k,v in want.items() if d.get(k)!=v}; sys.exit("/healthz reported %r, wanted %r" % (bad, want)) if bad else None' \
      "{{version}}"
    echo "healthz: ok at {{version}}"

    # The named checks, not only the top-level flag: a body that reported ready
    # with a failing database check would pass a looser assertion.
    curl -fsS --max-time 5 "$base/readyz" | python3 -c \
      'import json,sys; d=json.load(sys.stdin); c={x.get("name"):x.get("ok") for x in d.get("checks",[])}; bad=[k for k in ("database","migrations") if c.get(k) is not True]; sys.exit("/readyz reported ready=%r checks=%r, failing %r" % (d.get("ready"), c, bad)) if (d.get("ready") is not True or bad) else None'
    echo "readyz: database and migrations ok"

    # The signed-in-less landing template by name. A 200 carrying an error page
    # would satisfy a check that only looked for an HTML tag.
    # -L because an unauthenticated root redirects to /login, and the template
    # worth asserting is the one at the end of that.
    page=$(curl -fsSL --max-time 5 "$base/")
    if ! printf '%s' "$page" | grep -qF '<title>Sign in &middot; tix</title>'; then
      echo "the web UI did not render its sign-in template" >&2
      printf '%s' "$page" | head -20 >&2
      exit 1
    fi
    # The embedded assets, which are the part of the web UI a container can lose:
    # go:embed puts them in the binary, and nothing else in this gate would
    # notice if they stopped being served.
    css=$(curl -fsS --max-time 5 "$base/assets/app.css" | wc -c)
    if [ "$css" -lt 1000 ]; then
      echo "/assets/app.css served $css bytes, which is not the stylesheet" >&2
      exit 1
    fi
    echo "web: sign-in template and ${css}-byte stylesheet served"

    # The uid of the running server, not the image's declared USER. Reading the
    # image config would pass on an image whose entrypoint had dropped back to
    # root. The tix row specifically: podman's own ps appears in this listing as
    # root, so anything that scanned the whole output would find a 0.
    uid=$({{engine}} top {{image_ctr}} -eo uid,comm | awk '$2 == "tix" {print $1}')
    if [ "$uid" != "65532" ]; then
      echo "the server process runs as uid '${uid}', expected 65532" >&2
      {{engine}} top {{image_ctr}} -eo uid,comm >&2
      exit 1
    fi
    echo "nonroot: the server process runs as uid $uid"

    # A row written through the binary in the image, then read back from a
    # different container over the same volume. The container is destroyed and
    # replaced rather than restarted: a restart keeps the writable layer, so the
    # row would survive it wherever the database sat, and this check would pass
    # on an image whose /data mount did nothing. Unique per run, so a database
    # left behind by an earlier run could not satisfy it either.
    marker="persist-$$-${RANDOM}"
    {{engine}} exec {{image_ctr}} /usr/local/bin/tix task add "$marker" >/dev/null
    {{engine}} rm -f {{image_ctr}} >/dev/null
    {{engine}} run -d --name {{image_ctr}} -v {{image_vol}}:/data \
      -p {{image_port}}:8080 {{image_latest}} >/dev/null
    await
    {{engine}} exec {{image_ctr}} /usr/local/bin/tix task list -o json | python3 -c \
      'import json,sys; t=[x.get("title") for x in json.load(sys.stdin)]; sys.exit("over the replacement container /data holds titles %r, expected exactly one %r" % (t, sys.argv[1])) if t.count(sys.argv[1])!=1 else None' \
      "$marker"
    echo "persistence: $marker survived a replacement container on /data"

# Trivy against the built image, not the source tree.
#
# The filesystem scan reads go.mod and the working tree. This reads the layers,
# which is the only thing a person who pulls the image gets: the base image's
# own packages, the Go modules the shipped binary actually carries, and anything
# a build step baked in.
image-scan: image
    #!/usr/bin/env bash
    set -euo pipefail
    # A docker archive in the repository directory, because `just tool`
    # bind-mounts it and trivy in the toolbox container cannot otherwise reach
    # the engine's own storage.
    trap 'rm -f {{image_tar}}' EXIT
    {{engine}} save --format docker-archive -o {{image_tar}} {{image_latest}}
    just tool trivy image --input {{image_tar}} \
      --severity CRITICAL,HIGH --exit-code 1 \
      --ignorefile .trivyignore --scanners vuln,secret

# The tags one release publishes, printed one per line.
#
# At 0.x a minor bump is allowed to break things, and this project means it:
# release-please is configured bump-minor-pre-major. So the widest tag that can
# carry a compatibility promise is the minor series, and a bare major is
# deliberately absent. A `:0` tag would walk somebody from 0.5.x to 0.6.x across
# exactly the break the version scheme exists to announce, and they would never
# have typed a version to find out.
#
# latest is published because it is what somebody trying the project out types,
# and it is the one tag everybody already expects to move under them.
image-tags VERSION:
    #!/usr/bin/env bash
    set -euo pipefail
    v=$(printf '%s' '{{VERSION}}' | sed 's/^v//')
    case "$v" in
      *[!0-9.]* | *..* | .* | *.) echo "not a release version: '{{VERSION}}'" >&2; exit 1 ;;
    esac
    case "$v" in
      *.*.*) ;;
      *) echo "not a three-part version: '{{VERSION}}'" >&2; exit 1 ;;
    esac
    printf '%s\n%s\nlatest\n' "$v" "${v%.*}"

# The tag policy, asserted rather than described.
#
# A fixed version rather than this build's, so the expectation is written out in
# full and a reader can see what the policy is from the assertion alone.
image-tags-check:
    #!/usr/bin/env bash
    set -euo pipefail
    got=$(just image-tags v1.4.2)
    want=$(printf '1.4.2\n1.4\nlatest')
    if [ "$got" != "$want" ]; then
      echo "image tags for v1.4.2 are:" >&2; printf '%s\n' "$got" >&2
      echo "expected:" >&2; printf '%s\n' "$want" >&2
      exit 1
    fi
    # Named on its own, because this is the tag whose absence is the policy. The
    # equality check above would already catch it, but it would report "the list
    # differs" rather than the thing that actually matters.
    if printf '%s\n' "$got" | grep -qx 1; then
      echo "a bare major tag '1' is published: at 0.x that moves people across breaking changes" >&2
      exit 1
    fi
    # A version that is not a release must not quietly produce tags. `git
    # describe` on an untagged commit yields things like 0.5.0-2-gabc1234, and
    # publishing that plus latest from a working tree is worse than failing.
    for bad in v0.5.0-2-g6fd7de6 0.5 latest dev ""; do
      if just image-tags "$bad" >/dev/null 2>&1; then
        echo "image-tags accepted '$bad', which is not a release version" >&2
        exit 1
      fi
    done
    echo "image tags: $(printf '%s' "$got" | tr '\n' ' ')"

# Push the manifest list under the release tags, and write the digest those tags
# resolve to so the signature and the attestations can name it.
#
# The only recipe here that touches a registry, and part of no gate.
image-push REPO VERSION: image-multiarch
    #!/usr/bin/env bash
    set -euo pipefail
    for tag in $(just image-tags '{{VERSION}}'); do
      podman manifest push --all \
        --digestfile image-digest.txt \
        {{image_list}} "docker://{{REPO}}:$tag"
      echo "pushed {{REPO}}:$tag"
    done
    echo "digest: $(cat image-digest.txt)"

# The container image gate: build it, prove it serves, scan it, prove both
# published architectures build with the right binary inside, and prove the tag
# policy is what it claims.
image-gate: image image-verify image-scan image-multiarch image-tags-check

image-ci:
    {{engine}} build -f Containerfile.ci -t {{ci_image}} .

_ensure-ci-image:
    #!/usr/bin/env bash
    set -euo pipefail
    {{engine}} image exists {{ci_image}} 2>/dev/null || {{engine}} inspect {{ci_image}} >/dev/null 2>&1 || just image-ci

release-dry: (tool "goreleaser" "build" "--snapshot" "--clean")

# ---------------------------------------------------------------- aggregates

# Fast pre-push gate set. Run this before every commit.
check: fmt-check vet tidy-check lint mdlint yamllint actionlint shellcheck streamtest release-pr-files-test scenecheck test smoke jstest spec docs-check

# The entire CI suite, locally, in containers. Matches what GitHub runs.
ci: tidy-check fmt-check vet shards-check lint build pg-up test-shards cover-floor smoke jstest streamtest release-pr-files-test scenecheck sec vuln secrets trivy actionlint hadolint yamllint mdlint spec docs-check release-dry image-gate
    @echo ""
    @echo "all CI gates passed"

# Run a single named CI job in isolation, e.g. `just ci-job sec`.
ci-job JOB:
    just {{JOB}}

# ---------------------------------------------------------------- bench

# Latency budgets at the default small fixture, including postgres when it is up.
bench-budgets:
    #!/usr/bin/env bash
    set -euo pipefail
    if {{engine}} exec {{pg_name}} pg_isready -U tix -q 2>/dev/null; then
      export TIX_TEST_POSTGRES_DSN='{{pg_dsn}}'
      echo "postgres: included"
    else
      echo "postgres: not running, its run will skip (run: just pg-up)"
    fi
    go test ./internal/bench/ -v -run 'Test' -count=1

# The design target: a million tasks over fifty projects and five tenants.
# Seeding takes minutes; see internal/bench/README.md before running it.
bench-full ENGINE="postgres": pg-up
    TIX_BENCH_SIZE=full TIX_BENCH_ENGINE={{ENGINE}} TIX_TEST_POSTGRES_DSN='{{pg_dsn}}' \
      go test ./internal/bench/ -v -run 'Test' -count=1 -timeout 3h

# ---------------------------------------------------------------- load

# Seed a scratch server (three tenants, a thousand tasks with 5-50 KB
# descriptions), drive browsers, phones and agents at it, and fail when its
# peak RSS passes the budget: 128 MiB for the default four users. `--pg DSN`
# serves an empty PostgreSQL database instead of SQLite, `--target URL --token
# T` loads a running server read-only. The report lands in out/load/.
# See docs/testing.md#load-testing.
load *ARGS: build
    go run ./internal/loadtest/tixload --tix bin/{{binary}} {{ARGS}}

# Ten seconds, two users and a small seed: checks the tool works, not the
# server. The budget is off here; pass --max-rss to turn it back on.
load-smoke *ARGS: build
    go run ./internal/loadtest/tixload --tix bin/{{binary}} --users 2 --duration 10s \
      --tenants 2 --people 2 --tasks 120 --max-rss 0 --report out/load/smoke.json {{ARGS}}

# ── Demo recording ────────────────────────────────────────────────────────────
#
# A re-runnable product demo: a person plans work in the browser, a real Claude
# Code agent takes it from the CLI, a terminal board joins over SSH, and both
# surfaces repaint as the work lands. See demo/README.md.
#
# The agent is real, so no two takes match. Record a few, watch them, keep one.

demo_image := "localhost/tix-demo:latest"
demo_out   := "demo/out"

# Build the recording environment. Separate from `image`: that one is
# distroless and cannot host a terminal demo.
demo-image:
    #!/usr/bin/env bash
    set -euo pipefail
    just build
    {{engine}} build -f demo/Containerfile.demo -t {{demo_image}} .

# Record one take. Needs a credential for the agent in an env file; see
# demo/README.md for what goes in it and why it is not in the repo.
#
# It depends on demo-image, and that is not belt and braces. Containerfile.demo
# COPYs demo/scene and bin/tix into the image, and only demo/out is mounted, so
# a take records whatever was baked the last time the image was built. Editing
# a scene script and running just demo-record films the old one, silently and
# with a plausible result: two takes were spent that way, one on a tix without
# the fix being filmed and one on an agent script without it. The build is
# cached, so this costs nothing when nothing changed.
demo-record ENVFILE: demo-image
    #!/usr/bin/env bash
    set -euo pipefail
    [ -f "{{ENVFILE}}" ] || { echo "no env file at {{ENVFILE}}" >&2; exit 1; }
    mkdir -p {{demo_out}}
    rm -f {{demo_out}}/raw.mkv {{demo_out}}/scene.log {{demo_out}}/agent-*.err
    # --env-file rather than --env so the credential never enters the shell
    # that starts the container, and so it is not in anybody's process table.
    # --userns=keep-id maps the in-container uid to the host user, so the take
    # lands in demo/out owned by whoever ran this rather than by a subuid
    # nobody can delete without podman unshare.
    {{engine}} run --rm \
      --env-file "{{ENVFILE}}" \
      --userns=keep-id:uid=1000,gid=1000 \
      --hostname tix-demo \
      --shm-size 512m \
      -v "$PWD/{{demo_out}}:/out:Z" \
      {{demo_image}}
    echo
    echo "take: {{demo_out}}/raw.mkv"
    echo "log:  {{demo_out}}/scene.log"

# Record a take using this machine's own Claude Code sign-in, rather than a
# token in an env file.
#
# The credentials are COPIED into a scratch directory and that copy is what the
# container gets, never the real ~/.claude. Claude Code writes to its config as
# it runs, and a container should not be able to touch the sign-in of the person
# running it: a corrupted file would log you out of your own terminal.
#
# The copy still contains a live session, so it is made with umask 077, kept in
# the session scratchpad, and removed when the take ends.
demo-record-here: demo-image
    #!/usr/bin/env bash
    set -euo pipefail
    [ -f "$HOME/.claude/.credentials.json" ] || { echo "no Claude Code sign-in found; run: claude login" >&2; exit 1; }
    work=$(mktemp -d)
    trap 'rm -rf "$work"' EXIT
    ( umask 077
      mkdir -p "$work/.claude"
      cp "$HOME/.claude/.credentials.json" "$work/.claude/.credentials.json"
      if [ -f "$HOME/.claude.json" ]; then cp "$HOME/.claude.json" "$work/.claude.json"; fi
    )
    # ~/.claude.json is optional, and the copy above is conditional on it. An
    # unconditional -v on a path that was never copied makes podman create the
    # source as a DIRECTORY and bind-mount it over the file Claude Code reads,
    # which fails inside the container after the build and the copy have run.
    mounts=()
    if [ -f "$work/.claude.json" ]; then
      mounts+=(-v "$work/.claude.json:/home/demo/.claude.json:Z")
    fi
    mkdir -p {{demo_out}}
    rm -f {{demo_out}}/raw.mkv {{demo_out}}/scene.log {{demo_out}}/agent-*.err
    {{engine}} run --rm \
      --userns=keep-id:uid=1000,gid=1000 \
      --hostname tix-demo \
      --shm-size 512m \
      -v "$work/.claude:/home/demo/.claude:Z" \
      ${mounts[@]+"${mounts[@]}"} \
      -v "$PWD/{{demo_out}}:/out:Z" \
      {{demo_image}}
    echo
    echo "take: {{demo_out}}/raw.mkv"

# Rehearse the scene with no agent and no credentials.
#
# Everything is real except the two things that cost money: the stubs drive the
# same tix commands over the same server, so the layout, the pane widths, the
# colours and every beat downstream are exactly what a paid take would film.
# Use it for anything about how the frame looks, and keep the paid takes for
# what the agents actually say.
demo-rehearse: demo-image
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p {{demo_out}}
    rm -f {{demo_out}}/raw.mkv {{demo_out}}/scene.log {{demo_out}}/agent-*.err
    {{engine}} run --rm \
      --userns=keep-id:uid=1000,gid=1000 \
      --hostname tix-demo \
      --shm-size 512m \
      -e SCENE_PLANNER=/home/demo/scene/planner-stub.sh \
      -e SCENE_AGENT=/home/demo/scene/agent-stub.sh \
      -v "$PWD/{{demo_out}}:/out:Z" \
      {{demo_image}}
    echo
    echo "rehearsal: {{demo_out}}/raw.mkv"

# Record a take you can watch while it runs, on a vnc port.
#
# The container keeps its own display either way. Sharing the host X socket
# would put these windows on your desktop, which is worse in both directions:
# the host window manager would place them, and a capture of the display would
# be a capture of your screen.
demo-watch ENVFILE: demo-image
    #!/usr/bin/env bash
    set -euo pipefail
    [ -f "{{ENVFILE}}" ] || { echo "no env file at {{ENVFILE}}" >&2; exit 1; }
    mkdir -p {{demo_out}}
    rm -f {{demo_out}}/raw.mkv {{demo_out}}/scene.log {{demo_out}}/agent-*.err
    echo "connect a vnc viewer to 127.0.0.1:5900 once this starts"
    {{engine}} run --rm \
      --env-file "{{ENVFILE}}" --env SCENE_VNC=1 \
      --userns=keep-id:uid=1000,gid=1000 \
      --hostname tix-demo \
      --shm-size 512m \
      -p 127.0.0.1:5900:5900 \
      -v "$PWD/{{demo_out}}:/out:Z" \
      {{demo_image}}

# Every second of the take as one tiled image.
#
# This is the leak check, and it is not optional. A container cannot be
# inspected after the fact for what it drew on screen, so the only honest way
# to know a take carries nothing identifying is for a person to look at every
# frame of it before it is published.
demo-contact-sheet:
    #!/usr/bin/env bash
    set -euo pipefail
    [ -f {{demo_out}}/raw.mkv ] || { echo "no take yet" >&2; exit 1; }
    ffmpeg -nostdin -loglevel error -y -i {{demo_out}}/raw.mkv \
      -vf "fps=1,scale=480:-1,tile=6x8" {{demo_out}}/contact-%02d.png
    echo "review every frame before publishing:"
    ls -1 {{demo_out}}/contact-*.png

# Turn the take into mp4, webm, gif and a poster.
demo-encode:
    ./demo/encode.sh {{demo_out}}

# Everything, in order, stopping before anything is published.
demo: demo-image
    @echo "now: just demo-record <envfile>, then demo-contact-sheet, then demo-encode"
