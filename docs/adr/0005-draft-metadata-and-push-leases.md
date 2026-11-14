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

Every push that updates an existing ref pins that ref's expected old value (`RequireRemoteRefs`) and is atomic. A publish moves the publish branch and deletes the draft in one push. Direct edits and draft saves replay onto a moved branch only when none of their paths changed there; otherwise `ErrConflict`.

## Consequences
- Trailer keys are product-neutral, so they survive the rename. Draft commits written by other tools without trailers can't be published by us until re-saved.
- go-git v6.0.0-beta.1's client-side fast-forward check is wrong in shallow clones (it treats parents of shallow commits as boundaries). We force updates to leased refs (`+` refspec); the lease plus receive-pack's old-hash check make this equivalent to `--force-with-lease`.
- Known gap: go-git can't require a ref to be absent, so two devices creating the same new draft name at the same moment can overwrite each other's first commit. The loser's next save fails its lease. Fix later by sending the update with old = zero through the transport layer (test `TestPushNewRefRejectedWhenItAppeared` is skipped until then).
