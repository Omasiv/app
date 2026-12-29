#!/usr/bin/env bash
# Installs the gomobile that scripts/build-core-xcframework.sh needs, and its gobind, at one version, and puts them on the PATH of the
# workflow's next steps.
set -euo pipefail

version=v0.0.0-20261011034528-197770444867
go install "golang.org/x/mobile/cmd/gomobile@$version" "golang.org/x/mobile/cmd/gobind@$version"
if [ -n "${GITHUB_PATH:-}" ]; then echo "$(go env GOPATH)/bin" >>"$GITHUB_PATH"; fi
