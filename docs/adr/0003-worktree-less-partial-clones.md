# 0003: Worktree-less git on partial clones

- Status: accepted (2026-11-13)

## Decision
Use go-git v6 (pinned beta) with shallow (depth 1) **and** partial clones (`blob:limit`). Never check out a worktree: read files from the object database and write commits by constructing trees. This is the default on desktop too, so mobile reuses a tested path. An "existing checkout" mode using system git may be added on desktop later.

## Consequences
- Large media is never downloaded just to commit; previews of existing images load from the host's raw-file URL.
- go-git v6 is beta: wrap it behind `core/gitsync` and keep tests against `core/internal/testgit`.
- No LFS support in any Go git library: `core/lfs` must at least respect `.gitattributes`.
