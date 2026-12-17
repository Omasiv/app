# 0009: v1 scope: one clone mode; held publish branch, local checkout and squash-saves deferred

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0005, ADR 0008; pressroom ADR 0062 (held publish branch), ADR 0063 (local
  checkout), `docs/design/old-gitsync-review.md` (section "Held publish branch")

## Context

The old core supports four modes inside one type: a normal clone, device-only, a user's
local checkout, and a held publish branch that defers publish-branch writes to save CI
builds. The held branch is the largest single source of complexity: a local rebase on
every fetch, a hash-rewrite map and a crash-recovery journal. The review judged it the
most likely part to be wrong.

## Decision

v1 supports one mode: a normal clone of the site repository, with drafts (ADR 0008) and
publish. Deferred until after v1, each as its own decision:

- Held publish branch (pressroom ADR 0062)
- Local checkout of a user's folder (pressroom ADR 0063)
- Squash-saves (committing each save as one squashed commit)

Device-only mode is also out: v1 requires a remote.

## Consequences

- The git layer and the product layer are much smaller in v1.
- Users who rely on CI-saving publish or a local folder have no path in v1.
- Re-adding a mode means a new ADR and a new type (ADR 0005), not a flag.

## Revisit trigger

Reopen this when a user needs one of the deferred modes, or when a v1 build shows CI cost
as a real problem.

## Alternatives considered

- **Port all modes as in the old core**: rejected; it doubles every push and fetch path.

## Verification

- `core/repo` has no mode flag. `grep -r "HoldMain\|Checkout\|SquashSaves" core/` returns
  nothing.
