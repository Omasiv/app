# 0029: Link checking: page addresses, offline internal checks, external checks on request

- Status: accepted (2026-11-19)

## Context

Health (ADR 0028) left out links. An editor wants to know which links in their writing no longer work and to fix them without leaving the app. The site is built by a generator the app does not run, so it cannot know the real address of a page. Design: `docs/superpowers/specs/2026-11-18-links-design.md`.

## Decision

- **Page address rule.** `schema.Collection` gains `URL` (`/posts/{slug}/`; tokens `{slug}`, `{year}`, `{month}`, `{day}`), written to `pressroom.yml` and edited in Settings > Collections as "Page address". When it is empty, `Load` guesses `/<section>/{slug}/` from a folder `content/<section>` (`URLGuess`, shown as "guessed", never written). Any other folder has no rule.
- **Internal links resolve from paths, offline.** A link resolves, in order, to a file (relative to the entry's folder, or under the root, `static/`, `public/`), to an entry address (rule, front matter `slug`, `url`, `aliases`; `index.html` and `.html`, query and `%xx` tolerated), or to a section page. No hit is `broken` only when the address is under a collection that has a rule or looks like a file; otherwise it is `unknown`.
- **"Can't check" instead of guessing.** A collection with no rule is named in `LinkReport.Unchecked`; links into it are `unknown`, never `broken`. Template links (`{{ … }}`, `{% … %}`) are not indexed. Links in code fences, indented code, inline code (single or double backticks) and HTML comments are not indexed; neither are footnote definitions. Images are the Media check's.
- **Anchors** come from the target entry's headings (GitHub/Goldmark slugs, Zola's with dash runs collapsed on a Zola site; ATX and setext headings; repeats `-1`; `{#id}`; `id="…"`); a missing one is `anchor` and the link carries its `Target` entry so the screen can list that entry's headings.
- **External links only on request.** `StartExternalCheck` (the "Check external links" button) and `WaybackCopy` are the only network use. HEAD, GET when HEAD gets 405, 403, 501, 404 or 410 (the GET decides); 8 in flight and 1 per host; 10 s timeout; 5 redirects; user agent `pressroom-link-check`; no cookies or credentials; loopback, private and link-local addresses skipped. 2xx `ok`; 301/308 then 2xx `moved`; 302/303/307 followed; 404/410 `broken`; 401, 403, 429, 999 and other 4xx `unknown` ("Can't tell"); 5xx, timeouts, DNS errors and loops `unreachable`. A pass checks URLs with no result or one older than 7 days, and skips ignored ones. It is one run per site, cancellable, and keeps what finished.
- **Device-local cache and ignores** in `<dataDir>/linkcache/<siteID>.json` (results per URL, ignored URLs). Not synced. A damaged file reads as empty.
- **`unchecked` is counted, not listed.** External links never checked are `UncheckedExternal` in the report; `Links` lists only links that are not `ok`, at most 500 per status (`Truncated` says when it was cut).
- **Fixes edit a draft by exact position.** `FixLink` replaces one link at `BodyLine`/`Col` in the draft's body (or the published body when there is no draft), saving through `SaveDraft`, so other bytes stay identical (hard rule 5). If the line no longer holds the old text it is a stale `ErrConflict`. "Point to…" writes the target entry's first address (keeping the `#fragment`); "Update to" writes the moved address; "Use Wayback copy" writes archive.org's closest snapshot.
- `CheckLinks` reads the publish branch, so a fixed link is still listed until its draft is published; the screen marks it "Fixed in a draft".
- Health gets a "Links" tab (first), a "Broken links" tile and the check button; nothing new in the sidebar or palette.

## Left out

The sitemap as a source of truth (checking internal links against the live site), jump-to-line in the editor, reference-style `[text][id]` links (their `[id]: url` definitions are indexed), links in front matter fields, and Validation (its own project).

## Consequences

- A collection without a page address is not checked; the screen says so and links to the setting.
- A site whose generator rewrites addresses in ways the rule cannot express can show false "Entry not found"; fixing the rule fixes the report.
- Ignores and results do not follow the user to another device.
- "Use Wayback copy" tells archive.org which URL the editor is looking up.
- A link written as a shortcode or template is never checked.
