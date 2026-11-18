# 0022: Saved items and quoting

- Status: accepted (2026-11-18)

## Context

The reader (docs/plan.md §10) is mostly about quick references: the user reads Hacker News and other sites, spots an article worth writing about, then forgets it. What they need first is to save a link in one step and later put it in a post or note, as a link or as a quote of a passage. Feeds come later, as another way to save. Design: `docs/superpowers/specs/2026-11-18-saved-items-design.md`.

## Decision

- **A library repository per device setting.** `library.json` in the data dir names `{repoURL, branch, accountID}`; the clone is a bare `gitsync` clone under `<dataDir>/library`, like a site's. The user picks an existing repository whose branch has at least one commit; the app doesn't create repositories yet.
- **Layout.** `saved/<id>/item.yml` (url, title, site, discussion, note, saved, copy, copyError, highlights) and `saved/<id>/copy.md`. `<id>` is `YYYYMMDD-<slug>-<4 hex>`. Writes are `CommitToMain` after a fetch; item.yml is the app's own file and is written whole.
- **Saved copies are extracted in core** (`core/clip`), pure Go: `codeberg.org/readeck/go-readability/v2` finds the main content, `github.com/JohannesKaufmann/html-to-markdown/v2` turns it into Markdown. Fetches have a 20 s timeout, a 5 MiB cap and accept HTML only. A failed fetch or extraction never fails a save: the item gets `copy: none` with the reason, and the user can paste the text or refetch.
- **Hacker News.** An item link (`news.ycombinator.com/item?id=N`) is resolved through the official read-only API; the item keeps the article as `url` and the thread as `discussion`. Ask HN items (no article) keep the thread as `url`. HN has no write API; nothing is posted there.
- **Saving the same URL again** updates the existing item (new note, added highlights) instead of making a second one.
- **Editor inserts are plain Markdown**: a link `[title](url)` (or the discussion) and a quote as one blockquote ending in `> — [title](url)`. How they look is up to the site's CSS. `ui/editor` gets saved items through a `ReferenceSource` prop and stays bridge-free.
- **UI.** A Library screen (account-wide; set up, save a link, highlights, paste/refetch/delete) and a Reference button (`Mod-Shift-k`) in the body editor of entries and single files.

## Consequences

- Pages rendered with JavaScript or behind paywalls save without a copy; a webview-based extractor (Readability.js) can be added later for those only.
- No feeds, read state, replies or atproto records yet; they build on the same library repository.
- The library screen still lives inside the site layout; the UI redesign gives account-wide screens their own place (docs/design/ui-brief.md).
