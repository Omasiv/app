# 0284: Spotlight finds the user's own writing, unless it is turned off

- Status: accepted
- Date: 2027-01-01
- Deciders: the user
- Supersedes: none
- Related: 0003, 0135, 0233, 0237, 0259, 0283

## Context

The palette finds notes, links, maps, sites and posts, but only inside the app. Spotlight's index stays on the device. Somebody who uses the unlocked
device can see what is in it.

Apple's shared index of App Intents starts at iOS 18 and macOS 15, and the app runs on iOS 17 and macOS 14. Listing a collection can download posts
that are not on the device, which must not happen behind the user's back (ADR 0003).

## Decision

1. **Listed**: notes with their text, saved links with the user's words, maps, sites, and posts by title and tags, drafts included. The Reader's posts
   are left out, as there are many and they are not the user's. The Scratchpad is left out too.
2. **Show in Spotlight** in Settings is on at first. Turning it off removes everything from the index, and the page says so if that fails.
3. **One description serves both**: `SystemItem` is what the index, and the Open action of ADR 0283, are made from. The index uses `CSSearchableItem`.
4. **Only what changed is sent.** A file on the device holds a digest for each item, and never its words. Changes wait five seconds, and are sent at
   once when the app goes to the background.
5. **Something that can't be read keeps what the index has of it.** What is gone from the Library or a site leaves the index.
6. **The core lists a site's posts offline** with `SiteEntries`. A post whose file is not on the device has its slug for a title.

## Consequences

- Each item needs a `displayName` besides its title. Without it the index takes the item, reports no error and shows nothing
  ([Apple's forums, 734996](https://developer.apple.com/forums/thread/734996)).
- A change that another device made shows after this one has synced it.
- A new kind of item needs one more case in `SystemItem`, and both features have it.
- Revisit trigger: the app needs iOS 18, or the text of posts is wanted in Spotlight.

## Alternatives considered

- **`IndexedEntity`**: it would leave out iOS 17 and macOS 14.
- **Sending everything at each start**: simple, and slow with many notes.
- **Off at first**: few people would find it. Apple Notes and most editors are searchable from the start.

## Verification

`TestSiteEntries` (core/bridge), `SpotlightTests` (OmasivUI). Spotlight itself is checked by the user.
