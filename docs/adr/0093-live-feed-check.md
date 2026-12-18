# 0093: Live feed check

- Status: accepted
- Date: 2026-12-18
- Related: ADR 0083 (which deferred the live check), ADR 0084, 0085, 0086 (the feeds per generator), ADR 0088 (the build
  marker's live check, which this follows), ADR 0092 (item limits), ADR 0019 in pressroom (the live check of the deployed
  feed). The reader's feed parser (`core/reader`, ParseFeed) reads the feed.

## Context

The app writes or reports a site's feed, but only at publish time. It can't tell whether the feed is actually live: the
build may have failed, the path may differ from what the app expects, or the feed may hold more items than the limit.

## Decision

**The core fetches the deployed feed and reports what it finds.** The shell gives the site's address, as it does for the
build marker (ADR 0088). The core keeps nothing.

- **The address.** The site address plus the feed path for the generator: the config's `FeedPath` for Hugo, Zola and
  Jekyll; `/rss.xml` for Astro; `/feed.xml` for Eleventy. A request carries a random query string, so caches don't answer.
- **What is checked:**
  1. The feed is reachable (HTTP 200).
  2. It parses as RSS, Atom or JSON Feed (ParseFeed).
  3. Its item count is within the configured limit, when the config sets one (Hugo and Jekyll; ADR 0092).
  4. Its title matches the site's configured title, when the config has one.
- **States.** `ok` (every check passes), `warning` (the feed is live but the limit or title differs, or it is empty),
  `notFound` (HTTP 404), `notAFeed` (the response does not parse), `unreachable` (the network failed or the status is
  another error), `neutral` (no address, or a generator with no feed).
- **Size.** A response is read up to 5 MB. A larger one is `notAFeed`.
- **No writes.** The check changes nothing in the site.

## Consequences

- A feed that is live but stale after a publish shows as `warning` or `ok` depending on the content, not as a failure.
  The check reads only what the site serves now, so it can't see a deploy that is still running. The build marker (ADR
  0088) answers that question.
- Eleventy and Astro have no configured title or limit in this check, so only checks 1, 2 and the path are made for them.
- The feed path for Hugo, Zola and Jekyll comes from the config. A site with a custom path that the app doesn't read
  reports `notFound` on the default path, and the message names the path it tried.

## Verification

- `go test ./feedcheck`: each state against an `httptest` server (a valid RSS feed, an Atom feed, a JSON feed, a 404, a
  503, a body that is HTML, a body over the limit); the item-count and title comparisons; the random query string is sent.
- `go test ./bridge -run FeedLiveCheck`: a Hugo site with a title and limit: a feed that matches is `ok`; one with too many
  items is `warning`; an empty address is `neutral`.
