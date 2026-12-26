# 0234: The Reader exports its feeds as an OPML file

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (asked for OPML export); the details are proposed with the build, for review
- Related: 0076, 0079, 0146, 0150; Pressroom `mobile/app/feed-opml.tsx`

## Context

The app imports an OPML file (ADR 0079) and had no way to give one back. The feeds are already an OPML file in the Reader's
repository, but on a phone, or with no remote, the user can't reach it.

## Decision

1. **"Export feeds" is in the Reader's ⋯ menu**, under "Manage feeds", on every device.
2. **It gives `omasiv-feeds.opml`** to the share sheet on the iPhone, iPad and Duo, and to a save dialog on the Mac, as a map's
   export does (ADR 0146). That code is now shared (`ExportFile`).
3. **The file is the repository's own, byte for byte**: folders, titles, and omasiv's settings for each feed. It is read on
   this device, so export works offline and includes changes not yet synced.
4. **All feeds go in**, also when a folder or a feed is open.

## Consequences

- Importing the file into omasiv brings everything back.
- Another reader takes the ordinary feeds. Bluesky accounts, Standard.site publications and the lists of accounts followed
  have types only omasiv knows, and another reader may skip them or show them as broken.
- The file names the accounts whose follows are read. It has no sign-ins; those are never in the repository.

## Alternatives considered

- **Leaving out what other readers don't know**: the file would then not be a full copy, and nothing would say so.
- **Copy as OPML**, as Pressroom also has: the share sheet has Copy. It can be added for the Mac.

## Verification

`TestReaderExportOverTheBridge`, and the export tests in OmasivKit's and OmasivUI's `ReaderTests`. Not yet checked on a
device.
