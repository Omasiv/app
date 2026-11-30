# 0073: In-app updates: checks, the About & updates view, and signed releases

- Status: accepted (2026-11-30). Amends the "Updates" paragraph of ADR 0072, which still describes the default Wails window and the start-up check it had planned.
- Builds on the Wails v3.1.0 updater (`app.Updater`, `pkg/updater`, MIT). Nothing here changes `core/`.

## Context

ADR 0072 chose the Wails updater and left its behaviour to be tested. Running it showed four problems:

1. The updater's default window opened on every scheduled check, including when nothing was new, so the person saw a popup each day.
2. The first check ran 24 hours after launch, not at start.
3. The app had no settings page for updates, and no way to turn checks off.
4. The GitHub provider never sets a signature. With a public key configured, every release would fail closed, so signing could not be switched on as it was.

## Decision

1. **No Wails window.** The updater runs with `updater.WindowNone`, and the desktop shell drives it (`desktop/updates`). Nothing opens unless the person asks for it.
2. **Check on start, then daily.** The first check runs 10 seconds after launch, so it does not compete with start-up. Checks then run every 24 hours. Both can be turned off in Settings > About & updates ("Automatic checks"). A check the person asks for always runs.
3. **Quiet unless something is ready.** A newer version downloads and is checked in the background. A notice (a toast with a Restart action) appears once per version, and only when the update is ready to install. "Nothing new" is silent. Errors are shown in the About view only, not as popups.
4. **Settings > About & updates.** Two parts: About (version, licence, source and release links) and Updates (channel, automatic checks, the state of the last check, "Check for updates", "Restart to update" when ready, and whether the build checks signatures). It is an app-group tab, next to Preferences.
5. **Signed releases.** Each release file has a detached Ed25519 signature, `<file>.sig`, over the file's SHA-256 digest. The app embeds the public key (`desktop/updates/publickey.txt`). With a key configured, a release with no signature is refused. The private key stays in CI and the maintainer's keychain, never in the repository.
6. **No package-manager exemption.** There are no package managers yet, so nothing is switched off for them. ADR 0072's wording on that is withdrawn.

### Structure

- `desktop/updates`: the `Service` (schedule, check, stage, restart, channel, automatic) and the `Page` facade the page binds. `Page` exposes only the four calls the page needs, so the schedule cannot be stopped from the page.
- `desktop/updates/provider.go`: the channel provider. It attaches the release signature.
- `desktop/cmd/releasesign`: generates keys, signs files, and verifies signatures.
- `ui/app/src/updates`: the About & updates view, the ready notice, and the status hook. Only the desktop adapter (`desktop/frontend/src/bridge/wails.ts`) touches Wails.
- **Channel switch drops a staged update.** A staged update belongs to the channel it was found on. Switching channel while one is ready drops the ready state, so Restart refuses until the new channel's check stages its own. The updater keeps the old payload on disk until the next download replaces it.

## Setup (one time)

1. **Generate the key**, on the maintainer's machine. Keep the private file out of the repository:

   ```sh
   cd desktop && go run ./cmd/releasesign keygen -private ~/omasiv-update-key.txt
   ```

   The command prints the public key (one base64 line).
2. **Store the private key** as the repository secret `OMASIV_UPDATE_PRIVATE_KEY`, then delete the local copy once a backup is kept somewhere safe:

   ```sh
   gh secret set OMASIV_UPDATE_PRIVATE_KEY < ~/omasiv-update-key.txt
   ```

3. **Commit the public key** into `desktop/updates/publickey.txt` (the one line the keygen step printed). Commit it before the next release. Every installed build that has the key refuses an unsigned release, so an unsigned release published after this point blocks updates for those builds.
4. **Check a signature by hand** before relying on CI. With a file from a release:

   ```sh
   cd desktop && go run ./cmd/releasesign verify -public "$(cat updates/publickey.txt)" <file> <file>.sig
   ```

5. **Tag a beta.** The release workflow signs every file when the secret is set (step "Sign the release files"). The release notes say whether the files are signed. Then install that beta, publish a later beta, and confirm the installed app finds and stages it.

Rotating the key means generating a new pair and repeating steps 2 to 3. Builds made with the old key cannot verify files signed with the new one, so a rotation needs a release that the old key signs and that introduces the new key, or a manual reinstall.

## Consequences

- The default macOS and Windows artifacts are not notarised or signed by Apple or Microsoft yet (ADR 0072). Ed25519 signing is separate: it protects the update channel, not the first install.
- With no key committed, updates are checked against the release's SHA-256 checksums only. That proves the download matches the release, not who published it. The About view says "Not checked" in this case.
- `DownloadAndInstall` still swaps the running app. Its verification is Wails' code. The desktop tests stub the install step, since the real one replaces the test binary. They cover the release provider, the signature attached to it, the state machine, and the signing tool. Signature verification inside Wails is checked by reading the Wails source, not by a test that installs.
- Unit tests make no network calls. They run a local fake GitHub (`desktop/updates/fakegithub_test.go`).

## Open questions

- Whether to re-check when the app returns from sleep. It checks on start and on the daily tick only.
- Whether the About view should show release notes for the version found, rather than linking to the releases page.
