#!/usr/bin/env bash
# Builds the Go core for Apple as one xcframework (ADR 0001, ADR 0095): macOS, iOS and the iOS Simulator.
# The output goes to apple/Packages/OmasivCore/OmasivCore.xcframework, which is not committed.
#
# OMASIV_CORE_TARGETS builds fewer of them, as gomobile names them: "macos,ios/arm64".
#
# gomobile needs golang.org/x/mobile in the module it binds, so the build runs in a copy of core/. The copy gets the
# tool; the repository's go.mod and go.sum are not changed.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
out="$root/apple/Packages/OmasivCore/OmasivCore.xcframework"

if ! command -v gomobile >/dev/null 2>&1; then
	echo "build-core-xcframework: gomobile is not installed. Install it with: go install golang.org/x/mobile/cmd/gomobile@latest" >&2
	exit 1
fi

work="$(mktemp -d "${TMPDIR:-/tmp}/omasiv-core.XXXXXX")"
trap 'rm -rf "$work"' EXIT

cp -R "$root/core" "$work/core"
cd "$work/core"
go get -tool golang.org/x/mobile/cmd/gobind
go mod tidy
# The notices in About list what this copy builds (ADR 0158).
python3 "$root/scripts/gen-acknowledgements.py" --core "$work/core"

# gomobile compiles all five targets at once, and the image decoders take 3 GB of memory each time. GitHub's machine has 7 GB, so there
# the builds take turns: gomobile finds this go first, which waits for the one before it.
if [ -n "${CI:-}" ]; then
	mkdir "$work/bin"
	cat >"$work/bin/go" <<SHIM
#!/bin/sh
if [ "\$1" = build ]; then exec /usr/bin/lockf -k "$work/build.lock" "$(command -v go)" "\$@"; fi
exec "$(command -v go)" "\$@"
SHIM
	chmod +x "$work/bin/go"
	export PATH="$work/bin:$PATH"
fi

rm -rf "$out"
mkdir -p "$(dirname "$out")"
gomobile bind -target="${OMASIV_CORE_TARGETS:-ios,iossimulator,macos}" -tags nodynamic,wasm2go -o "$out" ./bridge
echo "build-core-xcframework: wrote $out"
