# 0067: Reader discovery

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0066 (the Reader's first slice), ADR 0042 (the Reader, as pressroom decided it). In pressroom:
  `core/reader/discover.go`.

## Context

An author adds a subscription by typing something: a feed's address, a site's address, a Bluesky handle or a Standard.site
publication. Discovery turns that input into the sources to subscribe to, so the author never has to find a feed URL by hand.
Discovery subscribes to nothing; the shell shows the candidates and the author picks.

## Decision

1. **What discovery accepts, and what it returns:**
   - A **feed address** (or any address that answers with a feed): that feed.
   - A **page**: the feeds its `<link rel="alternate">` elements name, in page order, each once. When the page names none,
     the usual paths next to it are tried in order: `/feed`, `/feed.xml`, `/rss.xml`, `/atom.xml`, `/index.xml`,
     `/feed.json`, `/rss`. The first that parses is the one.
   - A **Bluesky handle** (`@name`, or `at://name`): a Bluesky source. Not fetched in this build (ADR 0066).
   - A **Standard.site publication** (`at://did/site.standard.publication/...`): a Standard.site source, not fetched yet.
   - Input without a scheme is read as `https://`.
   - Nothing found is `ErrNoFeed`, which the bridge maps to `notFound`. An empty input is `ErrNoFeed` too.
2. **Discovery makes network calls** (one request for the address, and up to the usual paths when needed), under the same
   20-second timeout and 5 MiB cap as fetching. It writes nothing.
3. **Adding a candidate uses the kind it names.** `AddSource(dir, kind, address, title, folder)` takes the kind. A feed needs
   an http or https address; a Bluesky or Standard.site source needs an address that names an actor. Anything else is
   `ErrAddress`, and the same subscription twice is `ErrDuplicate`. `AddFeed` is `AddSource` for feeds.
4. **Atproto candidates are subscriptions the build keeps.** A Bluesky or Standard.site subscription is written to the OPML
   file and reported as not supported, as ADR 0066 decides, until the atproto fetch is ported.

## Consequences

- An author can paste a site's address and get its feed, or a handle and get an account to follow later.
- Discovery of a page with several feeds returns each of them, and the author chooses. Discovery never subscribes on its own.
- A page that names no feed and has none at a usual path is "no feed found", not a failure. The shell says so.

## Not in this slice

- **Atproto fetching**: resolving a handle and reading its posts or documents. The identity resolver comes from `core/atproto`.
- **Readable copies** of feeds that send only a summary.

## Verification

- `go test ./reader -run Discover`: a feed address gives that feed; a page with two feed links gives both in order; a page with
  none gives the feed at a usual path; empty input is `ErrNoFeed`; a handle and a publication give their kinds.
- `go test ./reader -run AddSource`: an atproto source is kept and listed unsupported; an empty actor and a handle as a feed
  address are `ErrAddress`.
- `go test ./bridge -run ReaderDiscover`: discovery through the bridge, adding a candidate by its kind, and "notFound" for a
  page with no feeds.
