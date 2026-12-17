# 0001: One Go core, native Swift shells

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0001 (Go core + Wails desktop), pressroom `docs/design/mobile-plan.md`

## Context

The previous app (pressroom, the codename for omasiv) was a Go core with a Wails desktop
shell, a React UI in a web view, and an Expo/React Native phone app with web-view editors.
The web-view UI is the main quality problem the owner has named. The core is large and
mature: about 115k lines of Go with tests, covering git sync, schema, frontmatter, feeds
and cross-posting. Its rules (cgo-free, OS-free, one API surface) are sound.

## Decision

We keep a single Go core and replace the shells with native Swift apps:

- The core lives in `core/` as one Go module. It stays cgo-free and free of OS-specific
  code, and it defines the interfaces the shell must implement (see ADR 0009).
- The macOS app is the first shell, built in SwiftUI. The iOS app follows and shares the
  same core through a gomobile-built xcframework (see ADR 0010).
- No app screen is rendered in a web view. The old `ui/*` code is a behaviour reference,
  not code to reuse.
- Linux and Windows are out of scope until the Apple apps are stable.

## Consequences

- The UI is rewritten. Behaviour is taken from the old app's tests and flows.
- The core is built and tested independently of any UI, with `go test ./core/...`.
- Swift needs generated or hand-checked models for the core's types (see ADR 0010).
- Build pipeline: `gomobile bind` produces the xcframework for iOS. macOS can link the
  core the same way, or run it as a helper; the choice is made with the first macOS spike.
- The Expo app and Wails desktop are not carried over.

## Alternatives considered

- **Keep Wails and fix the web view**: rejected; the quality problem is the web view.
- **Swift-only app with the git layer rewritten in Swift**: rejected; it throws away the
  tested core and duplicates the hardest logic (git sync, conflicts, cross-posting).
- **Flutter or React Native with a Go core**: rejected; another UI runtime, and the aim is
  native Apple apps.

## Verification

- `CGO_ENABLED=0 go build ./core/...` passes in CI for every change to `core/`.
- The first macOS spike opens a site, lists entries and saves a draft through the
  core, with no web view in the app.
