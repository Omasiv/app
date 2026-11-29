# 0072: Distribution channels

- Status: proposed (2026-11-29)
- Builds on the desktop shell (ADR 0002's no-server stance) and the Wails build assets in `desktop/build/`. Nothing here changes `core/`.

## Context

The app builds locally and in CI (`.github/workflows/ci.yml` builds and tests on macOS and Linux) but is not released anywhere. `desktop/build/darwin/Taskfile.yml` already makes a `.app` and a styled `.dmg`, but signs it ad hoc, so Gatekeeper blocks it on other Macs. Windows (NSIS, MSIX) and Linux (AppImage, nfpm: deb/rpm) tasks exist from the Wails template, untested here. There is no release workflow, no version source and no update path. There is no server of ours, so every channel has to work from static files on a host we do not run.

## Decision

One release produces one set of artifacts, and every other channel points at them. Order of work:

1. **Version and tag.** The version lives in `desktop/build/config.yml` (`info.version`), is stamped into the build assets with `wails3 task common:update:build-assets`, and equals the git tag `vX.Y.Z`. CI fails a release when they differ.
2. **GitHub Releases.** A `release.yml` workflow runs on a `v*` tag. A matrix builds macOS (arm64 and amd64, or one universal binary), Windows (amd64) and Linux (amd64), packages them, writes a `SHA256SUMS` file and attaches everything to a draft release for a person to publish.
3. **macOS signing and notarization.** Developer ID Application signing with the hardened runtime, `notarytool` submission and `stapler` on the `.dmg`, replacing `codesign:adhoc` when the signing secrets exist (the ad-hoc path stays for local builds). Secrets: the certificate as base64 and its password, the Apple ID or an App Store Connect API key, and the team ID, all as repository secrets, never in the repo or logs.
4. **Windows signing.** Sign the NSIS installer and the executable in CI. SmartScreen reputation needs a certificate; the cheapest options (Azure Trusted Signing, an OV or EV certificate) are open (see below). Unsigned builds ship first with a note.
5. **Package managers**, each a small manifest that points at a release asset and its hash, updated by the release workflow:
   - Homebrew: a cask in our own tap (`omasiv/homebrew-tap`), then the main cask repository once the app is signed.
   - winget: a manifest PR to `microsoft/winget-pkgs` per release.
   - Linux: the AppImage and `.deb`/`.rpm` from the release first; Flatpak (Flathub) after, since it needs a manifest review and a sandbox permissions pass (keychain through the Secret Service portal, folder access for local sites).
6. **Update check.** The shell, not the page and not `core/`, asks the GitHub Releases API for the latest tag at start and then daily, compares it to the running version and tells the page through a bridge method (`onUpdateAvailable`). The page shows a quiet notice with the release notes and a link; it downloads nothing itself. The check is off for builds from a package manager (they update themselves) and can be switched off in settings. In-place replacement of the app is a later step, and only on macOS if signing is in place; whether Wails v3 offers an updater, or we adopt a library, is to be checked first (licence must be AGPL-compatible, pinned version, ask before adding it).

## Consequences

- A release is a tag and a click: the draft is reviewed, then published, and the manifests follow.
- Signing is the blocker for most channels. Until the Apple and Windows credentials exist, the workflow produces unsigned artifacts, marked as such in the release notes.
- The update check makes one unauthenticated request to `api.github.com` from the desktop shell. It sends no identifying data beyond the standard HTTP headers, and a failure is silent.
- Linux support is only as good as the GTK4 and WebKitGTK 6 packages on the user's distribution (the CI already installs them); the AppImage must bundle or declare them.
- Mobile distribution (TestFlight, Play) is separate and waits for the mobile shell.

## Open questions

- Apple Developer and Windows signing accounts: do they exist, and who owns the secrets?
- One universal macOS binary, or separate arm64 and amd64 downloads?
- Is the repository public (needed for free GitHub Actions minutes on macOS runners, Homebrew and Flathub)?
- Wails v3's own update support, if any, before choosing a library.
