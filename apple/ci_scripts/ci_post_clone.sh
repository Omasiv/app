#!/usr/bin/env bash
# Xcode Cloud runs this after it clones the repository, before it reads the packages (ADR 0269). It gives the project the tag's version,
# and builds the Go core, which is not committed, for the platform of this build.
#
# Xcode Cloud sets CI, CI_TAG when a tag started the build, and CI_PRODUCT_PLATFORM (iOS or macOS).
set -euo pipefail

if [ -z "${CI:-}" ]; then
	echo "ci_post_clone: this changes the project's version, so it runs only on Xcode Cloud" >&2
	exit 1
fi
root=$(cd "$(dirname "$0")/../.." && pwd)

# First the version, so that a wrong tag fails at once.
if [ -n "${CI_TAG:-}" ]; then
	values=$("$root/scripts/release/version.sh" "$CI_TAG")
	base=$(sed -n 's/^base=//p' <<<"$values")
	BASE=$base perl -pi -e 's/(MARKETING_VERSION = )[^;]+;/$1$ENV{BASE};/' "$root/apple/apple.xcodeproj/project.pbxproj"
	# The whole version, for What's New and feedback (ADR 0272). Apple's own field can't hold the beta.
	version=$(sed -n 's/^version=//p' <<<"$values")
	plist="$root/apple/Omasiv-Info.plist"
	VERSION=$version perl -pi -e 's/\$\(OMASIV_VERSION\)/$ENV{VERSION}/' "$plist"
	if ! grep -qF "<string>$version</string>" "$plist"; then
		echo "ci_post_clone: the version could not be put in $plist" >&2
		exit 1
	fi
	echo "ci_post_clone: the version is $version"
else
	echo "ci_post_clone: no tag started this build, so the version stays the project's. Don't submit it."
fi

case "${CI_PRODUCT_PLATFORM:-}" in
iOS) targets=ios/arm64 ;;
macOS) targets=macos ;;
*) targets=ios/arm64,macos ;;
esac

# Homebrew's Go fetches the version that the core asks for, and checks it.
HOMEBREW_NO_AUTO_UPDATE=1 HOMEBREW_NO_INSTALL_CLEANUP=1 brew install go
GOTOOLCHAIN=go$(sed -n 's/^go //p' "$root/core/go.mod")
export GOTOOLCHAIN
PATH="$(go env GOPATH)/bin:$PATH"
export PATH
"$root/scripts/release/install-gomobile.sh"
OMASIV_CORE_TARGETS=$targets "$root/scripts/build-core-xcframework.sh"
