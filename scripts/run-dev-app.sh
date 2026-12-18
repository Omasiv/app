#!/usr/bin/env bash
# Builds the Debug Omasiv app for macOS and opens it. A debug build reads the development data folder (omasiv-dev,
# ADR 0097), never the real data. The app is signed with the team's development identity, so iCloud and the keychain work.
set -euo pipefail

root="$(cd "$(dirname "$0")/.." && pwd)"
project="$root/apple/apple.xcodeproj"
args=(-project "$project" -scheme Omasiv -configuration Debug -destination 'generic/platform=macOS')

xcodebuild "${args[@]}" build

settings="$(xcodebuild "${args[@]}" -showBuildSettings)"
products_dir="$(printf '%s\n' "$settings" | awk -F' = ' '/^ *BUILT_PRODUCTS_DIR = /{print $2; exit}')"
product_name="$(printf '%s\n' "$settings" | awk -F' = ' '/^ *FULL_PRODUCT_NAME = /{print $2; exit}')"

if [ -z "$products_dir" ] || [ -z "$product_name" ]; then
	echo "run-dev-app: could not find the built app" >&2
	exit 1
fi

echo "run-dev-app: opening $products_dir/$product_name"
open -n "$products_dir/$product_name"
