# 0041: Links, backlinks and broken links

- Status: accepted (tested with an in-memory site covering every status)
- Date: 2026-12-17
- Related: pressroom ADR 0061 (`links.go`, `links_extract.go`, `links_address.go`, `links_entry.go`),
  ADR 0039 (moves and restores, which can break links), ADR 0042 (external checks)

## Context

An entry's links matter in two directions: what it links to, and what links to it (backlinks). After a move or a
rename, links that point at the old address break, and the author needs to find them. Pressroom's editor shows both
directions, and lists the broken internal links. It also checks external links (ADR 0042).

## Decision

1. **`links.Scan(snap)` indexes the publish branch.** It reads every entry of every collection, and skips draft-only
   entries. A draft's links are judged once published, as in pressroom. The index is built once per snapshot and then
   read; it does not change under the caller.
2. **Links are found as pressroom finds them:** Markdown links and autolinks, HTML anchors, bare URLs and reference
   definitions. Images are not links, as in pressroom. Code (fenced, indented and inline) and HTML comments are not
   scanned. Links with template syntax (`{{`, `{%`) and non-web schemes (`mailto:`, `tel:`, `javascript:`, `data:`) are
   skipped.
3. **An internal link is judged against the site:**
   - the entry's own fragment (`#x`) is checked against its headings, its `{#id}`s and its HTML ids (GitHub-style
     slugs, repeats numbered), giving `anchor` when the heading is missing;
   - an address is matched to an entry's addresses, which come from the collection's `url` rule and the entry's
     `url`, `slug` and `aliases` (the rule's `{year}`, `{month}`, `{day}` filled from the entry's date);
   - a file that exists, relative to the entry's folder or under the root, `static/` or `public/`, is ok, and a missing
     one is `broken` ("File not found");
   - a page bundle's file is ok; a feed, sitemap, robots file or pagination page is ok, since the build makes them;
   - an address under a collection's page that matches no entry is `broken` ("Entry not found"), unless some entry in
     that section has no address that could be worked out, in which case it is `unknown`.
   Anything else is `unknown`, which says so rather than guessing.
4. **Backlinks** (`Index.Incoming`) are the links in other entries whose target is the entry, by entry path then line.
   A link with a fragment counts, and a link with a bad anchor counts too: it still reaches the entry.
5. **`Index.Broken`** lists the internal links that are `broken` or `anchor`, in entry order, for the author to fix.

## Consequences

- The index reads every entry and every file it checks. On a blob-free clone that fetches every entry's file once per
  scan; the clone-size measurement (ADR 0004) covers this.
- The resolver's answers are only as good as the collection rules. A collection without a URL rule leaves its links
  `unknown` unless a name match shows which collection they point into.

## Not included

- **Zola's own rules** (`@/` paths resolve as Zola does, but Zola's heading slugs, which collapse dashes, are not
  applied). Zola sites get GitHub-style slugs.
- **The section's partial address rules beyond the one used here**, and the collection-specific rules Hugo and Astro
  have that pressroom's adapters detect. Those links come out `unknown`.
- **Caching** of results across scans. Pressroom keeps link results on the device; the core keeps none (ADR 0042).

## Verification

`go test ./links -run 'Outgoing|Incoming|Broken|Addresses'`: an entry's links are judged (ok, broken for a missing entry
and a missing file, anchor for a missing heading, the existing heading ok, external left for the check, the link in a
code block ignored, and line numbers from the file); backlinks find the two good links and the bad-anchor link to an
entry, and the entry's own link back; the broken list has the three broken links in order; the address rule gives both
the slug and the dated file name.
