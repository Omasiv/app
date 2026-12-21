# 0151: Every way to add a feed is in one dialog

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Related: 0079, 0091, 0130, 0148, 0150

## Context

The core has curated lists of feeds (0091) and can import an OPML file (0079). Neither had a screen.

## Decision

1. **"Add a feed" has all three ways**: an address, a file from another reader, and the curated lists. There is no Explore page.
2. **One field takes an address or a word.** A word finds lists by their title. Only text that looks like an address can be added.
3. **A list opens in the same dialog.** Its feeds are searched, selected and followed together, as one commit. Those that are followed already
   say so and can't be selected.
4. **They go to a folder named after the list**, unless the user chooses another or none.
5. **At most 200 feeds of a list show at once.** A longer list says so and is searched.
6. **The Standard.site directory is left out** until the Reader can read those feeds. (Superseded by ADR 0159.)

## Consequences

- A list is fetched when it is opened, so the site that has it knows that someone did.
- A feed in a list whose address is not a web address is not shown.

## Alternatives considered

- **A page of its own**: more room to look around, for something that is used now and then.

## Verification

`ReaderTests` in OmasivKit and OmasivUI, and `ExploreTests` in OmasivKit.
