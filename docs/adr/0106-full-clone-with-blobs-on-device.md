# 0106: Full clone with blobs on device, superseding the partial clone

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: 0004 (partial clone with full history)
- Related: ADR 0003 (git is the sync layer), ADR 0011 (host OS pieces as core interfaces),
  ADR 0012 (in-process test server), ADR 0044 (write API: credentials), spike
  `docs/spikes/0004-clone-size`, device logs of 2026-12-19 (iPad, clone of `webxsid/webxsid`)

## Context

ADR 0004 clones each site with `filter=blob:none`, so only history and trees come down, and
a blob is fetched when a screen needs it. That needs go-git's clone to write through its
filesystem layer.

On an iPad (iOS 27, developer build, 2026-12-19) every clone failed with
`repo: network: statat …/shell/clones/<id>: operation not permitted`. The device log shows the
clone folder absent before the clone, and its parent folder readable and empty. Foundation
reads the same folders on the device without error. The failing call is inside go-billy v6
beta.1's bounded filesystem, which opens the folder through Go's `os.Root`. The simulator
runs the same code and does not fail. Creating the folder first did not help.

go-git v5.19.4 (stable) clones through the plain OS filesystem, which avoids `os.Root`. Its
`CloneOptions` has no blob filter, so v5 cannot make a partial clone. The core's only
partial-clone path is the v6 beta clone.

Measurements that bear on the trade-off:

- Spike `docs/spikes/0004-clone-size` (dummy site, 500 commits, 41 images of 3 MB kept in
  history): partial clone 0.3 MB on disk, 0.67 s; full clone 123.4 MB, 5.0 s. A local walk of
  500 commits takes 6 ms.
- The real site `webxsid/webxsid`: a full-history bare clone is a 5.06 MiB pack with about 2,250
  objects, on disk 5.6 MB.

Options to keep the partial clone (own filesystem over plain `os` calls on go-git v6; a
go-billy v5 filesystem adapted to the v6 types) cost a new OS-facing layer in core, which
ADR 0011 keeps behind an interface. They were not taken now.

## Decision

Clone every site with full history and all blobs. No blob filter. The core uses go-git v5.19.4
(stable) for clone, fetch, push and listing. All blobs of a site are on the device after the clone, so reads
of files and images are local.

Rules for code that depends on this:

- A read of a clone never needs the network. Reads of a private site need no credentials once
  cloned. Clone, fetch and push still need them (ADR 0044).
- `ReadFile`, `FetchFile` and `ErrBlobNotLocal` stay in `core/repo`. A full clone does not return
  `ErrBlobNotLocal`, but the code is correct if a partial clone is ever used again.
- The clone is bare and worktree-less (ADR 0003), so the device stores the object store only.

## Consequences

- Clone size and first-clone time grow with history and with the media in it. An image-heavy
  site can be about 40 times larger than a partial clone (123 MB against 0.3 MB in the spike).
  The sites measured so far are small: `webxsid/webxsid` is 5.6 MB.
- The overview measures every image at once, so `Unmeasured` is zero for a new clone.
- The partial-clone tests now assert the full clone: `TestCloneIsBareWithFullHistoryAndBlobs`
  (`core/repo`), `TestOpenReadsWithoutNetwork`, `TestFSListsWithoutBlobsAndReadsOnceFetched`,
  `TestOverviewFlagsLargeImagesOnly` (`core/overview`), and
  `TestReadsAreLocalAfterACloneOfAPrivateSite` (`core/bridge`).
- The shells need no change. The wire format is unchanged.
- Dependency change: `github.com/go-git/go-git/v6` (beta.2) is replaced by
  `github.com/go-git/go-git/v5` v5.19.4. Licence Apache-2.0, compatible with AGPL-3.0-or-later. (The licence is now MPL-2.0, ADR 0158; Apache-2.0 is compatible with it.)

### Optimisations kept under this decision

These keep the full clone from costing more than it has to:

- The clone is bare and worktree-less, so no checked-out files are written.
- Reads walk local history and trees, not the network. The spike measured a 500-commit walk at 6 ms.
- Overview, Health, Deploys and the Reader read the clone on the device. A screen does not
  reach the network to show a file.
- The on-demand blob path (`FetchFile`) is kept, so partial clones can return without rewriting
  the readers.

Any further optimisation to record here: name it and point to its code or measurement.

## Alternatives considered

- **Keep the partial clone with an own filesystem over plain `os` calls on go-git v6**: not
  taken now. It needs a new OS-facing layer in core (ADR 0011) and time to write and test it.
  It stays the fallback for large sites (see Revisit).
- **Partial clone on go-git v5**: not possible; v5.19.4 has no blob filter for clone.
- **Depth 1 with a blob filter (the pressroom design)**: rejected in ADR 0004 and still rejected.

## Revisit

- A site whose clone is above 200 MB on the device (the threshold of the old mobile plan), or a
  device on which a clone fails. Then reopen the partial clone with a plain-`os` filesystem.
- Any size warning or limit is not built yet. Add it before release if the sites grow.

## Verification

- `pnpm core:test` passes on the change (2026-12-19).
- `pnpm core:gen`, `core:gen:check`, `core:format:check`, `core:vet`, `core:build`, `core:lint`
  (0 issues) and `go mod tidy -diff` pass; `swiftc -parse` on the generated Swift passes
  (2026-12-19).
- On device: none yet. Follow-up: clone `webxsid/webxsid` on the iPad and record the time and
  the on-disk size here.
- Still open: measure a real image-heavy site on device before release, and record the numbers
  here.
