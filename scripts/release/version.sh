#!/usr/bin/env bash
# Validates a release tag against desktop/build/config.yml and prints the version
# lines for the release workflow.
#
# Usage: version.sh <tag> [config.yml]
#   <tag>       vX.Y.Z (stable) or vX.Y.Z-beta.N (prerelease)
#   config.yml  defaults to desktop/build/config.yml; its info.version must equal X.Y.Z
#
# On success, prints (append to $GITHUB_OUTPUT):
#   version=X.Y.Z[-beta.N]   the value for -ldflags "-X main.version=..." (no leading v)
#   base=X.Y.Z               the numeric base version
#   prerelease=true|false    true when the tag contains "-"
# On failure, prints nothing to stdout and exits 1.
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: version.sh <tag> [config.yml]" >&2
  exit 1
fi

tag=$1
root=$(cd "$(dirname "$0")/../.." && pwd)
config=${2:-$root/desktop/build/config.yml}

if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[0-9]+)?$ ]]; then
  echo "version.sh: tag '$tag' must look like vX.Y.Z or vX.Y.Z-beta.N" >&2
  exit 1
fi

version=${tag#v}
base=${version%%-*}
case $version in
  *-*) prerelease=true ;;
  *) prerelease=false ;;
esac

if [ ! -f "$config" ]; then
  echo "version.sh: config file $config not found" >&2
  exit 1
fi

# Read info.version: the first "  version:" line inside the top-level info: block.
configured=$(awk '
  /^info:/ { in_info = 1; next }
  /^[^[:space:]#]/ { in_info = 0 }
  in_info && /^  version:/ {
    sub(/^  version:[[:space:]]*/, "")
    sub(/[[:space:]]*#.*$/, "")
    gsub(/"/, "")
    print
    exit
  }' "$config")

if [ -z "$configured" ]; then
  echo "version.sh: no info.version found in $config" >&2
  exit 1
fi

if [ "$configured" != "$base" ]; then
  echo "version.sh: $config has info.version '$configured' but tag $tag needs '$base'." >&2
  echo "version.sh: set info.version to '$base' (numeric only: macOS bundle versions must be numeric)," >&2
  echo "version.sh: then run 'wails3 task common:update:build-assets' in desktop/." >&2
  exit 1
fi

printf 'version=%s\nbase=%s\nprerelease=%s\n' "$version" "$base" "$prerelease"
