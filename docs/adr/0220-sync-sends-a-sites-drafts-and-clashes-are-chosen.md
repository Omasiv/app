# 0220: A site's Sync sends its drafts, and a file changed on both sides is chosen

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (chose Sync in place of Fetch, and the Library's "Choose versions" sheet on every device)
- Supersedes: ADR 0177's points 3 and 4 (the Fetch button and pulling down to fetch), and ADR 0045's shape of a choice
- Related: 0003, 0006, 0013, 0045, 0169, 0177, 0186, 0207, 0212; pressroom's `ui/app/src/content/ConflictDialog.tsx`

## Context

The core could send a site's drafts (`Sync`, ADR 0013), but the app never called it. A draft could not be continued on
another device, and unpublished work was on one device only. A publish refused because the file also changed on the site
said to "publish it alone to choose", with nothing to choose with, though the core returns both versions and takes a
choice (ADR 0045).

Reading the core for this found two faults that nothing had met yet:

- A choice named a file and a side only. When the other version changed again while the person was choosing, the choice
  replaced a version they never saw.
- `Sync` deleted the local draft after its push without looking at it again, so a save made during the push was lost.

## Decision

1. **Sync takes Fetch's place on a site's overview.** It fetches, then sends every local draft in one push. It is the
   button of the Library and the Reader (ADR 0169): arrows up for drafts to send, down for changes on the host; a tap
   syncs, a long press (the arrow on the Mac) shows what waits, a failure, Choose Versions and Sync Now. As Fetch did
   (ADR 0177), it shows only with something to do, while it runs, or after a failure or a clash. Pulling the overview
   down syncs. Nothing syncs without one of these.
2. **"Choose versions" is one sheet on every device**, the Library's, with the two versions of each file under each other.
   A sync names them "This device" and "Other device", a publish "Your draft" and "Published site". It opens when a sync
   clashes, when publishing a post is refused for a conflict, and from the blocked draft in "Changes to publish". One
   whole version of each file is kept (ADR 0006); Cancel changes nothing.
3. **A choice is about the versions shown.** Each `wire.PathChoice` carries a `token` made from both versions, and a
   choice crosses the bridge as `{"side", "token"}` for its path. When either version has changed since, the choice does
   not count: the path is a conflict again, with the versions as they are now. The bridge refuses a choice with no token.
4. **Choosing the published version of every file a draft changes discards the draft**, so the site is not built for an
   empty commit. When only some files keep the published version, their Standard.site links and records are left as they
   are.
5. **Sync deletes a local draft only if it is still the one it sent.** A save made during the push stays, for the next
   sync.
6. **Open posts save before a sync**, and are read again after it when the sync changed them.

## Consequences

- Drafts reach the user's other devices, and are on the host if the device is lost.
- Sync pushes draft branches. A host that builds every branch may make preview builds of them.
- The overview no longer counts a fetch's progress; it says "Syncing…".
- A post typed in, in another window, during a sync that brings another version of it says that it changed elsewhere, as
  any stale post does.
- Revisit trigger: people forget to sync, which would argue for sending drafts on their own (against ADR 0003).

## Alternatives considered

- **Sync inside "Changes to publish"**: harder to find, and Fetch stays a second button.
- **Sync on every site page**: crowds the bar beside the publish pill.
- **The versions side by side on the Mac and iPad**: better for long posts, but a second layout to keep.
- **Sending drafts automatically**: against ADR 0003.

## Verification

`core/site/choice_test.go` (a choice about versions that changed is asked again; a save during a sync stays),
`core/bridge/publish_test.go`, `core/publish` (a file kept as published gets no link or record), and OmasivUI's
`SiteSyncTests`. The layout is checked by the user.
