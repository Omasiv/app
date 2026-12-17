# 0010: Go-to-Swift boundary: basic types, typed errors, events

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0001, ADR 0009, pressroom `core/mobile` and `docs/design/core-mobile.md`,
  `docs/design/old-gitsync-review.md` (sections "Errors cross the bridge as text tags" and
  "No progress at all")

## Context

The core is built for Swift through gomobile. gomobile exports only basic types, errors,
and interfaces with simple methods. The old bridge used a generic dispatcher
(`Call(method, argsJSON)`), which works for any method, but errors crossed as text tags
(`[conflict:<kind>:<path>]`), and clone progress had only lifecycle phases.

## Decision

1. **Basic types only** cross the boundary: strings, numbers, booleans, byte slices, and
   interfaces with simple methods. Structured data crosses as JSON strings, or as generated
   Swift types from a single source of truth.
2. **Errors are typed**: every error that reaches Swift has a stable `code` (for example
   `conflict`, `auth`, `repoNotFound`, `stalePush`) plus the fields the UI needs (the path,
   the site ID). The text message is for logs, not for logic.
3. **Progress and changes are events**: long operations (clone, fetch, push) report progress
   through an event interface with a byte or step count, not only a phase name.
4. **Swift models are generated** from the Go types, so the two sides cannot drift. The
   generator is a build step, checked in CI.

## Consequences

- The Swift side never parses error text.
- Adding a field to an error or a type updates the generated Swift model in the same change.
- A generic dispatcher may still be used for the first spike, but the public API is typed.
- Progress through gomobile needs a callback interface, so the Swift side must not block
  the callback thread.

## Alternatives considered

- **Keep the text-tag errors**: rejected; it forces string matching on the UI side.
- **Expose the whole Go API as gomobile types**: rejected; gomobile cannot bind the Go
  types the core uses, such as `fs.FS` (see ADR 0005).

## Verification

- A test in `core/` for each error code's `code` string: `core/bridge/bridge_test.go`
  (every repo code, every site code, and `unknown`), 2026-12-17.
- `gomobile bind -target=macos ./core/bridge` succeeds, and the generated header exposes
  `BridgeReply` with its fields, `BridgeEventCallback`, `BridgeClone` and `BridgeFetch`
  (2026-12-17). The Swift models are generated from core/wire by
  `core/cmd/gen-swift` into `apple/MyApp/Generated/Models.swift`; `go test ./cmd/gen-swift`
  fails when that file is out of date, which is the CI check (2026-12-17). The file typechecks with
  `swiftc`, and the bridge JSON decodes into the generated structs.
- `core/platform` interfaces use only bindable types (`Secrets`, `PDFRenderer`), so the
  shell can implement them. `PreviewRunner` still takes a `context.Context` and is not yet
  bindable; it is a macOS-only interface and waits for that shell.
- The generated models are checked for freshness by `go test ./cmd/gen-swift` (run as part of
  `pnpm test`), so a stale model fails the test run before the Swift build starts.
