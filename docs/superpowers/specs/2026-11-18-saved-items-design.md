# Saved items and quoting (design)

- Date: 2026-11-18
- Milestone: M6 (first slice of the reader, docs/plan.md §10)
- Branch: `m6/saved-items`

## Intent

The user reads Hacker News (and other sites), spots an article worth writing about, and forgets it. The point of the reader is quick references: save something in one step, then pull it into a post or note later. Saving and quoting come first; feeds (HN included) come later as one more way to save.

## Goals

- Save a URL in one step, with an optional note ("why this caught my eye").
- Hacker News aware: saving an HN item (`news.ycombinator.com/item?id=N`) or an article that came from HN keeps **both** links, the article and the discussion.
- Keep a **saved copy** of the article's readable text by default, so a passage can be quoted weeks later even if the page changes or goes away.
- Highlights: passages picked at save time, or added later from the saved copy.
- Two inserts in the Markdown editor:
  1. **Link:** `[Title](url)` (article URL by default, discussion URL on request).
  2. **Quote:** select text from the saved copy (or pick a highlight) and insert
     ```md
     > selected passage
     >
     > — [Title](url)
     ```
- Saved items sync across devices through git, in a repository the user picks (the "library").

## Non-goals (this slice)

- Feed subscriptions, timeline, OPML, read state, HN as a feed source.
- Replies, likes, bookmarks as posts; atproto records.
- Browser extension or OS share sheet (desktop has a "Save link" box; share targets come with mobile).
- How quotes or links look on the website: that's the site's CSS. The app emits plain Markdown only; no shortcodes.
- Creating the library repository from the app (pick an existing one for now; GitHub repo creation needs permissions the app doesn't ask for).

## Anti-goals

- Never blocking a save on extraction: if fetching or extracting fails, the item is saved with the link alone, and the user can paste the text in.
- No raw HTML in git; no repo bloat.
- No scraping HN with the user's login; HN has no write API and we don't fake one.

## Constraints

- Extraction and fetching live in `core/`, pure Go, cgo-free (AGENTS.md rule 1); `tools/gomobile-smoke` must keep building.
- No network in unit tests: fetching goes through an injected `*http.Client`, tests use `httptest` servers or a fake round tripper.
- Library repo writes are commits on the publish branch through `gitsync` (`CommitToMain`), no drafts, fetch-and-compare before push (rule 4).
- Dependencies pinned, licence checked (rule 9). Ask before adding anything large.
- API change: `core/api` → `pnpm bindings` → `ui/bridge` + `desktop/frontend/src/bridge/wails.ts` in the same change (rule 8).
- The UI stays functional only (the redesign comes later, docs/design/ui-brief.md).
- No backward compatibility or migrations are needed (no user data yet).

## Approaches (picked: A)

- **A. Extract in core with a pure-Go readability library, store Markdown.** Mobile-safe, small, diffable, easy to test offline. Fails on sites that render with JavaScript, which falls back to link only or pasted text. **Picked by the user.**
- B. Extract in the shell through the webview with Readability.js. Handles JS sites, but it's OS/shell code written twice and harder to test. Can be added later just for sites where A fails.
- C. Store raw HTML, extract when quoting. Lossless, but bloats the repo and makes noisy diffs.

## Design

### Library repository

- One library per device configuration: `{repoURL, branch, accountID}` saved in `library.json` in the data dir (same pattern as `sites.json`), cloned bare under `<dataDir>/library/` with `gitsync` (no Root, blob limit as for sites).
- Layout on the branch:
  ```
  saved/<id>/item.yml     # metadata + highlights
  saved/<id>/copy.md      # saved copy (absent if none)
  ```
  `<id>` = `YYYYMMDD-<slug-of-title>-<4 hex>`, so folders sort by date and stay readable.
- `item.yml`:
  ```yaml
  url: https://example.com/article
  title: The article title
  site: example.com
  discussion: https://news.ycombinator.com/item?id=123   # optional
  note: why this caught my eye                          # optional
  saved: 2026-11-18T10:00:00Z
  copy: fetched | pasted | none
  copyError: "fetch: 403"                               # optional, when copy is none
  highlights:
    - text: a passage
      added: 2026-11-18T10:00:00Z
  ```

### Core packages

- `core/clip` (new): `Fetch(ctx, httpc, url) (Page, error)` with a timeout, size cap (5 MiB), HTML-only check and a generic User-Agent; `Extract(html, url) (Article{Title, Byline, Markdown}, error)` via a readability library + an HTML-to-Markdown converter; `HN` helpers: parse an item URL, resolve item → `{title, url}` via the official read-only Firebase API (`hacker-news.firebaseio.com/v0/item/<id>.json`), for Ask HN (no article URL) the discussion is the URL.
- `core/api` methods (account-level, not per site):
  - `GetLibrary() (LibraryStatus, error)` and `SetLibrary(ctx, repoURL, branch, accountID)`, `RemoveLibrary()`.
  - `SaveItem(ctx, SaveItemInput{URL, Note, Highlights []string}) (SavedItem, error)`: resolves HN, fetches and extracts (failures recorded, not returned), commits.
  - `ListSaved() ([]SavedItemSummary, error)` (newest first), `GetSaved(id) (SavedItem, error)` (with copy text).
  - `UpdateSaved(ctx, id, SavedItemEdit{Note, Highlights, CopyText})` (paste a copy, edit note or highlights), `RefetchCopy(ctx, id)`, `DeleteSaved(ctx, id)`.
  - `SyncLibrary(ctx)`.
- Saving the YAML: written whole by core (it's the app's own file, not a user file; rule 5 is about site files).

### UI

- `ui/app`: a **Library** screen, account-level (next to sites in the sidebar): a "Save link" box (URL + note), the list of saved items, and an item view showing the copy with "add highlight from selection", paste-copy, refetch and delete. Library setup (pick repo from the account's repositories, the same picker as Add site) when none is set.
- `ui/editor`: a "Reference" action (toolbar button + `Mod-Shift-k`) opening a picker over saved items (search by title/site/note). Choosing an item offers **Insert link** (article or discussion) or **Quote**, which shows the copy and highlights; selected text + attribution is inserted at the cursor. The editor gets items through a prop callback (`references`), so `ui/editor` stays bridge-free; `ui/app` wires it to the bridge.
- `fakeBridge` gets the new methods so vitest screens run offline.

### Left to the builder

- Choice of readability and HTML-to-Markdown libraries (pure Go, permissive licence, pinned; check maintained forks, e.g. `go-shiori/go-readability` vs its successors). Ask the user if either pulls in something large.
- Exact Markdown escaping of quoted text (line breaks, `>` inside text, links in the passage).
- Slug rules for item IDs (reuse the entry slug helper if one fits).
- Whether an ADR is needed: yes, add `docs/adr/0022-saved-items.md` summarising this design at the end.
