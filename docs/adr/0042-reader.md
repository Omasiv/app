# 0042: The Reader: subscriptions in git, items and read state on the device

- Status: accepted (2026-11-20)

## Context

The Reader (docs/plan.md §10, build item 18) turns the app into a reading place next to writing: follow feeds, read them, save what is worth writing about (ADR 0022). Decided earlier: it belongs to the account, not a site; reading only for the first slice (no reply, like, bookmark or quote yet); atproto sources (Standard.site publications, Bluesky accounts) are in next to RSS, Atom and JSON Feed; subscriptions sync through git and read state stays on each device. Design: `Reader.dc.html` on the canvas.

## Decision

- **A new package, `core/reader`, pure Go, no UI, no cgo.** It has parsers, a fetcher, OPML, discovery and a device store. `core/api` exposes it (later change); the shells never import it.
- **The Reader has its own repository**, separate from the library (the Settings page "Reader repository" and the Library's are two things). It is set up exactly like the library (ADR 0041): it starts **on this device** with no host (`CreateReaderRepo`), a host can be attached later (`AttachReaderRepo`), an existing one can be cloned (`SetReaderRepo`), and it can be unlinked or removed again. The two share one implementation in `core/api` (a "repo slot": create, set, attach, unlink, remove, sync), so they cannot drift apart. It holds `subscriptions.opml` and a README.
- **Subscriptions are an OPML file** at `subscriptions.opml` in that repository, written whole by the app. Folders are top-level `<outline>` groups; the feed groups in the design (Friends, Dev, Photo) are folders. Entries are `<outline type="rss|bluesky|standard-site" text title xmlUrl htmlUrl>`; non-feed kinds keep an `at://` address in `xmlUrl` (a handle or DID for Bluesky; `at://<did>/site.standard.publication/<rkey>`, or just the DID, for Standard.site). Other OPML readers will show the RSS ones and ignore the rest.
- **A source's id is a hash of its address**, so the same subscription has the same id on every device.
- **Items live on the device, not in git.** One JSON file per source under `<dataDir>/reader/items/` holds up to 300 items, newest first; refresh merges by item id and drops the oldest. Item ids are a hash of the feed's GUID (or the link), so a refetch never duplicates. Content is stored as Markdown (the same converter as saved copies, `html-to-markdown`), so the UI renders it with the editor's sanitising preview. Nothing the feed sends is rendered as HTML.
- **Read state is per device and shaped to be syncable later** (plan §10): per source, `{upTo, read[], unread[]}`. An item published at or before `upTo` is read unless it is in `unread`; a later item is unread unless it is in `read`. "Mark all read" moves `upTo` and clears both lists, so the state stays small. Syncing it later is a file in the library repository or a side branch; nothing about the shape changes.
- **Fetching** is conditional (`ETag` / `Last-Modified`, kept in `<dataDir>/reader/state.json` with the last status and error), 20 s timeout, 5 MiB cap, http and https only, a few sources at a time. A failing source keeps its items and shows its error (the design's amber triangle); one bad feed never fails a refresh.
- **Parsers are our own, on the standard library** (`encoding/xml`, `encoding/json`) for RSS 2.0, Atom 1.0 and JSON Feed 1.x, with the common extensions (`content:encoded`, `dc:creator`). `golang.org/x/net/html`, already a dependency, finds `<link rel="alternate">` feeds when someone adds a site address. No new dependency.
- **atproto sources need no sign-in.** Bluesky: the public AppView `app.bsky.feed.getAuthorFeed` (posts without replies or reposts), each post an item. Standard.site: the author's PDS `com.atproto.repo.listRecords` for `site.standard.document`, filtered by publication when the address names one; the item URL is the publication's `url` plus the document's `path`. Handles resolve through a small interface the caller implements (`core/atproto`'s identity resolver in practice), so the reader does not depend on the OAuth code.
- **Out of scope for this slice:** replies, likes, bookmarks and quotes; full-text fetching for summary-only feeds; syncing read state; background refresh scheduling (the shell chooses when, as it does for sync); WebSub.

## Consequences

- A new device gets the subscriptions at once (from the library) and refetches the items; read state starts empty there, so a new device shows everything as unread until marked. That is the cost of not syncing read state yet, and the shape above is why adding it later is not a rewrite.
- Items are not backed up: they are a cache of what the feeds still serve. Saving an item to the Library (ADR 0022) is how something is kept.
- Subscriptions are never tied to a host: a device-only Reader repository works fully, and attaching one later, or unlinking it, never loses a subscription.
