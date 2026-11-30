#!/usr/bin/env bash
# Writes the Homebrew cask and the Scoop manifest for a published release and pushes them to the
# webxsid/homebrew-tap and webxsid/scoop-bucket repositories (ADR 0072). A beta tag updates the
# omasiv-beta files; a stable tag updates omasiv.
#
# Usage: publish_package_managers.sh <tag> <SHA256SUMS>
#
# Environment:
#   HOMEBREW_TAP_GITHUB_TOKEN    push access to webxsid/homebrew-tap (contents: write)
#   SCOOP_BUCKET_GITHUB_TOKEN    push access to webxsid/scoop-bucket (contents: write)
#   PACKAGE_DRY_RUN=1            write the files to a temporary directory, print them, push nothing
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: $0 <tag> <SHA256SUMS>" >&2
  exit 1
fi
TAG="$1"
SUMS="$2"
VERSION="${TAG#v}"
case "$VERSION" in
  *-beta*) BASE=omasiv-beta ;;
  *) BASE=omasiv ;;
esac
RELEASE_URL="https://github.com/Omasiv/app/releases/download/${TAG}"
DMG="omasiv-${VERSION}-macos.dmg"
WIN_ZIP="omasiv_${VERSION}_windows_amd64.zip"

# sha256 of one release file, from SHA256SUMS. A missing or repeated entry stops the release.
sum_of() {
  local hashes
  hashes="$(awk -v f="$1" '$2 == f { print $1 }' "$SUMS")"
  if [ -z "$hashes" ] || [ "$(printf '%s\n' "$hashes" | wc -l)" -ne 1 ]; then
    echo "SHA256SUMS must list $1 exactly once" >&2
    exit 1
  fi
  printf '%s\n' "$hashes"
}
DMG_SHA="$(sum_of "$DMG")"
WIN_SHA="$(sum_of "$WIN_ZIP")"

WORK="$(mktemp -d)"
trap 'rm -rf "$WORK"' EXIT

cat >"$WORK/${BASE}.rb" <<EOF
cask "${BASE}" do
  version "${VERSION}"
  sha256 "${DMG_SHA}"

  url "https://github.com/Omasiv/app/releases/download/v#{version}/omasiv-#{version}-macos.dmg"
  name "omasiv"
  desc "Write Markdown sites straight into their git repository"
  homepage "https://github.com/Omasiv/app"

  # The app checks for updates itself (ADR 0073), so brew upgrade leaves it alone unless --greedy.
  auto_updates true
  depends_on macos: :monterey

  app "omasiv.app"
end
EOF

cat >"$WORK/${BASE}.json" <<EOF
{
  "version": "${VERSION}",
  "description": "Write Markdown sites straight into their git repository",
  "homepage": "https://github.com/Omasiv/app",
  "license": "AGPL-3.0-or-later",
  "architecture": {
    "64bit": {
      "url": "${RELEASE_URL}/${WIN_ZIP}",
      "hash": "${WIN_SHA}"
    }
  },
  "bin": "omasiv.exe",
  "shortcuts": [["omasiv.exe", "omasiv"]]
}
EOF

if [ -n "${PACKAGE_DRY_RUN:-}" ]; then
  mkdir -p "$WORK/out"
  cp "$WORK/${BASE}.rb" "$WORK/${BASE}.json" "$WORK/out/"
  echo "dry run: wrote $WORK/out (nothing pushed)"
  cat "$WORK/out/${BASE}.rb" "$WORK/out/${BASE}.json"
  trap - EXIT
  exit 0
fi

: "${HOMEBREW_TAP_GITHUB_TOKEN:?HOMEBREW_TAP_GITHUB_TOKEN is required}"
: "${SCOOP_BUCKET_GITHUB_TOKEN:?SCOOP_BUCKET_GITHUB_TOKEN is required}"

# publish <repo> <token> <path in repo> <file> <commit message>
publish() {
  local repo="$1" token="$2" path="$3" file="$4" message="$5"
  local dir="$WORK/$(basename "$repo")"
  git clone --quiet --depth 1 --branch main \
    "https://x-access-token:${token}@github.com/${repo}.git" "$dir"
  mkdir -p "$dir/$(dirname "$path")"
  cp "$file" "$dir/$path"
  cd "$dir"
  git config user.name "github-actions[bot]"
  git config user.email "github-actions[bot]@users.noreply.github.com"
  git add "$path"
  if git diff --cached --quiet; then
    echo "${repo}: ${path} is already up to date"
  else
    git commit --quiet -m "$message"
    git push --quiet origin HEAD:main
    echo "${repo}: pushed ${path}"
  fi
  cd - >/dev/null
}

publish "webxsid/homebrew-tap" "$HOMEBREW_TAP_GITHUB_TOKEN" "Casks/${BASE}.rb" \
  "$WORK/${BASE}.rb" "omasiv ${VERSION}"
publish "webxsid/scoop-bucket" "$SCOOP_BUCKET_GITHUB_TOKEN" "bucket/${BASE}.json" \
  "$WORK/${BASE}.json" "omasiv ${VERSION}"
