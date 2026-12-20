# 0143: A map can show the posts of sites

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: point 5 of 0141 (site entries are not read)
- Related: 0062, 0099, 0141, 0142. In pressroom: `core/api/maps_inputs.go`, `ScopePicker.tsx`

## Context

A map's scope can name sites, as in pressroom, but the core did not read them and the form did not offer them. The user asked for them.

## Decision

1. **The scope names sites, and collections of them.** No collections means all. The file format is pressroom's and does not change. The site's
   id is the app's, which is the same on all of the user's devices.
2. **The shell passes the sites**: the name, the clone's folder, the branches and the sign-in, for the call only. The Library does not know
   where a site's clone is, and the core keeps no token.
3. **Posts are read as the app shows them**, with their drafts. A post links to a post, cites an address or a saved link, has tags, and has
   relation fields. Files that the clone has not fetched yet are fetched. Sites are read before the Library's write lock is taken.
4. **When one of a map's sites cannot be read, the map stays as it was** and says why. This differs from pressroom, which leaves the site's
   posts out. A map syncs, so a device without the site would otherwise take its posts off the map on every device.
5. **A map's scope can be changed** with the same form that makes a map. A site that is not in the app any more can be taken off there.

## Consequences

- While a site cannot be read, new notes do not come to the map either. Taking the site off the map solves that.
- The app has no page for a post yet, so a post on a map has no Open.
- Pressroom gives a site another id, so a map made there with sites needs its sites chosen again here.

## Verification

`go test ./maps ./library ./bridge`: a map of a real clone, the same map without the clone and without the site, and a changed scope.
`MapTests` in OmasivKit and OmasivUI: a site without a clone, the form's choices, and only the map's own sites are passed.
