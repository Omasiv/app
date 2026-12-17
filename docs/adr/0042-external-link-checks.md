# 0042: External link checks

- Status: accepted (tested against a local server; no outside host is contacted)
- Date: 2026-12-17
- Related: ADR 0041 (the link index), pressroom ADR 0061 (`links_external.go`, `links_cache.go`)

## Context

Pressroom checks the external links of a site in the background, keeps each result for a week on the device, lets the
author ignore a link, and can re-check one. It refuses to request local addresses. The core keeps no device state: the
shell keeps results and the ignore list, as it keeps accounts and tokens (ADRs 0032–0036).

## Decision

1. **`links.Check(ctx, urls, opts, each)`** checks URLs with a few workers and calls `each` with each result as it is
   known. It returns when every URL is done, or when `ctx` is cancelled. A cancelled check is not reported: a result
   that was never made is not stored as one.
2. **How a URL is judged** (as pressroom does): a HEAD request, a GET when HEAD is refused (405, 403, 501, 404, 410); up
   to five redirects followed by the core, with no credentials and no cookies; a 2xx is `ok`, or `moved` when the first
   answer was a permanent redirect (the new address is kept, fragment included); 404 and 410 are `broken`; 5xx and
   timeouts and connection failures are `unreachable`; other 4xx, and a redirect that goes off http(s), are `unknown`.
3. **Local addresses are refused.** Unless `AllowLocal` is set, a host that is `localhost`, `*.localhost`, `*.local`,
   `*.internal`, or a loopback, private, link-local or unspecified address is `unknown` ("Skipped: local address") and
   not requested. A dial-time check refuses those addresses even when a public name resolves to one.
4. **Results are the shell's.** `links.Apply(links, results, ignored, now)` fills in each external link from the results
   the shell holds: a URL with no result is `unchecked`, a result older than `StaleAfter` (seven days) is `stale`, and an
   ignored URL is `ignored`. `Index.ExternalURLs(ignored)` gives the distinct URLs still to check, sorted.
5. **Hosts are interleaved**, so a host with many links is not hit in a burst.

## Consequences

- The shell runs the check in the background, saves each result as it arrives, and cancels it when the author leaves.
  The core does the requests and the classification; it does not decide when to run or what to keep.
- A result for a URL that has since been removed from the site stays in the shell's store until it is pruned. The
  shell prunes against `ExternalURLs`.

## Not included

- Background runs, progress counts and the cancel button. Those are the shell's.
- Re-checking one link on demand. The shell calls `Check` with that one URL.

## Verification

`go test ./links -run 'Check|Apply|Interleave'`: a local server answers ok, a permanent move (with its new address), 404,
500, a 403 that the GET also refuses, and a redirect loop, each classified as above; local addresses are skipped when
not allowed; a cancelled check reports nothing; the apply step fills statuses, marks missing and old results and ignored
links, and leaves internal links alone; hosts are interleaved.
