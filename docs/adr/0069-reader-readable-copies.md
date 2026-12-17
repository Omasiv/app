# 0069: Readable copies in the Reader

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0042 (the Reader: a feed that sends only a summary is read as a copy of its page), ADR 0066 (the first slice,
  whose `Readable` option is kept per subscription). In pressroom: `core/clip/` (`fetch.go`, `extract.go`), `core/api/reader_hn.go`
  (`ReadArticle`).

## Context

Some feeds send only a summary, and many sites refuse to be shown inside another app. The Reader therefore shows a readable copy
of a post's page: the page's main content, as Markdown, rendered by the shell's sanitising preview. A subscription can ask for
this with its `Readable` option (ADR 0066), so the author does not have to open each post on the web.

Pressroom fetches the page when the author opens a post and does not store the copy. That is the behaviour kept here.

## Decision

1. **The copy is made from the page the item links to.** The core fetches the page, finds its main content with a readability
   library, and converts that to Markdown with the converter the Reader already uses (`html-to-markdown` v2, ADR 0066).
2. **Nothing is stored.** A readable copy is made when asked and returned. It is not kept on the device, so an offline copy
   is not promised.
3. **Pages are fetched as pressroom fetches them:** http and https only, a 5 MiB cap, a 20-second timeout, a browser-like
   `Accept` header, and the character set read from the response. A page that is not HTML is `invalid`; a page with no
   article in it is `notFound`.
4. **Two new dependencies, both pinned as pressroom pins them:** `codeberg.org/readeck/go-readability/v2` v2.1.3, which finds
   the main content, and the transitive modules it brings (`go-shiori/dom`, `gogs/chardet`, `itlightning/dateparse`). The
   converter is already present from ADR 0066.
5. **Reply shape.** `ReaderArticle` carries the address after redirects, the title, byline, site name and Markdown.

## Consequences

- An author can read a summary-only post in full without leaving the app. The shell offers it where a subscription is set
  to readable.
- The copy depends on the page's markup. A page the readability library does not understand comes back `notFound`, and the
  shell should offer the page itself in that case.
- The core adds two dependencies. They are the readability parser and its transitive modules; no network service is involved.

## Not in this slice

- **Hacker News discussion**: the item and comment threads that pressroom's `clip` package also reads (`hn.go`, `hn_thread.go`).
  Those come with the Hacker News reader.
- **Saving a clip to a site.** pressroom's clip package also saves pages as entries; that is the library's, and a later slice.
- **Storing copies on the device** for offline reading.

## Verification

- `go test ./clip`: a page is fetched with its content type and redirects; an HTML page with a Latin-1 charset is decoded; the
  article is extracted to Markdown with its title and byline; a page with no article is `ErrNoContent`.
- `go test ./bridge -run ReaderReadArticle`: an article page returns its Markdown, title and final address; a JSON page is
  `invalid`; a non-web address is refused.
