#!/usr/bin/env bash
# Packages the universal macOS app that `wails3 task darwin:package:universal`
# left in desktop/bin, then signs and notarizes it when the Apple secrets are set.
#
# Usage: macos.sh <version> <outdir>
#
# Optional environment (signing and notarization need the whole set; a partial
# set fails the build instead of quietly shipping an unsigned app):
#   APPLE_CERTIFICATE            Developer ID Application certificate, base64 of the .p12
#   APPLE_CERTIFICATE_PASSWORD   password of the .p12
#   APPLE_SIGNING_IDENTITY       e.g. "Developer ID Application: Name (TEAMID)"
#   APPLE_API_KEY               App Store Connect API key (.p8), base64
#   APPLE_API_KEY_ID            key id
#   APPLE_API_ISSUER            issuer id
#
# Writes into <outdir>:
#   omasiv-<version>-macos.dmg               for people (notarized and stapled when signed)
#   omasiv_<version>_darwin_arm64-amd64.zip  the .app, for the in-app updater
# With GITHUB_OUTPUT set, appends signed=true|false.
#
# Secret values are never echoed; the script does not run with xtrace.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: macos.sh <version> <outdir>" >&2
  exit 1
fi

version=$1
mkdir -p "$2"
outdir=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
app="$root/desktop/bin/omasiv.app"
work=$(mktemp -d)
keychain=""
restore_keychains=""

cleanup() {
  if [ -n "$keychain" ]; then
    # shellcheck disable=SC2086 # the saved keychain list is a list of words
    [ -n "$restore_keychains" ] && security list-keychains -d user -s $restore_keychains >/dev/null 2>&1 || true
    security delete-keychain "$keychain" >/dev/null 2>&1 || true
  fi
  rm -rf "$work"
}
trap cleanup EXIT

if [ ! -d "$app" ]; then
  echo "macos.sh: $app not found; run 'wails3 task darwin:package:universal' in desktop/ first" >&2
  exit 1
fi

signed=false
if [ -n "${APPLE_CERTIFICATE:-}" ]; then
  for name in APPLE_CERTIFICATE_PASSWORD APPLE_SIGNING_IDENTITY APPLE_API_KEY APPLE_API_KEY_ID APPLE_API_ISSUER; do
    if [ -z "${!name:-}" ]; then
      echo "macos.sh: $name is required when APPLE_CERTIFICATE is set" >&2
      exit 1
    fi
  done

  # A throwaway keychain holds the certificate for this run only.
  keychain="$work/signing.keychain-db"
  keychain_password=$(openssl rand -hex 32)
  restore_keychains=$(security list-keychains -d user | xargs)
  printf '%s' "$APPLE_CERTIFICATE" | base64 -d > "$work/certificate.p12"
  security create-keychain -p "$keychain_password" "$keychain" >/dev/null
  security set-keychain-settings -lut 21600 "$keychain"
  security unlock-keychain -p "$keychain_password" "$keychain"
  security import "$work/certificate.p12" -k "$keychain" -P "$APPLE_CERTIFICATE_PASSWORD" \
    -T /usr/bin/codesign -T /usr/bin/security >/dev/null
  security set-key-partition-list -S apple-tool:,apple: -s -k "$keychain_password" "$keychain" >/dev/null
  # shellcheck disable=SC2086
  security list-keychains -d user -s "$keychain" $restore_keychains

  xattr -cr "$app"
  codesign --force --options runtime --timestamp --deep \
    --sign "$APPLE_SIGNING_IDENTITY" "$app"
  codesign --verify --deep --strict "$app"
  signed=true
else
  echo "macos.sh: Apple signing secrets not set; the app stays ad-hoc signed and is not notarized" >&2
fi

# The updater asset: the signed .app, zipped so that it unpacks to omasiv.app.
# The name carries "darwin" and both "arm64" and "amd64" for the updater's asset match.
ditto -c -k --keepParent "$app" "$outdir/omasiv_${version}_darwin_arm64-amd64.zip"

# The disk image. The Task builds it from the .app; it must not contain "darwin".
(cd "$root/desktop" && wails3 task darwin:create:dmg)
shopt -s nullglob
dmgs=("$root"/desktop/bin/*.dmg)
if [ "${#dmgs[@]}" -ne 1 ]; then
  echo "macos.sh: expected one .dmg in desktop/bin, found ${#dmgs[@]}" >&2
  exit 1
fi
dmg="$work/omasiv-${version}-macos.dmg"
cp "${dmgs[0]}" "$dmg"

if [ "$signed" = true ]; then
  codesign --force --timestamp --sign "$APPLE_SIGNING_IDENTITY" "$dmg"

  key="$work/AuthKey_${APPLE_API_KEY_ID}.p8"
  printf '%s' "$APPLE_API_KEY" | base64 -d > "$key"
  chmod 600 "$key"
  notary=$(xcrun notarytool submit "$dmg" --key "$key" --key-id "$APPLE_API_KEY_ID" \
    --issuer "$APPLE_API_ISSUER" --wait --output-format json) || {
    echo "$notary" >&2
    echo "macos.sh: notarytool failed" >&2
    exit 1
  }
  echo "$notary"
  if ! printf '%s' "$notary" | grep -Eq '"status"[[:space:]]*:[[:space:]]*"Accepted"'; then
    echo "macos.sh: notarization was not accepted (see the JSON above)" >&2
    exit 1
  fi
  xcrun stapler staple "$dmg"
  xcrun stapler validate "$dmg"
fi

cp "$dmg" "$outdir/omasiv-${version}-macos.dmg"

if [ -n "${GITHUB_OUTPUT:-}" ]; then
  echo "signed=$signed" >> "$GITHUB_OUTPUT"
fi
echo "macos.sh: wrote $(ls "$outdir" | tr '\n' ' ')"
