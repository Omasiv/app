---
title: Install
description: Download a test build for macOS, Linux or Windows and check it against the published checksums.
order: 1
group: Getting started
---

omasiv is pre-alpha, so the builds are test builds. Try them on a copy of a site first.

Every build is attached to a release on [GitHub Releases](https://github.com/Omasiv/app/releases). The [download page](/download/) links the current files.

## Pick your platform

- **macOS:** a universal `.dmg` that runs on Apple silicon and Intel Macs. Open it and drag omasiv to Applications.
- **Linux:** an AppImage for x86_64. Make it executable, then run it.
- **Windows:** an installer for x64. It is not code-signed yet, so SmartScreen warns that the publisher is unknown. If you trust the download, choose **More info**, then **Run anyway**.

A mobile app comes after the desktop app is stable.

## Check the download

Each release includes a `SHA256SUMS` file. Compare it with the checksum of the file you downloaded.

```sh
shasum -a 256 omasiv-0.0.1-beta.1-macos.dmg
```

On Windows, use PowerShell:

```powershell
Get-FileHash omasiv_0.0.1-beta.1_windows_amd64-installer.exe
```

## If something breaks

Open an issue on [GitHub](https://github.com/Omasiv/app/issues). Say which system you use and what you did before the problem appeared. Do not paste tokens or private content.
