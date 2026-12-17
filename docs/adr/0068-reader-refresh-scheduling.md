# 0068: Reader refresh scheduling

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0042 (the Reader: "background refresh scheduling is the shell's to choose"), ADR 0066 (the first slice),
  ADR 0067 (discovery). In pressroom: `core/api/reader_prefs.go` (`due`, `FeedOptions`), `reader_feeds.go` (`RefreshFeeds`),
  `reader/opml.go` (the options).

## Context

A reader that is opened once a day should not fetch every feed on every open, and a busy feed may need checking more often
than a quiet one. Pressroom gives each subscription an interval and a pause, and a refresh of everything fetches only the
subscriptions that are due. The core has no timer: the shell calls refresh when it chooses, as ADR 0042 says.

The first slice (ADR 0066) already kept each subscription's options in the OPML file, but refresh-of-everything ignored the
interval, and nothing could change the options or tell the shell when the next source would be due.

## Decision

1. **A subscription is due** (`reader.Due`) when it is not paused, and either it has no interval, or it has never been
   fetched, or its interval has passed since its last successful fetch.
2. **Refresh of everything fetches only the due sources.** Naming sources to refresh always fetches them, paused or not.
3. **A failed fetch does not move the last-fetch time.** A failing source is retried at the first refresh after its interval
   has passed since its last good fetch. This is pressroom's behaviour. Backoff for failing feeds is recovery machinery and
   belongs in a later slice.
4. **The schedule is a query, not a timer.** `ReaderSchedule` returns the ids due now, and the time the next source that is
   waiting on its interval becomes due (`nextAt`, "" when none is waiting). The shell arms its own timer from it, and calls
   refresh of everything when the timer fires or when the app opens.
5. **Options are changed one subscription at a time.** `ReaderSetOptions` sets whether a source is paused, its interval in
   minutes (0 for every refresh), and whether its posts are read in full. Its address, title and folder do not change. A
   negative interval is `invalid`; an unknown subscription is `notFound`.
6. **The core makes no network calls for scheduling.** Only refresh fetches.

## Consequences

- A paused source is never fetched by refresh of everything, but a refresh that names it still fetches it.
- A source that has never been fetched is due at once, so a newly added feed is fetched on the next refresh.
- Changing an interval does not reset a source's last fetch: a source is due at its new interval counted from its last fetch.

## Not in this slice

- **Timers and app lifecycle.** The shell arms the timer; the core does not run one.
- **Backoff for failing feeds.** A failing source is retried on the normal schedule, as pressroom does.
- **Readable copies** (the option is stored, the full-page fetch is not built yet).

## Verification

- `go test ./reader -run "Due|Schedule|SetOptions|Nothing"`: a paused source is never due; a source with no interval is due at
  every refresh; a source never fetched is due; an hourly source is due only after its hour; the schedule names the due
  sources and the time of the next one; options change only what they name, and refuse a negative interval and an unknown
  source.
- `go test ./bridge -run ReaderScheduleAndOptions`: a new source is due at once; after a fetch with a 60-minute interval it is
  not due and the schedule names the next time; a refresh of everything then fetches nothing; the reply codes are `invalid`
  and `notFound`.
