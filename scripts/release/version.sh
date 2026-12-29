#!/usr/bin/env bash
# Checks a release tag and prints what the workflow needs from it, for $GITHUB_OUTPUT.
#
#   version.sh vX.Y.Z | vX.Y.Z-beta.N
#
#   version=X.Y.Z[-beta.N]
#   base=X.Y.Z               what the app's own version can hold
#   prerelease=true|false
set -euo pipefail

tag=${1:?usage: version.sh <tag>}
if [[ ! $tag =~ ^v[0-9]+\.[0-9]+\.[0-9]+(-beta\.[0-9]+)?$ ]]; then
	echo "version.sh: '$tag' must look like vX.Y.Z or vX.Y.Z-beta.N" >&2
	exit 1
fi
version=${tag#v}
prerelease=false
if [[ $version == *-* ]]; then prerelease=true; fi
printf 'version=%s\nbase=%s\nprerelease=%s\n' "$version" "${version%%-*}" "$prerelease"
