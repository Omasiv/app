# 0002: Git is the sync layer, drafts live on branches

- Status: accepted (2026-11-13)

## Decision
No backend. Devices sync only through the site's git remote. Each draft is its own branch `<prefix>/drafts/<collection>/<slug>` (prefix configurable). Publishing builds one commit on top of the latest publish branch containing only the files the draft touched (squash by tree construction), and pushes it together with the draft-branch deletion. Edits to published entries commit straight to the publish branch by default.

## Consequences
- No merge/rebase engine needed (go-git can't do them).
- Always fetch and compare before pushing; go-git reports stale pushes in shallow clones as `object not found`.
- Some hosts build every branch: document how to ignore the draft prefix.
