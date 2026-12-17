# 0003: Git is the sync layer, with no worktree

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0002 (git is the sync layer), pressroom ADR 0003 (worktree-less
  partial clones), `docs/design/old-gitsync-review.md`

## Context

The product is a Markdown CMS for static sites, with no server of its own. Each site is a
git repository the user owns. The old app showed that a worktree-less design works: it
reads files from the object database and writes commits by building trees in memory. No
checkout, no index and no merge engine are needed. The review
(`docs/design/old-gitsync-review.md`) confirms the idea is sound.

## Decision

- The app has no backend. Devices sync only through the site's git remote.
- The core never needs a worktree. It reads any revision from the object database and
  writes commits by building trees.
- No merge or rebase engine is part of the core (see ADR 0006).

## Consequences

- The git layer is the most testable part of the core, with no UI or OS in the way.
- Sites with a checked-out worktree (a local folder) are not supported in v1 (see ADR 0009).
- Some hosts build every branch. Users may need to ignore the draft branch prefix in their
  host's build settings; document this in the user guide.

## Alternatives considered

- **Server-side sync service**: rejected; it conflicts with "no backend" and adds running
  and paying for a service.
- **Use a checked-out worktree**: rejected; it adds index, dirty state and merge handling
  that the product does not need.

## Verification

- A grep for worktree or index use in `core/repo` returns nothing (CI check to add with
  the first git code).
- All git-layer tests run against the in-process test server (ADR 0012) with no checkout.
