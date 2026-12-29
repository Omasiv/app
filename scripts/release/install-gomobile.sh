#!/usr/bin/env bash
# Installs the gomobile that scripts/build-core-xcframework.sh needs, at one version, and puts it on the PATH of the
# workflow's next steps.
set -euo pipefail

go install golang.org/x/mobile/cmd/gomobile@v0.0.0-20261011034528-197770444867
if [ -n "${GITHUB_PATH:-}" ]; then echo "$(go env GOPATH)/bin" >>"$GITHUB_PATH"; fi
