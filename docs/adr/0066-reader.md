# 0066: The Reader: feed subscriptions, items and read state (first slice)

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0042 (the Reader, as pressroom decided it), ADR 0041 (the library's repository, which the Reader's
  repository mirrors), ADR 0045 (the publish and sync API). In pressroom: `core/reader/`, `docs/adr/0042-reader.md`.

## Context

The Reader follows feeds, reads them, and keeps what is worth writing about. Pressroom's design (ADR 0042) puts it on the
account rather than on a site: subscriptions are an OPML file in the Reader's own git repository, so every device gets
them; items and read state live on each device.

The whole Reader is about 3,500 lines of core code in pressroom, plus discovery, explore, reactions, media and cleanup.
This slice takes what a reader needs to read: feeds, the subscriptions file, refresh, items, and read marks.

## Decision

1. **Subscriptions are an OPML file, `subscriptions.opml`, in the Reader's repository** (a directory the shell keeps in
   git). `LoadSubscriptions` reads it; `SaveSubscriptions` writes it whole, through a temporary file and a rename.
2. **A source's id is a hash of its kind and address,** so every device has the same id for the same subscription.
3. **Feeds are fetched and parsed** (`ParseFeed`): RSS 2.0, Atom 1.0 and JSON Feed 1.x, with the common extensions. The
   parsers are pressroom's, on the standard library. Fetching is conditional (ETag, Last-Modified), with a 20-second
   timeout and a 5 MiB cap, http and https only.
4. **Items are on the device, not in git:** one JSON file per source holds up to 300 items, newest first. Refresh merges by
   item id, so a refetch never duplicates, and drops the oldest past the cap. A failing source keeps its items and records
   its error; one bad feed never fails a refresh.
5. **Content is Markdown.** A feed's HTML is converted with `html-to-markdown` v2 (**a new dependency, v2.5.2, the version
   pressroom pins**, and its one dependency `dom`), so the shell renders it with its sanitising preview. A feed's HTML is
   never rendered as HTML.
6. **Read state is per device,** in the shape ADR 0042 chose: per source, "read up to a date", with the exceptions listed.
   Mark one item read or unread, or mark all read. Syncing read state later does not change its shape.
7. **Sources this build does not fetch are kept, not dropped.** Bluesky and Standard.site subscriptions (`at://` addresses)
   are read from and written back to the OPML file unchanged, so a file shared with pressroom loses nothing. Refreshing one
   records `ErrUnsupportedKind` as its error. Their fetch needs the atproto identity resolver, which is a later slice.
8. **Not in this slice:**
   - **Discovery** (finding a feed from a site's address). The parser for `<link rel="alternate">` is not ported yet.
   - **Atproto sources** (Bluesky accounts, Standard.site publications): fetch and resolve.
   - **Explore, reactions** (reply, like, bookmark, quote), **media and the player**, **cleanup**, and **readable copies**
     (`Readable`, fetching the full page for a summary-only feed).
   - **The repository's set-up** (create, clone, attach, unlink). The core works on the directory the shell gives it.
   - **Background refresh.** The shell calls refresh when it chooses, as ADR 0042 says.

## Consequences

- A device with the Reader's repository and an empty data directory shows every item as unread until it marks some read.
  That is ADR 0042's cost, and the reason read state will need syncing later.
- Refresh makes network calls, one per source, four at a time. Nothing else in this slice touches the network.
- The OPML file can hold sources this build cannot fetch. The shell should show them as unsupported rather than hide them.

## Verification

- `go test ./reader`: RSS, Atom, JSON Feed and podcast enclosures parse; conditional fetches and redirects behave as
  pressroom's tests pin; OPML round-trips, including unsupported kinds, which survive a later write; adding a feed records it
  once and refuses a duplicate or a non-web address; a refresh stores items and a second refresh of the same feed adds
  none; read marks work per item and in bulk; removing a subscription forgets its items; an unsupported source records
  `ErrUnsupportedKind`.
- `go test ./bridge -run Reader`: add, duplicate and file-address refusal, refresh against a local feed server, items with
  read marks, mark read, and remove.
