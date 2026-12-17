# 0006: Merge-free sync with path-scoped conflicts and per-path resolution

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0013 (conflicts), ADR 0032 (local-first saves),
  `docs/design/old-gitsync-review.md` (section "Conflicts")

## Context

Writing needs predictable conflicts. A three-way merge engine is a large body of code, and
go-git cannot provide one. A writing app also gets little from merging prose line by line.
The old core already avoided merges: each write checks only the paths it touches.

## Decision

- No merge or rebase engine is used.
- Before a write, check whether any path it touches has changed upstream. If one has, the
  write is a conflict. If only other paths changed, replay the write on the new tip.
- A conflict is resolved by choosing a whole version per path: **mine** or **theirs**.
  There is one resolution rule. The product layer offers it per file, not as separate
  "keep" and "restart" actions.

## Consequences

- Conflict handling is small and easy to test.
- A user who edits the same entry on two devices sees a choice, not a merged text.
- Per-file choice can lose a change in the other version if the user picks the wrong
  side. The UI must show both versions before the user picks.
- The old recovery paths (`KeepMine`, `RestartDraft`, `ResetDraft`, `ResolveHeld`,
  `DiscardHeld`) collapse into this one rule plus discard.

## Alternatives considered

- **Three-way merge of text**: rejected; no engine in go-git, and the result is hard to
  reason about for prose.
- **Last writer wins**: rejected; it silently loses edits.

## Verification

- Table-driven tests in `core/site` for: no upstream change, other paths changed, same
  path changed (conflict), and both resolutions.
