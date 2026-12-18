# 0100: The Mac app runs unsandboxed, so the live preview can run the site generator

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0095 (one Xcode project, shared packages), ADR 0097 (dev data folder), ADR 0099 (iCloud sync).

## Context

The live preview runs the site's generator (Hugo, Jekyll, Eleventy or Astro) as a subprocess and shows the result. A
sandboxed macOS app can only run executables inside its own bundle, and it can read a user's folders only after the
user grants each one. Tools installed by Homebrew or NVM are outside the bundle and cannot run. So under the sandbox
the preview cannot work on the Mac.

iOS and iPadOS do not allow an app to run other programs at all. The preview is therefore not part of the iOS and iPadOS
targets. They keep the sandbox, which the system enforces on them anyway.

## Decision

1. **The Mac target is built without the App Sandbox** (`ENABLE_APP_SANDBOX[sdk=macosx*] = NO`). The iOS and iPadOS
   targets are unchanged.
2. **The Mac app is distributed outside the Mac App Store**: signed with the team's Developer ID and notarized. The
   store requires the sandbox, so the store is not a channel for this build.
3. **The generator is run from where the user has installed it.** The app does not bundle generators. The user's
   `PATH` decides which one runs, and the app shows the path it used.
4. **The Mac app is built with the hardened runtime** (`ENABLE_HARDENED_RUNTIME[sdk=macosx*] = YES`), which
   notarization requires. Its entitlements stay as they are for iCloud and the keychain. The network-client entitlement
   is inert without the sandbox and is left in place.

## Consequences

- The Mac app can read and write any folder the user can. Its own data is still kept in the data folder (ADR 0097), and
  the shell does not touch the earlier app's `sites.json`.
- A Mac build that is not notarized will be blocked by Gatekeeper on other Macs. Development builds run on the team's
  own machines.
- The App Store and sandboxed distribution would need a different preview design, such as bundled generators. That is
  a separate decision for a later ADR.
- Live preview on iOS and iPadOS is not designed here.

## Verification

- The Mac target builds signed and launches.
- The built app's entitlements no longer include `com.apple.security.app-sandbox`, and its code signature has the
  runtime flag set.
- A generator on the user's `PATH` can be run from the app. This is checked when the preview is built.
