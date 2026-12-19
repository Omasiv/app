# 0004: Partial clone with full history (`blob:none`), not depth 1

- Status: superseded by 0106 (full clone with blobs on device, 2026-12-19)
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none (replaces the depth-1 choice of pressroom ADR 0003 for the new core)
- Related: ADR 0003, ADR 0005, `docs/design/old-gitsync-review.md` (section "Depth 1
  everywhere")

## Context

The old core cloned every site at depth 1, with a blob filter. That saved space, but it
cost:

- File history needed the GitHub or GitLab REST API, and other hosts had no history.
- The push was hand-written, because a shallow clone broke go-git's fast-forward check.
- Base lookups for drafts needed special code (old `FetchFile`, `ensureCommit`).
- Local-checkout mode refused shallow repositories.

For a personal-site repository, history is usually small, so the saving from depth 1 is
small too.

## Decision

Clone with a blob filter (`filter=blob:none`) and full commit history. History and trees are
always local. Blobs are fetched on demand, explicitly:

- `repo` exposes `ReadFile(rev, path)`, which reads only local objects and returns
  `ErrBlobNotLocal` for a blob the clone left out. It never touches the network.
- `repo` exposes `FetchFile(ctx, rev, path)`, which reads locally first. On `ErrBlobNotLocal`
  it looks up the blob's hash in the tree, fetches that one object by hash
  (refspec `<hash>:refs/gitsync/blob`, then removes the temporary ref), and reads again.
  It does not move any branch or tag.
- A caller that needs a blob the clone left out (the reader, the image view, a file's
  history) calls `FetchFile`. Nothing reads blobs implicitly.
- The pattern is the one the pressroom app uses (`core/gitsync/gitsync_read.go`, tested by
  `TestFetchFileDownloadsMissingBlob`). go-git does not fetch on read (spike S0b), so the
  fetch is written by hand, as in pressroom.

## Consequences

- File history works on every host, from local objects, with no host API.
- Base lookups and merge-free replay read commits from local history.
- The leased push (ADR 0007) works with go-git v6 beta.2 on this history (spike, 2026-12-16).
- Clone size grows with history, not just with the current tree. Measure a large real site
  before release. Warn the user above a size threshold, as the old mobile plan did
  (~200 MB).
- Blob fetches need network and are explicit (see Decision). A reader that shows an entry
  whose blob is not local must handle `ErrBlobNotLocal` and fetch, and must show that the fetch
  is in progress. Reads of an entry not yet fetched can be slow on mobile; keep this in mind for
  the iOS shell.
- The blob fetch depends on the host accepting a request for a reachable object by its hash.
  The pressroom test server enables this (`uploadpack.allowAnySHA1InWant`). Whether GitHub,
  GitLab and Bitbucket allow it is not yet verified; it is checked by the opt-in real-host test.
- A `blob:none` clone cannot be checked out with go-git v6 beta.2 (`file not found`, spike probe).
  The worktree-less design (ADR 0003) avoids this path.

## Alternatives considered

- **Depth 1 with a blob filter (old design)**: rejected for the reasons in Context.
- **Full clone with blobs**: rejected; it is needlessly large for the common case of a
  text-only site with a few images.

## Verification

- Measure clone time, clone size and history fetch time for a real site of at least 100 MB
  and a site with long history, and record the numbers in this ADR's Consequences before
  the first release.
- Partial result (2026-12-16, `docs/spikes/0007-lease-push`): clone with `blob:none`, full history
  and no checkout works over HTTP (S0); a missing blob is not fetched on read (S0b).
- Blob fetch, by reading the pressroom code: `TestFetchFileDownloadsMissingBlob` and
  `TestFSBlobNotLocal` pass (pressroom `core/gitsync`, 141 tests, 2026-12-16). Those tests use a
  depth-1 clone. The full-history case is tested in `core/repo` (`TestFetchFileReadsAnOldRevision`,
  2026-12-17), against the in-process server (ADR 0012).
- Measured on a dummy site (2026-12-17, `docs/spikes/0004-clone-size`): 500 commits, 41 images
  of 3 MB kept in history (124 MB in the source `.git`). The `blob:none` clone took 0.67 s and
  0.3 MB on disk; a plain full clone took 5.0 s and 123.4 MB. A local walk of 500 commits took
  6 ms; fetching one 3 MB image took 107 ms (loopback). Each blob is one round trip, so a page with
  many images pays that per image.
- Still open: the size threshold, which needs a real site and a real host (the measurement used
  a loopback server and generated files). Measure on a real site before release.
