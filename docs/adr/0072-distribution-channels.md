# 0072: Distribution channels and the supporter licence

- Status: accepted (2026-11-29); supersedes the proposed version of the same day. Its "Updates" paragraph is amended by ADR 0073 (no window, check on start, signatures, no package-manager exemption).
- Builds on the desktop shell (ADR 0002's no-server stance) and the Wails build assets in `desktop/build/`. Nothing here changes `core/`.

## Context

The app builds locally and in CI (`.github/workflows/ci.yml`: macOS and Linux) but is not released anywhere. `desktop/build/darwin/Taskfile.yml` makes a `.app` and a styled `.dmg` but signs ad hoc, so Gatekeeper blocks it on other Macs. Windows (NSIS, MSIX) and Linux (AppImage, nfpm) tasks exist from the Wails template and are untested. There is no release workflow and no version source. We run no server, so every channel has to work from static files on a host we do not run. The repository is public and AGPL-3.0-or-later, and Sid is the only author.

## Decision

One release produces one set of artifacts, and every other channel points at them.

### Money

- **The app is free and stays AGPL-3.0-or-later.** Nothing is gated and there is no trial. Source-available and closed-source licences were considered and rejected: a fork still has to build, sign, notarize and support its own copy, and openness is part of why people can trust an app that holds their git credentials.
- **A supporter licence, $29 one time, one key for every platform.** It gates no feature. Perks, in order of work: alternate app icons (the light, dark and tinted exports), extra accent themes (colour tokens in `ui/theme`), a name in the About screen and `SUPPORTERS.md` (opt-in), and early builds (GitHub pre-releases, later TestFlight). The same price is meant to cover the mobile apps; there are no separate per-platform prices.
- **The key is a signed blob**, an Ed25519 signature over `{email, purchased}`, checked offline against a public key embedded in the app. No licence server. A key never expires, and it is only a thank-you: an app without one works fully.
- **Payments through Polar** (merchant of record: it collects VAT and sales tax). A Polar webhook calls a small function that signs a key and emails it. That function is the only server-side piece. Polar's own licence-key benefit is not used, since our key is verified offline. Lemon Squeezy is closing (sign-ups closed 2026-11-16, shutdown 2027-03-31); Paddle was passed over because it is aimed at SaaS and sellers at scale, and its flat rate does not cover products under $10. GitHub Sponsors and a tip link stay open beside it, with no perks tied to them.
- **Mobile:** store rules (Apple guideline 3.1.1, Google Play billing) want in-app purchase for digital unlocks, even cosmetic ones. So the store builds are free with no supporter perks at first; supporters get them on desktop. A store in-app purchase, or perks in TestFlight and sideloaded builds, is a decision for when the mobile apps exist. The policy text was not re-read when this was written, so check it then.
- **Not on the Mac App Store.** The sandbox would block the live preview (it runs the site generator through `exec` on the user's PATH), local-site git (system `git`), `go-keyring` (it shells out to `/usr/bin/security`) and opening arbitrary folders without security-scoped bookmarks, and App Store builds cannot self-update. A reduced sandboxed edition would be a project of its own.

### Release pipeline

1. **Version and tag.** The version lives in `desktop/build/config.yml` (`info.version`), is stamped into the build assets with `wails3 task common:update:build-assets`, and equals the git tag `vX.Y.Z`. CI fails a release when they differ.
2. **GitHub Releases.** A `release.yml` workflow runs on a `v*` tag, builds macOS, Windows and Linux, packages them, writes `SHA256SUMS` and attaches everything to a draft release that a person publishes.
3. **macOS: one universal binary.** The `build:universal` task already joins arm64 and amd64 with `lipo`; nothing in the app is architecture-specific (`core/` has no cgo; `desktop/` uses `go-keyring` and `exec`). Sign with Developer ID Application and the hardened runtime, notarize with `notarytool`, staple the `.dmg`, replacing `codesign:adhoc` when the signing secrets exist (the ad-hoc path stays for local builds). Secrets (the certificate as base64 and its password, an App Store Connect API key, the team ID) are repository secrets, never in the repo or logs.
4. **Windows: unsigned.** There is no Windows signing account. Ship the NSIS installer unsigned, say so in the release notes, and revisit signing (Azure Trusted Signing or an OV/EV certificate) when there are users.
5. **Package managers**, each a small manifest pointing at a release asset and its hash, updated by the release workflow: a Homebrew cask in our own tap (`omasiv/homebrew-tap`), then the main cask repository; a winget manifest PR per release; the AppImage and `.deb`/`.rpm` from the release; Flatpak (Flathub) after, since it needs a sandbox permissions pass (keychain through the Secret Service portal, folder access for local sites).
6. **Updates: the Wails updater.** Wails v3.1.0 includes `app.Updater` (`pkg/updater`, MIT, no new dependency): a GitHub Releases provider, SHA-256 checking against a `SHA256SUMS` asset, optional Ed25519 or ECDSA signature checks, a download, an atomic swap of the `.app` with rollback, a restart, and a default window for release notes and progress. It is configured in the desktop shell, not in the page or `core/`, and checks at start and then daily. It is off for builds installed through a package manager (they update themselves) and can be switched off in settings. Two details: the GitHub provider picks an asset by looking for the platform and architecture in its file name, so the universal macOS archive is named with both `arm64` and `amd64` (or gets a custom `AssetMatcher`); and the macOS asset is a `.zip` of the `.app`, which the updater unpacks. How the updater behaves with the unsigned Windows installer is to be tested before relying on it there. Enable signature checking with our own Ed25519 key once the release workflow signs artifacts.

## Amendment: package managers

- **Homebrew cask and Scoop manifest, beta first.** `omasiv-beta` in `webxsid/homebrew-tap` (a cask for the universal DMG) and `webxsid/scoop-bucket` (a manifest for the Windows app zip), the same layout as Crona's `crona-beta`. A stable `omasiv` cask and manifest come with the first stable release. The two beta-or-stable names install the same `omasiv.app`, so they cannot be installed side by side.
- **Updated on publish.** `.github/workflows/package-managers.yml` runs when a release is published (not on the draft), and `scripts/release/publish_package_managers.sh` writes the cask or manifest from that release's `SHA256SUMS` and pushes it. The tap and bucket need repository secrets `HOMEBREW_TAP_GITHUB_TOKEN` and `SCOOP_BUCKET_GITHUB_TOKEN` (fine-grained, contents write on those two repositories).
- **Nix: not yet.** The Linux build is an AppImage, which a flake would have to wrap, and nothing here can test that on NixOS. Add a flake once Linux users ask for it.
- The macOS cask relies on the Developer ID signing and notarisation in ADR 0072 point 3. The Windows manifest installs an unsigned app, as the release notes say.

## Consequences

- A release is a tag and a click: the draft is reviewed, then published, and the manifests follow.
- Signing is the blocker for most channels. Until the Apple secrets are in the repository, the workflow produces ad-hoc signed artifacts, marked as such in the release notes.
- Charging is deferred: the app ships free, and the supporter key and its perks are built after the first release, when there is feedback on what supporters would want.
- The update check makes one unauthenticated request to `api.github.com` from the desktop shell and sends nothing beyond standard HTTP headers. A failure is silent.
- Polar and the key-signing function are the only parts outside the repository. Polar's fees (5% + 50¢ at most, per its docs; third parties list lower) and payout terms, and whether sellers in Finland are supported, are to be checked at signup.
- Linux support is only as good as the GTK4 and WebKitGTK 6 packages on the user's distribution (CI installs them); the AppImage must bundle or declare them.
- Outside contributions need a CLA, or a "contributions are assigned" rule, before the first one is accepted, or the licence can no longer change.
- Register or claim the "omasiv" name as a trademark; AGPL does not protect branding.

## Open questions

- Run a licence audit of dependencies before the first release (any GPL-3.0 dependency limits future relicensing).
- How the updater behaves with the NSIS installer on Windows.
- Whether mobile gets perks through an in-app purchase, TestFlight or not at all, once the store rules are re-read.
