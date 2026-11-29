#!/usr/bin/env bash
# Tests version.sh against good and bad tags. Each case uses a temp copy of
# desktop/build/config.yml (or a stub) with info.version set for that case.
# No network. Run from anywhere: scripts/release/version_test.sh
set -euo pipefail

here=$(cd "$(dirname "$0")" && pwd)
src="$here/../../desktop/build/config.yml"
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

checks=0
failures=0

# config_for <info.version>: writes a copy of config.yml with that info.version.
config_for() {
  local path="$tmp/config-$1.yml"
  if [ ! -f "$path" ]; then
    sed -E "s/^(  version: )\"[^\"]*\"/\1\"$1\"/" "$src" > "$path"
    if ! grep -qx "  version: \"$1\".*" "$path"; then
      echo "test setup: could not set info.version in the config copy" >&2
      exit 1
    fi
  fi
  printf '%s' "$path"
}

pass() {
  checks=$((checks + 1))
}

fail() {
  checks=$((checks + 1))
  failures=$((failures + 1))
  echo "FAIL: $1" >&2
}

# expect_ok <tag> <config version> <expected stdout>
expect_ok() {
  local tag=$1 cfg=$2 want=$3 got
  if got=$("$here/version.sh" "$tag" "$(config_for "$cfg")" 2>"$tmp/err"); then
    if [ "$got" = "$want" ]; then
      pass
    else
      fail "$tag (config $cfg): got [$got], want [$want]"
    fi
  else
    fail "$tag (config $cfg): exited non-zero: $(cat "$tmp/err")"
  fi
}

# expect_fail <tag> <config version>
expect_fail() {
  local tag=$1 cfg=$2 got
  if got=$("$here/version.sh" "$tag" "$(config_for "$cfg")" 2>"$tmp/err"); then
    fail "$tag (config $cfg): accepted, output [$got]"
  elif [ -n "$got" ]; then
    fail "$tag (config $cfg): wrote to stdout on failure: [$got]"
  elif [ ! -s "$tmp/err" ]; then
    fail "$tag (config $cfg): failed without a message"
  else
    pass
  fi
}

stable() {
  printf 'version=%s\nbase=%s\nprerelease=false' "$1" "$1"
}

beta() {
  printf 'version=%s\nbase=%s\nprerelease=true' "$1" "$2"
}

# Good tags.
expect_ok v1.2.3 1.2.3 "$(stable 1.2.3)"
expect_ok v0.10.12 0.10.12 "$(stable 0.10.12)"
expect_ok v1.2.3-beta.4 1.2.3 "$(beta 1.2.3-beta.4 1.2.3)"
expect_ok v1.0.0-beta.10 1.0.0 "$(beta 1.0.0-beta.10 1.0.0)"

# Bad tags, with a config that matches the base where that is the only problem.
expect_fail 1.2.3 1.2.3          # missing v
expect_fail v1.2 1.2             # two parts
expect_fail v1.2.3.4 1.2.3       # four parts
expect_fail v1.2.3-rc.1 1.2.3    # unsupported prerelease label
expect_fail v1.2.3-beta 1.2.3    # beta without a number
expect_fail v1.2.3-beta.1.2 1.2.3
expect_fail v1.2.3+build 1.2.3   # build metadata
expect_fail "" 1.2.3             # empty tag

# Config mismatches.
expect_fail v1.2.4 1.2.3         # stable base differs from config
expect_fail v1.2.3-beta.1 1.2.4  # beta base differs from config
expect_fail v1.2.3 1.2.3-beta.1  # config must hold the numeric base only

# Config without info.version.
printf 'version: "3"\n' > "$tmp/no-info.yml"
if "$here/version.sh" v1.2.3 "$tmp/no-info.yml" >/dev/null 2>&1; then
  fail "config without info.version was accepted"
else
  pass
fi

# Missing config file.
if "$here/version.sh" v1.2.3 "$tmp/does-not-exist.yml" >/dev/null 2>&1; then
  fail "missing config file was accepted"
else
  pass
fi

# Wrong argument count.
if "$here/version.sh" >/dev/null 2>&1; then
  fail "no arguments was accepted"
else
  pass
fi

if [ "$failures" -ne 0 ]; then
  echo "version_test.sh: $failures of $checks checks failed" >&2
  exit 1
fi
echo "version_test.sh: all $checks checks passed"
