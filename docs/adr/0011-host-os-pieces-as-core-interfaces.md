# 0011: OS pieces are interfaces defined by the core and implemented by the shell

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0001, pressroom ADR 0002 and `docs/design/mobile-plan.md` (section 2, "OS
  pieces are already interfaces")

## Context

The core must work on macOS and iOS without cgo and without OS code. Some capabilities
belong to the platform: credential storage, HTTP client options, a preview runner (a site's
generator as a subprocess), local system git for a user's folder, and PDF rendering.

## Decision

- The core defines the interface for each OS capability it needs. It imports none of the
  platform code.
- The shell implements each interface. On Apple platforms: Keychain for secrets, PDFKit for
  PDF rendering, and a subprocess runner for the preview only on macOS.
- An interface the platform cannot provide is nil. The core reports the feature as
  unavailable and does not fail.
- The first interfaces are `Secrets`, `PDFRenderer`, `EventSink` and `PreviewRunner`.

## Consequences

- The iOS shell omits the preview runner and local git; the UI must hide those features, so
  the core needs a way to report capabilities (to design with the first UI spec).
- Tests use in-memory implementations of each interface.

## Alternatives considered

- **Import platform code in the core behind build tags**: rejected; it breaks the cgo-free
  and OS-free rule.

## Verification

- `CGO_ENABLED=0 go build ./core/...` passes.
- Every interface has an in-memory implementation used by tests.
