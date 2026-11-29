#!/usr/bin/env bash
# Builds the Windows app through the Task flow (NSIS installer, unsigned) and
# writes the installer and a zip of the executable into <outdir>.
#
# Usage: windows.sh <version> <outdir>
#
# Writes:
#   omasiv_<version>_windows_amd64-installer.exe   the NSIS installer (unsigned on purpose)
#   omasiv_<version>_windows_amd64.zip            the executable, for the in-app updater
# Runs under bash (Git Bash on windows-latest).
set -euo pipefail

if [ "$#" -ne 2 ]; then
  echo "usage: windows.sh <version> <outdir>" >&2
  exit 1
fi

version=$1
mkdir -p "$2"
outdir=$(cd "$2" && pwd)
root=$(cd "$(dirname "$0")/../.." && pwd)
desktop="$root/desktop"

(cd "$desktop" && wails3 task windows:package)

# The NSIS project writes bin/<name>-<arch>-installer.exe.
shopt -s nullglob
installers=("$desktop"/bin/*-installer.exe)
if [ "${#installers[@]}" -ne 1 ]; then
  echo "windows.sh: expected one installer in desktop/bin, found ${#installers[@]}" >&2
  exit 1
fi
cp "${installers[0]}" "$outdir/omasiv_${version}_windows_amd64-installer.exe"

exe="$desktop/bin/omasiv.exe"
if [ ! -f "$exe" ]; then
  echo "windows.sh: $exe was not built" >&2
  exit 1
fi
# Compress-Archive is part of Windows PowerShell on every windows-latest image.
powershell.exe -NoProfile -NonInteractive -Command \
  "Compress-Archive -Force -LiteralPath '$(cygpath -w "$exe")' -DestinationPath '$(cygpath -w "$outdir/omasiv_${version}_windows_amd64.zip")'"

echo "windows.sh: wrote $(ls "$outdir" | tr '\n' ' ')"
