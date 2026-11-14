// Package gitsync wraps go-git v6 behind a small API: bare depth-1 partial clones,
// reads from the object DB, commits built from trees (no worktree), draft branches,
// squash publish, and fetch-compare-push with leases. See docs/adr/0002 and 0003.
package gitsync
