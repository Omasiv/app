# 0101: Two Mac release builds: sandboxed for the Mac App Store, unsandboxed for Developer ID

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0100 (the Mac app runs unsandboxed for the live preview), ADR 0095 (one Xcode project), ADR 0099 (iCloud sync).

## Context

ADR 0100 turned the sandbox off for the Mac target, so the live preview can run site generators. The Mac App Store
requires the sandbox. The app should ship in both places, so the Mac target needs two release builds that differ only
in the sandbox.

## Decision

1. **Four configurations on the app target and the project:** `Debug`, `Release`, `Release-AppStore` and
   `Release-DeveloperID`.
   - `Debug`: unsandboxed, for development (unchanged).
   - `Release-AppStore`: sandboxed (`ENABLE_APP_SANDBOX = YES`), signed with `Omasiv-AppStore.entitlements`. It is
     archived for App Store Connect. It contains no live preview, since the preview needs an unsandboxed Mac.
   - `Release-DeveloperID`: unsandboxed, hardened runtime, signed with `Omasiv.entitlements`. It is notarized and
     distributed outside the store.
2. **The sandbox entitlements differ only where the sandbox needs them.** The App Store entitlements add
   `com.apple.security.app-sandbox`, `com.apple.security.network.client` and `com.apple.security.files.user-selected.read-only`.
   Both builds keep the iCloud key-value store identifier and the keychain access group, so sign-ins and sync carry
   over between the two.
3. **Shell code checks the build at runtime.** `AppDistribution.isSandboxed` reads the `APP_SANDBOX_CONTAINER_ID`
   environment variable, which the system sets for a sandboxed process. Code that depends on the build (such as the
   live preview) calls it. A compile-time flag is not used, since the shared packages build with their own settings.
4. **Both builds share one bundle identifier** (`com.omasiv.app`), so the App Store record and the notarized app are
   the same app. Apple requires the App Store record to match this identifier.

## Consequences

- Archives are made with `-configuration Release-AppStore` or `-configuration Release-DeveloperID`. The shared scheme
  archives `Release` by default, so the two archive configurations need to be chosen on the command line or in a scheme.
- The sandboxed build's data sits in its container, and the unsandboxed build's data sits in Application Support.
  The two builds do not share local state. iCloud sync still applies to both.
- Signing for each archive needs its own profile: a Mac App Store profile for `Release-AppStore`, and a Developer ID
  certificate for `Release-DeveloperID`.

## Verification

- Both configurations build for macOS. The build settings show the sandbox on for `Release-AppStore` and off for
  `Release-DeveloperID`.
- `AppDistribution.isSandboxed` returns false in a Debug or Developer ID build.
- Archives and notarization are checked when each build is signed with its profile.
