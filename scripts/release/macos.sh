#!/usr/bin/env bash
# Builds the Mac app for the direct download, signs it with the Developer ID, and has Apple notarize it (ADR 0268).
# scripts/build-core-xcframework.sh runs first.
#
#   macos.sh <version> <base version> <build number> <folder for the result>
#
# The environment has the secrets that .github/workflows/release.yml lists. They are never printed: no xtrace here.
# Writes omasiv-<version>-macos.dmg, the name the website looks for, and SHA256SUMS.
set -euo pipefail

if [ "$#" -ne 4 ]; then
	echo "usage: macos.sh <version> <base version> <build number> <folder>" >&2
	exit 1
fi
for name in APPLE_CERTIFICATE APPLE_CERTIFICATE_PASSWORD APPLE_PROFILE_APP APPLE_PROFILE_SHARE \
	APPLE_PROFILE_WIDGETS APPLE_API_KEY APPLE_API_KEY_ID APPLE_API_ISSUER; do
	if [ -z "${!name:-}" ]; then
		echo "macos.sh: the secret $name is not set" >&2
		exit 1
	fi
done

version=$1 base=$2 build=$3
mkdir -p "$4"
out=$(cd "$4" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
team=8QB9GBLWP5
work=$(mktemp -d)
chmod 700 "$work"
keychain="$work/signing.keychain-db"
profiles="$HOME/Library/Developer/Xcode/UserData/Provisioning Profiles"
installed=()

cleanup() {
	security delete-keychain "$keychain" >/dev/null 2>&1 || true
	for file in ${installed[@]+"${installed[@]}"}; do rm -f "$file"; done
	rm -rf "$work"
}
trap cleanup EXIT

# A keychain for this run only, in front of the ones that are there.
password=$(openssl rand -hex 32)
printf '%s' "$APPLE_CERTIFICATE" | base64 -d >"$work/certificate.p12"
security create-keychain -p "$password" "$keychain"
security set-keychain-settings -lut 21600 "$keychain"
security unlock-keychain -p "$password" "$keychain"
security import "$work/certificate.p12" -k "$keychain" -P "$APPLE_CERTIFICATE_PASSWORD" -T /usr/bin/codesign >/dev/null
security set-key-partition-list -S apple-tool:,apple: -s -k "$password" "$keychain" >/dev/null
others=()
while IFS= read -r line; do
	line=${line#*\"}
	others+=("${line%\"*}")
done < <(security list-keychains -d user)
security list-keychains -d user -s "$keychain" ${others[@]+"${others[@]}"}

# Installs a profile where Xcode looks, and sets $uuid.
install_profile() {
	local file="$work/$2.provisionprofile" plist="$work/$2.plist" id
	printf '%s' "$1" | base64 -d >"$file"
	security cms -D -i "$file" -o "$plist"
	id=$(/usr/libexec/PlistBuddy -c 'Print :Entitlements:com.apple.application-identifier' "$plist")
	if [ "$id" != "$team.$2" ]; then
		echo "macos.sh: the profile for $2 is for $id" >&2
		exit 1
	fi
	uuid=$(/usr/libexec/PlistBuddy -c 'Print :UUID' "$plist")
	mkdir -p "$profiles"
	cp "$file" "$profiles/$uuid.provisionprofile"
	installed+=("$profiles/$uuid.provisionprofile")
}
install_profile "$APPLE_PROFILE_APP" com.omasiv.app
app_profile=$uuid
install_profile "$APPLE_PROFILE_SHARE" com.omasiv.app.share
share_profile=$uuid
install_profile "$APPLE_PROFILE_WIDGETS" com.omasiv.app.widgets
widgets_profile=$uuid

# The project signs by itself with a developer's account, which a runner does not have. Each target finds its own profile by
# its name; the packages have none.
cat >"$work/signing.xcconfig" <<XCCONFIG
CODE_SIGN_STYLE = Manual
CODE_SIGN_IDENTITY = Developer ID Application
CODE_SIGN_IDENTITY[sdk=macosx*] = Developer ID Application
DEVELOPMENT_TEAM = $team
PROVISIONING_PROFILE_SPECIFIER = \$(OMASIV_PROFILE_\$(TARGET_NAME))
OMASIV_PROFILE_Omasiv = $app_profile
OMASIV_PROFILE_OmasivShare = $share_profile
OMASIV_PROFILE_OmasivWidgets = $widgets_profile
XCCONFIG

xcodebuild archive -quiet -project "$root/apple/apple.xcodeproj" -scheme Omasiv -configuration Release-DeveloperID \
	-destination 'generic/platform=macOS' -derivedDataPath "$work/derived" -archivePath "$work/Omasiv.xcarchive" \
	-xcconfig "$work/signing.xcconfig" MARKETING_VERSION="$base" CURRENT_PROJECT_VERSION="$build" \
	OMASIV_VERSION="$version"

# The export sets what a build for users needs: iCloud's production data, a timestamp, and no debugger.
cat >"$work/export.plist" <<PLIST
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>method</key><string>developer-id</string>
	<key>teamID</key><string>$team</string>
	<key>signingStyle</key><string>manual</string>
	<key>signingCertificate</key><string>Developer ID Application</string>
	<key>iCloudContainerEnvironment</key><string>Production</string>
	<key>provisioningProfiles</key>
	<dict>
		<key>com.omasiv.app</key><string>$app_profile</string>
		<key>com.omasiv.app.share</key><string>$share_profile</string>
		<key>com.omasiv.app.widgets</key><string>$widgets_profile</string>
	</dict>
</dict>
</plist>
PLIST
xcodebuild -exportArchive -archivePath "$work/Omasiv.xcarchive" -exportOptionsPlist "$work/export.plist" \
	-exportPath "$work/export"
app="$work/export/Omasiv.app"
codesign --verify --deep --strict "$app"
# The app shows What's New and looks for updates by this (ADR 0272).
if [ "$(plutil -extract OmasivVersion raw -o - "$app/Contents/Info.plist")" != "$version" ]; then
	echo "macos.sh: the app does not have the version $version" >&2
	exit 1
fi

key="$work/key.p8"
printf '%s' "$APPLE_API_KEY" | base64 -d >"$key"

# Sends a file to Apple and waits. The log says why when it is refused.
notarize() {
	local answer id
	answer=$(xcrun notarytool submit "$1" --key "$key" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER" \
		--wait --timeout 45m --output-format json) || true
	echo "$answer"
	if [ "$(printf '%s' "$answer" | plutil -extract status raw -o - - 2>/dev/null)" != Accepted ]; then
		id=$(printf '%s' "$answer" | plutil -extract id raw -o - - 2>/dev/null || true)
		if [ -n "$id" ]; then
			xcrun notarytool log "$id" --key "$key" --key-id "$APPLE_API_KEY_ID" --issuer "$APPLE_API_ISSUER" >&2 || true
		fi
		echo "macos.sh: Apple did not notarize $(basename "$1")" >&2
		exit 1
	fi
}

# The app has its own ticket too, so it opens without a network once it is out of the image.
ditto -c -k --keepParent "$app" "$work/app.zip"
notarize "$work/app.zip"
xcrun stapler staple "$app"

mkdir "$work/image"
ditto "$app" "$work/image/Omasiv.app"
ln -s /Applications "$work/image/Applications"
dmg="$out/omasiv-$version-macos.dmg"
# On GitHub's machines this can fail with "Resource busy", and work a moment later.
for try in 1 2 3 4 5; do
	if hdiutil create -volname Omasiv -srcfolder "$work/image" -format UDZO -ov "$dmg"; then break; fi
	if [ "$try" = 5 ]; then
		echo "macos.sh: the disk image could not be made" >&2
		exit 1
	fi
	sleep 15
done
codesign --timestamp --sign "Developer ID Application" "$dmg"
notarize "$dmg"
xcrun stapler staple "$dmg"
spctl --assess --type open --context context:primary-signature "$dmg"

(cd "$out" && shasum -a 256 ./*.dmg | sed 's# \./# #' >SHA256SUMS)
echo "macos.sh: wrote $dmg"
