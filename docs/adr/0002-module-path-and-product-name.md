# 0002: Module path `github.com/Omasiv/app/core` and product name omasiv

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0001 (codename pressroom, renamed on 2026-11-29)

## Context

Go module paths are case-sensitive. The previous repo used `github.com/omasiv/app/core`,
and the new `core/go.mod` uses `github.com/Omasiv/app/core`. Once code imports the path,
changing its casing is a breaking edit across every file. The product name is `omasiv`
in the old docs. Bundle identifiers from the old repo are `com.omasiv.app` (release) and
`com.omasiv.app.debug`.

## Decision

- The Go module path is `github.com/Omasiv/app/core`.
- The product name is omasiv. Use it in identifiers and bundle IDs; use the display name
  "omasiv" in user-facing text.
- Bundle IDs stay `com.omasiv.app` and `com.omasiv.app.debug`, carried over from pressroom.

## Consequences

- Import paths use the capital-O casing everywhere. Nothing should import a lowercase
  path.
- No code can be copied from pressroom with its imports unchanged; each import is
  rewritten when the file is ported.
- Bundle IDs are confirmed by the owner (2026-12-16). They must match the Apple developer
  account when it is set up, before the first signed build.

## Alternatives considered

- **Lowercase `github.com/omasiv/app/core`**: matches the old repo, so ported imports
  would not need rewriting. Rejected because the new `go.mod` already uses the capital
  form, and the change would have to be made now anyway.

## Verification

- `go list -m` in `core/` prints `github.com/Omasiv/app/core`.
- `grep -r "github.com/omasiv" core/` returns nothing.
