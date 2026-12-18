# 0097: First screens: onboarding, site list, site details

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0095 (one project, shared frameworks), ADR 0096 (GitHub sign-in), ADR 0082 (GitLab sign-in), ADR 0011
  (secrets live in the shell's store), ADR 0010 (basic types at the bridge).

## Context

The shell now builds for macOS and the iOS Simulator and links the core. The first screens the user sees are, in order:
onboarding, the site list and the site details. Each screen sits on core calls that already exist, except GitHub
sign-in, which ADR 0096 added first.

The data folder (`~/Library/Application Support/Omasiv`) already holds files from the earlier app, including `sites.json`:
an object `{version, sites}` with three records and their deploy, account and Bluesky fields. The earlier format is not
the one the new shell needs. Reading it as the new list would fail, and writing the new list to the same file would
destroy it.

## Decision

1. **Onboarding** (shown while the shell has no sites) connects a git host, then adds a site. Choices: sign in with
   GitHub or GitLab (device flow, the code is shown and the app polls), use an access token for any host, or skip for
   public repositories. The token is saved in the keychain under its host (`KeychainCredentialStore`), never in a file.
2. **Site list** is the shell's own list, `shell/sites.json` under the data folder. It has `id`, `name` and `url`. A site
   is added only after its clone succeeds; a failed clone's folder is removed. The Accounts menu signs in again, which is
   how an expired sign-in is fixed.
3. **Site details** show the overview (entries, drafts, conflicts, things that need attention), the collections with
   their entry counts, and Fetch, which brings the clone up to date with its origin.
4. **Clones** live in `shell/clones/<site id>` under the data folder. The core is given that path and nothing else.
5. **The earlier app's files are not read or written.** `sites.json` beside `shell/` is left as it is. Importing those
   sites is a separate decision.
6. **Credentials refresh before use.** A token with less than two minutes left is refreshed, and the new pair is saved
   before the call uses it (ADR 0082, ADR 0096).
7. **Debug builds use the development folder.** `OmasivPaths.dataDirectory()` is `omasiv-dev` under Application Support
   in a debug build and `Omasiv` in a release build, so a development run never reads or writes the real data.
8. **Platform minimums** are the ones Xcode recommends for this SDK: macOS 14 and iOS 17. ADR 0095 said 27; the app's
   target resolves to these values, and a package at 27 cannot link into it.

## Consequences

- The shell's sites and the earlier app's sites are separate lists until the import is decided.
- GitHub sign-in shows repositories only where the GitHub App is installed. Installation handling is not in this ADR.
- Removing a site is not built. The list only grows.

## Verification

- `swift test` in OmasivKit (9 tests): the site file round trip, a missing file, the memory credential store, sign-in
  refused without a client ID, and an overview of a site never cloned. None of them uses the network.
- `swift test` in OmasivUI (7 tests): the app model on an empty folder, http and blank addresses refused before any clone,
  the default name, and credentials kept per host.
- `xcodebuild -scheme Omasiv` builds for macOS and the iOS Simulator.
- The macOS app launched and stayed up; the earlier `sites.json` was not modified (size and modification time unchanged).
- Core: `core/github` and `core/bridge/github_test.go` (ADR 0096), and the full core check set.
