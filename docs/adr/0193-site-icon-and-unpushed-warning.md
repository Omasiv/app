# 0193: A site's icon comes from its live address, and removing a site counts its unpushed drafts

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("icon & warning on General")
- Supersedes: none
- Related: 0013, 0119, 0192; Pressroom `core/api/site_icon.go`, `ui/app/src/settings/SiteIdentity.tsx`, `SiteSettings.tsx`

## Context

ADR 0192's General page left out two parts of Pressroom's: the site's icon, fetched from its live address, and a count
of the changes that would be lost when the site is removed. Sites showed a letter badge. Removing a site warned only in
general terms.

## Decision

1. **Finding icons.** `siteicon.Find` reads the live page (at most 512 KB) and lists the icons it names
   (`<link rel="icon">`, `apple-touch-icon` and the like, the touch icon and larger sizes first), then the usual
   `/apple-touch-icon.png`, `/favicon.png` and `/favicon.ico`. SVG icons and ones for a dark page are left out, as the
   Reader does: they cannot be drawn, or are white. Each icon that answers with an image, of at most 1 MB, is a candidate with its
   address, type, size and bytes; one over 64 KB is marked too large. The bridge's `SiteIcons(liveURL)` returns them. It
   touches the network only when the person asks, from the General page.
2. **Keeping an icon.** The shell keeps the chosen icon's bytes on this device, beside the site's clone, as
   Pressroom did ("kept on this device"). It does not sync: each device fetches its own. The shell shows only icons the
   system can draw. One drawable icon that is not too large is kept at once; otherwise the person chooses.
   The icon then replaces the letter badge wherever the site is shown. It can be removed again.
3. **Unpushed drafts.** A draft with a local ref holds saves that are not on the host: sync deletes the local ref once
   it has pushed (ADR 0013). `SiteUnpushed(dir, branch, prefix)` returns the names of those drafts, read from this
   device's copy without the network. Removing a site says how many there are and that they will be lost.

## Consequences

- An icon from another device is not shown until this device fetches it.
- The count is of drafts, not of single saves, which is what the person can recognise.

## Alternatives considered

- **Syncing the icon with the site's record:** the record would grow by up to 64 KB per site in the synced state.
- **Fetching the icon on every launch:** it would touch the network without being asked.

## Verification

`TestFindListsThePagesIconsThenTheUsualOnes`, `TestFindMarksALargeIconAndSkipsWhatIsNotAnImage` (core/siteicon);
`TestSiteUnpushedNamesTheDraftsNotOnTheHost` (core/bridge); `SiteIconStoreTests` (OmasivUI).
