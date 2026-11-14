# 0005: Draft metadata in commit trailers; pushes use leases

- Status: accepted (2026-11-13)

## Decision
Every draft commit ends with git trailers recording the draft's base revision on the publish branch and the full set of paths the draft has touched so far:

```
Draft-Base: <publish-branch commit the draft started from>
Draft-Touched: content/posts/hello.md
Draft-Touched: static/images/hello.jpg
```

Publish reads only the draft tip's trailers, so it works from a depth-1 clone without walking draft history. Publish copies the draft's blob hashes for touched paths onto the latest publish-branch tree (deleting paths the draft deleted). It refuses (`ErrConflict`) if the publish branch changed any touched path since `Draft-Base`. If the base commit isn't local, it is fetched by hash at depth 1.

Every push is atomic and every ref command carries the old value we built on; a new ref is sent with old = zero, so it must not exist yet. A publish moves the publish branch and deletes the draft in one push. Direct edits and draft saves replay onto a moved branch only when none of their paths changed there; otherwise `ErrConflict`.

## Consequences
- Trailer keys are product-neutral, so they survive the rename. Draft commits written by other tools without trailers can't be published by us until re-saved.
- Pushes bypass go-git's `Remote.Push` and talk to receive-pack through `transport.Session.Push` (see `gitsync_push.go`). In v6.0.0-beta.1 `Remote.Push` always takes each command's old hash from the server's advertisement, so it can't require a ref to be absent, and its client-side fast-forward check is wrong in shallow clones (it treats parents of shallow commits as boundaries). Sending our own commands makes receive-pack enforce every lease, including "must be absent", in one transaction, which is `--force-with-lease` semantics.
- Atomic pushes are required for multi-ref updates (publish); a server without the `atomic` capability is refused rather than updated ref by ref.
- Update 2026-11-14: the earlier known gap (two devices creating the same new draft at once could overwrite each other) is fixed by the above; `TestPushNewRefRejectedWhenItAppeared` now runs.
