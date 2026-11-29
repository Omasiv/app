#!/usr/bin/env bash
# Builds the Linux app through the Task flow and writes it into <outdir>.
#
# Usage: linux.sh <version> <outdir>
#
# Tries the AppImage (wails3 task linux:create:appimage). If that Task fails or
# produces no single AppImage, falls back to a tarball of the binary
# (wails3 task linux:build). Writes:
#   omasiv_<version>_linux_amd64.AppImage   or
#   omasiv_<version>_linux_amd64.tar.gz
# With GITHUB_OUTPUT set, appends format=appimage|tarball.
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: linux.sh <version> <outdir>" >&2
  exit 1
fi

version=$1
mkdir -p "$2"
outdir=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
desktop="$root/desktop"

shopt -s nullglob
format=appimage
images=()
if (cd "$desktop" && wails3 task linux:create:appimage); then
  images=("$desktop"/bin/*.AppImage "$desktop"/bin/*.appimage)
fi

if [ "${#images[@]}" -eq 1 ]; then
  cp "${images[0]}" "$outdir/omasiv_${version}_linux_amd64.AppImage"
else
  echo "linux.sh: AppImage not produced (found ${#images[@]}); falling back to the binary tarball" >&2
  format=tarball
  (cd "$desktop" && wails3 task linux:build)
  if [ ! -x "$desktop/bin/omasiv" ]; then
    echo "linux.sh: desktop/bin/omasiv was not built" >&2
    exit 1
  fi
  tar -C "$desktop/bin" -czf "$outdir/omasiv_${version}_linux_amd64.tar.gz" omasiv
fi

if [ -n "${GITHUB_OUTPUT:-}" ]; then
  echo "format=$format" >> "$GITHUB_OUTPUT"
fi
echo "linux.sh: wrote $(ls "$outdir" | tr '\n' ' ')"
