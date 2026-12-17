# 0070: Hacker News threads in the Reader

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0042 (the Reader: read-only; voting and replying stay on the site), ADR 0066 (items keep a `comments` address),
  ADR 0069 (readable copies, which share the page fetch limits). In pressroom: `core/clip/hn_thread.go`, `hn.go`
  (`HNItemID`, `HNDiscussion`), `core/api/reader_hn.go` (`GetHNThread`).

## Context

A feed item from Hacker News links to the article and to its discussion. The Reader shows the discussion in its own style,
so the author reads the comments without leaving the app. Pressroom reads a whole thread in one request from Algolia's
Hacker News API, which returns the story and its comment tree together. Voting and replying stay on news.ycombinator.com.

## Decision

1. **A thread is read from Algolia** (`https://hn.algolia.com/api/v1/items/{id}`), one request, with the same 20-second timeout
   and a 32 MiB cap on the response. Nothing is stored; a thread is read when asked.
2. **An item is named by its page address or by its id.** `https://news.ycombinator.com/item?id=N` (on either host spelling,
   http or https) and a bare positive number are accepted. Anything else is `invalid`. A feed item's `comments` address is
   what the shell passes.
3. **The thread is bounded:** at most 1,500 comments, at most 12 levels deep. Past either limit the rest are counted and the
   thread says `trimmed`, so a huge discussion stays a bounded reply.
4. **Text is Markdown, never HTML.** A story's text and each comment's text are converted from HN's HTML to Markdown with
   the converter the Reader already uses (ADR 0066). Markup and scripts do not survive the conversion. Pressroom keeps HN's
   HTML and leaves it to the shell; the rule in ADR 0042 is that third-party HTML is not rendered, so the core converts it.
5. **Comments come as a flat list in reading order,** each with its `depth` (1 for a comment on the story). The shell indents
   by depth. A recursive comment type would not cross the bridge, and a flat list is what a thread view needs. A removed
   comment (deleted or flagged) is kept when it has replies, and marked `removed`.
6. **Counts.** `commentCount` is every comment HN counts, including those trimmed. `points` is the story's score.

## Consequences

- An author can open an HN discussion from a feed item and read it without leaving the app.
- A thread needs the network every time it is read. Nothing is cached, so an offline device gets an error, not a stale thread.
- A conversion failure on one comment leaves that comment's text empty rather than failing the whole thread.

## Not in this slice

- **Replying and voting.** Those stay on the site, as ADR 0042 decides.
- **Resolving a story's article link for clipping** (pressroom's `ResolveHN`, which uses HN's official API). That belongs to the
  clipping slice.
- **The front page and story lists.** Feeds already bring HN's stories in; a separate list is not needed for the Reader.

## Verification

- `go test ./clip -run "HNItemID|HNThreadOf|HTMLToMarkdown"`: item addresses on both host spellings and their refusals; a
  thread read from a local server, with its replies and counts; HTML converted to Markdown with scripts removed.
- `go test ./bridge -run "HNThread|ReaderHNThread"`: a thread flattens in reading order with the right depths; text is Markdown;
  a removed comment is marked; non-item input is `invalid`.
