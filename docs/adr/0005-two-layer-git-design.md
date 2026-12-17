# 0005: Two layers: a git-terms layer under a product layer

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0006, ADR 0008, `docs/design/old-gitsync-review.md` (sections "One god type"
  and "Product vocabulary in the git layer")

## Context

The old `core/gitsync` is one type with about 39 exported methods and mode flags. Clone,
device-only mode, local checkout, held publish branch and squash-saves are all branches
inside it. Product words (`Publish`, `Draft`, `KeepMine`) sit in the git layer, so it can't
be reused or reasoned about as git.

## Decision

The git code is split into two layers:

1. **`core/repo`: git terms only.** Clone (blob-filtered, full history), fetch, read a
   revision as `fs.FS`, build a commit from file changes, leased ref updates (ADR 0007).
   It has no drafts, no publish and no conflict vocabulary. It is correct git and nothing
   more.
2. **The product layer** (the `core/site` package): drafts, save, sync, publish, discard,
   conflicts and held state. It is built on `core/repo` and imports nothing from
   pressroom.

Modes are not flags. v1 has one mode (ADR 0009). A different mode would be a separate
type, added only when it is needed.

## Consequences

- `core/repo` can be tested as git on its own, against the test server (ADR 0012).
- Product rules can change without touching the git code.
- Two packages to keep consistent. The product layer must not reach into `repo` internals.
- `core/repo` in the current scaffold (go-git v5, `PlainOpen`, worktree-based clone) is
  replaced, not extended.

## Alternatives considered

- **One type, as in the old code**: rejected; it is the main source of complexity in the
  old layer.
- **Product logic in the git layer, as in the old code**: rejected; it made the layer hard
  to reuse and test.

## Verification

- `go list -deps ./core/repo` does not include any product package.
- A grep for `Draft`, `Publish` or `Conflict` in `core/repo` returns nothing.
