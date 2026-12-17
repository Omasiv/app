# 0013: Draft sync replays non-clashing paths; a clash is a per-path choice

- Status: accepted
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0006 (path-scoped conflicts), ADR 0008 (drafts as branches), ADR 0007 (leased
  pushes), ADR 0005 (product layer)

## Context

A draft can be saved on two devices before either syncs. The first device's sync moves origin's
draft branch. The second device's saves then sit on an older commit, so its push is not a
fast-forward. The first version of `core/site` refused that sync and asked the user to publish or
discard one copy. That loses one device's saves when the user discards, and ADR 0006 already
gives a finer rule for the same situation on the publish branch: replay writes that touch other
paths, and make the user choose only where a path changed on both sides.

## Decision

When a local draft cannot fast-forward onto origin's copy of the draft:

1. Find the merge base `S` of the local draft tip `L` and origin's draft tip `O`. Both started from
   the same publish commit, so `S` exists whenever the draft has any history in common.
2. `localChanged` is the set of paths that differ between `S` and `L`. `originChanged` is the set
   that differ between `S` and `O`. Both are path-level tree diffs, not text diffs.
3. A path in both sets is a clash. A clash with no choice is a `*SyncConflict`, and nothing is
   pushed for any draft. The caller resolves each clashing path as Mine (the local version) or
   Theirs (origin's version), as ADR 0006 does for publish.
4. Otherwise a new draft commit is written on top of `O`. It carries the local version of each
   `localChanged` path, except a clashing path resolved as Theirs. Its `Draft-Base` is `O`'s, and
   its `Draft-Touched` is the union of `O`'s and the paths changed locally.
5. The new commit is pushed as a fast-forward of `O`, leased on `O`, along with every other draft
   in the same push. The local draft ref is then removed.

The draft's base does not move. Every path in a draft was derived from the publish commit the draft
started from, so `Draft-Base` stays correct after a replay. A path that one device changed and the
other device did not touch is still compared against that base at publish time, which is what
ADR 0006 needs.

A local draft that is an ancestor of origin's (nothing new to send) is dropped. A draft origin has
deleted is re-created by the next sync that still has local saves; the saves are not lost.

## Consequences

- Two devices editing different files in the same draft merge without the user seeing anything.
- The user sees a choice only where both devices changed the same file. The choice uses the same
  `Conflict` shape and per-path Mine/Theirs as publish.
- A replay is a new commit, so the draft's history on origin is one commit per sync, not one
  per save. Drafts have no history worth keeping, so this is accepted.
- A draft started at different publish commits on two devices keeps the base of the copy origin
  holds. A path the other device changed from the other base is compared against that base at
  publish, which may raise a conflict that is not strictly needed. This is safe (no silent loss),
  and rare: it needs two devices to start the same draft from different publish commits.

## Alternatives considered

- **Refuse and let the user publish or discard** (the previous behaviour): rejected; discarding
  one device loses its saves.
- **Move `Draft-Base` to the replay tip and track a base per path**: rejected for now. The
  single base already gives correct results, and per-path bases would change the trailer format
  in ADR 0008 for no gain in the cases above.
- **Keep one draft branch per device**: rejected for v1; it changes the ref naming in ADR 0008
  and makes the list of drafts harder to read.
- **Last writer wins**: rejected; it silently drops edits, as ADR 0006 says.

## Verification

- `core/site` tests: two devices editing different files in one draft sync and both edits reach
  origin; the same file on both devices gives a `*SyncConflict` with nothing pushed; resolving it
  as Mine or Theirs pushes the chosen version; a draft that only fast-forwards is pushed as before.
- A replay commit's `Draft-Base` equals the base of the origin copy, and its `Draft-Touched`
  lists the union of both devices' paths.
