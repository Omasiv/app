# 0095: Apple shell: one project, shared frameworks

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0001 (one Go core, native Swift shells), ADR 0010 (the bridge and gomobile), ADR 0011 (secrets in the
  shell). Spike recorded below.

## Context

The core is ready to be called from Swift, and the shell has not started. The app will ship for macOS, iPhone and iPad.
Most screens and logic should be written once and shared by all three, so each platform adds only what it must.

ADR 0001 left open whether macOS links the core the same way as iOS or runs it as a helper. A spike settles it.

**Spike (2026-12-18).** `gomobile bind -target=ios,iossimulator,macos ./bridge` produced one xcframework with three
slices (macOS arm64 and x86_64, iOS arm64, iOS Simulator). The macOS header exposes `BridgeReply`,
`BridgeEventCallback` and the bridge functions. The spike used a scratch copy of `core/`, because gomobile needs
`golang.org/x/mobile` in the module, and the repo's `go.mod` was not changed.

## Decision (proposed)

1. **One Xcode project,** `apple/apple.xcodeproj`, is the sole project for macOS, iPhone and iPad. Its app targets hold
   only what is specific to an app: the entry point, assets, `Info.plist` and the sign-in configuration.
2. **The core is linked as one gomobile xcframework** for all three platforms: macOS, iOS and the iOS Simulator (iPad uses
   the iOS slices). There is no helper process.
3. **Three frameworks, each a local Swift package** under `apple/Packages/` (tools version 6.4, platforms macOS 27 and iOS 27,
   which are the values Xcode recommends for this SDK: macOS 14 and iOS 17, see ADR 0097):
   - **OmasivCore:** a binary target that wraps the gomobile xcframework. Built by a script, not committed.
   - **OmasivKit:** the generated models (moved from `apple/MyApp/Generated/`), a typed async API over the bridge (a
     `Reply` becomes a Swift value or an error, switched on its `Code`), and the shell's implementations of the core's
     platform interfaces (the secret store, on the Keychain). No screens.
   - **OmasivUI:** the SwiftUI screens and their view models, shared by all three targets. Differences between platforms
     are handled in one place, behind `#if os` or a small adapter, not spread through the screens.
4. **Generated models move** to `apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift`. `core/cmd/gen-swift`,
   its test, and the `swiftc -parse` check path change in the same change, as bridge changes do (AGENTS.md rule 7).
5. **The core stays OS-free.** Anything that needs the OS is an interface in the core, implemented in OmasivKit (ADR 0011).

## Consequences

- A build script must run before the app builds. Its output is large, so it is not committed.
- Screens are written once in OmasivUI. Only layout and input differ, and those differences live in the UI package.
- The first slice is the framework layout and one working screen on all three targets. Screens follow the core order
  (AGENTS.md rule 10).

## Decisions made

- **Minimum OS versions:** Xcode's recommended targets, which resolve to macOS 14 and iOS 17 for this SDK. The packages
  declare those values (an earlier draft said 27, which the app target cannot link).
- **Local Swift packages,** not framework targets inside the project. They build and test from the command line.
- **The Xcode project was edited** to declare the three local packages and link `OmasivUI` and `OmasivKit` into the
  `Omasiv` target. The project file is untracked and was changed with your permission; the user's Swift files
  (`MyApp.swift`, `ContentView.swift`) were not changed.

## Build notes

- `scripts/build-core-xcframework.sh` builds the xcframework into `apple/Packages/OmasivCore/`. It builds in a copy of
  `core/`, so the repository's `go.mod` is untouched.
- `core/cmd/gen-swift` writes the models to `apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift`. Its types
  are `public` and `Sendable`, so OmasivUI and the detached tasks can use them.
- Build the app with `-scheme Omasiv`. `xcodebuild -target Omasiv` fails with "Unable to resolve module dependency:
  'OmasivKit'" because it does not order the package graph. The scheme builds.

## Verification

- The spike above, reproducible with `gomobile bind -target=ios,iossimulator,macos -tags nodynamic,wasm2go ./bridge`
  from a copy of `core/` with `golang.org/x/mobile` added as a tool.
- 2026-12-18: `swift test` passes for OmasivKit (3 tests, against the real core framework) and OmasivUI (2 tests).
- 2026-12-18: `xcodebuild -scheme Omasiv` builds for macOS and for the iOS Simulator. iPad uses the same iOS slice and the
  same target (`TARGETED_DEVICE_FAMILY = 1,2`), so it is not built separately.
- 2026-12-18: the full core check set passes (gen, gen:check, swiftc -parse, format, vet, lint, `go mod tidy -diff`,
  build, test).
- Not yet done: the app's root view is still the Xcode template (`ContentView.swift`), so the Explore screen is built but
  not reachable from the app.
