# Saved Items and Quoting Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Save links (HN-aware) with a saved copy and highlights to a git-backed library repo, and insert them into the Markdown editor as a link or a quote.

**Architecture:** New pure-Go `core/clip` (fetch, readability extraction to Markdown, HN resolution). `core/api` gains an account-level library: one bare `gitsync` clone configured in `library.json`, items as `saved/<id>/item.yml` + `copy.md`, written with `CommitToMain`. UI: a Library screen in `ui/app` and a reference picker in `ui/editor` fed through a prop.

**Tech Stack:** Go 1.26, go-git v6 via `core/gitsync`, a pure-Go readability lib + HTML-to-Markdown lib (chosen in Task 1), React + CodeMirror 6, vitest.

**Spec:** `docs/superpowers/specs/2026-11-18-saved-items-design.md`

## Global Constraints

- `core/` stays cgo-free and OS-free; `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` must pass after every Go task.
- No network in unit tests: `httptest.Server` or a fake `http.RoundTripper`; library repo tests use `core/internal/testgit`.
- Dependencies pinned in `core/go.mod`; licence MIT/BSD/Apache-2.0/MPL-2.0 only; ask the user before adding anything large (more than ~3 new transitive modules).
- Library writes: `gitsync.Repo.CommitToMain` after `Fetch`; never push without fetching first.
- API change → `pnpm bindings` → `ui/bridge/src/index.ts` + `desktop/frontend/src/bridge/wails.ts` + `ui/app/src/fakeBridge.ts` in the same commit.
- `ui/*` never imports Wails; `ui/editor` never imports `@pressroom/bridge`.
- No default exports in `ui/*`; TS strict.
- Errors wrapped with `%w`; table-driven tests; no global state.
- Codename: identifiers only, no new "pressroom" in user-facing strings.
- Commit bodies end with "M6". Branch: `m6/saved-items`.
- Extraction failure never fails a save: item saved with `copy: none` and `copyError`.
- Fetch limits: 20 s timeout, 5 MiB body cap, `text/html` or `application/xhtml+xml` only, generic User-Agent `Mozilla/5.0 (compatible; reader)`.

## Review Focus

- Pages declaring a non-UTF-8 charset (e.g. `windows-1252`) should extract readable text, not mojibake → test in Task 1.
- An HN "Ask HN" item has no article URL: the discussion URL becomes `url`, `discussion` stays empty → test in Task 2.
- Saving a URL that's already saved should not create a duplicate: return the existing item, append any new highlights and note → test in Task 4.
- Quoted text with blank lines, a leading `>` or `#`, or trailing spaces must stay one blockquote and not turn into headings → test in Task 6.
- Calling any library method before `SetLibrary` returns `ErrNoLibrary`, and the UI shows the setup screen instead of an error → tests in Tasks 3 and 7.

---

### Task 1: `core/clip` fetch and extract

**Files:**
- Create: `core/clip/fetch.go`, `core/clip/extract.go`, `core/clip/clip_test.go`, `core/clip/testdata/article.html`, `core/clip/testdata/latin1.html`
- Modify: `core/go.mod`, `core/go.sum`

**Interfaces:**
- Produces:
  - `type Page struct { URL string /* final, after redirects */; HTML []byte; ContentType string }`
  - `func Fetch(ctx context.Context, c *http.Client, rawURL string) (Page, error)`; errors: `ErrNotHTML`, `ErrTooLarge`, `*StatusError{Code int}`
  - `type Article struct { Title, Byline, Site, Markdown string }`
  - `func Extract(p Page) (Article, error)`; `ErrNoContent` when nothing readable

- [ ] **Step 1: Pick libraries.** Evaluate `github.com/go-shiori/go-readability` (and any maintained successor) and `github.com/JohannesKaufmann/html-to-markdown/v2`. Record licence, version, transitive module count in the commit body. If either is not pure Go or adds more than ~3 new modules, stop and ask the user.
- [ ] **Step 2: Write failing tests** in `clip_test.go`, table-driven against an `httptest.Server`:
  - `TestFetch`: 200 HTML → `Page.URL` is the final URL after a 302; `image/png` → `ErrNotHTML`; 6 MiB body → `ErrTooLarge`; 403 → `*StatusError{403}`; request carries `User-Agent: Mozilla/5.0 (compatible; reader)`.
  - `TestExtract`: `testdata/article.html` → `Title == "Fixture Article"`, Markdown contains `## Second heading` and `[a link](https://example.com/x)`, has no `<nav>` text "Site menu"; `latin1.html` (charset windows-1252, contains `café`) → Markdown contains `café`; an empty `<body>` → `ErrNoContent`.
- [ ] **Step 3: Run** `go test ./core/clip/` → FAIL (undefined).
- [ ] **Step 4: Implement.** `Fetch` uses `io.LimitReader(limit+1)`; charset decoding via `golang.org/x/net/html/charset` (already an indirect dep) before extraction; `Site` = host without `www.`.
- [ ] **Step 5: Run** `go test ./core/clip/ && CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → PASS.
- [ ] **Step 6: Commit** `Add core/clip: fetch and extract articles`.

### Task 2: Hacker News resolution

**Files:**
- Create: `core/clip/hn.go`, `core/clip/hn_test.go`

**Interfaces:**
- Produces:
  - `func HNItemID(rawURL string) (int, bool)`: matches `news.ycombinator.com/item?id=N` (http/https, optional `www.`)
  - `type HNItem struct { Title, URL, Discussion string }`
  - `func ResolveHN(ctx context.Context, c *http.Client, base string, id int) (HNItem, error)`: `base` defaults to `https://hacker-news.firebaseio.com/v0` when `""`; GETs `<base>/item/<id>.json`

- [ ] **Step 1: Failing tests:** `TestHNItemID` table (`https://news.ycombinator.com/item?id=42` → 42,true; `…/item?id=abc` → false; `https://example.com/item?id=1` → false). `TestResolveHN` with httptest: story `{"title":"T","url":"https://a.example/p"}` → `URL=="https://a.example/p"`, `Discussion=="https://news.ycombinator.com/item?id=42"`; Ask HN `{"title":"Ask HN: X"}` (no url) → `URL=="https://news.ycombinator.com/item?id=42"`, `Discussion==""`; 404 → error.
- [ ] **Step 2: Run** `go test ./core/clip/ -run HN` → FAIL.
- [ ] **Step 3: Implement** in `hn.go`.
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `Resolve Hacker News items in core/clip`.

### Task 3: Library configuration

**Files:**
- Create: `core/api/library.go`, `core/api/library_test.go`
- Modify: `core/api/api.go` (load `library.json` in `New`, add `library *libraryState` field guarded by `mu`), `core/api/api_types.go`

**Interfaces:**
- Consumes: `gitsync.Clone/Open`, `s.credentials(accountID)`, `s.checkAccountURL`, `parseRepoURL`, same atomic write as `saveSites` in `core/api/sites.go`.
- Produces:
  - `var ErrNoLibrary = errors.New("no library set up")`
  - `type LibraryStatus struct { Set bool; RepoURL, Branch, AccountID string; LastSync time.Time }`
  - `func (s *Service) GetLibrary() (LibraryStatus, error)`
  - `func (s *Service) SetLibrary(ctx context.Context, repoURL, branch, accountID string) (LibraryStatus, error)`: clones bare to `<dataDir>/library`, replacing any previous one; rejects credentials in URL (`ErrCredentialsInURL`)
  - `func (s *Service) RemoveLibrary() error`
  - `func (s *Service) SyncLibrary(ctx context.Context) (LibraryStatus, error)`
  - internal: `func (s *Service) openLibrary() (*gitsync.Repo, error)` → `ErrNoLibrary` when unset
  - gitsync options: `DraftPrefix: draftPrefix`, `BlobLimit: blobLimit`, `Root: ""`

- [ ] **Step 1: Failing tests** (testgit server): `TestLibraryUnset` (GetLibrary → `Set==false`; SyncLibrary → `errors.Is(err, ErrNoLibrary)`); `TestSetLibrary` (Set → `library.json` written, a new `Service` on the same dataDir reports `Set==true` with the same RepoURL); `TestSetLibraryCredentials` (`https://u:p@host/r.git` → `ErrCredentialsInURL`); `TestRemoveLibrary` (folder and json gone).
- [ ] **Step 2: Run** `go test ./core/api/ -run Library` → FAIL.
- [ ] **Step 3: Implement.**
- [ ] **Step 4: Run** → PASS; `go vet ./core/...`.
- [ ] **Step 5: Commit** `Add the library repository setting`.

### Task 4: Saved items

**Files:**
- Create: `core/api/saved.go`, `core/api/saved_test.go`
- Modify: `core/api/api.go` (Options gains `HNBase string` for tests), `core/api/api_types.go`

**Interfaces:**
- Consumes: Task 1 `clip.Fetch/Extract`, Task 2 `clip.HNItemID/ResolveHN`, Task 3 `openLibrary`, `s.httpc`, `s.now`.
- Produces:
  - `type Highlight struct { Text string; Added time.Time }`
  - `type SavedItemSummary struct { ID, URL, Title, Site, Discussion, Note string; Saved time.Time; Copy string /* "fetched"|"pasted"|"none" */; Highlights int }`
  - `type SavedItem struct { SavedItemSummary; CopyError string; CopyText string; HighlightList []Highlight }`
  - `type SaveItemInput struct { URL, Note string; Highlights []string }`
  - `type SavedItemEdit struct { Note *string; Highlights *[]Highlight; CopyText *string }` (nil = unchanged; CopyText set → `copy: pasted`, `""` → `none`)
  - `func (s *Service) SaveItem(ctx, in SaveItemInput) (SavedItem, error)`
  - `func (s *Service) ListSaved() ([]SavedItemSummary, error)` (newest `Saved` first)
  - `func (s *Service) GetSaved(id string) (SavedItem, error)` (`ErrNotFound`)
  - `func (s *Service) UpdateSaved(ctx, id string, e SavedItemEdit) (SavedItem, error)`
  - `func (s *Service) RefetchCopy(ctx, id string) (SavedItem, error)`
  - `func (s *Service) DeleteSaved(ctx, id string) error`
  - Files: `saved/<id>/item.yml` (keys exactly as in the spec: `url, title, site, discussion, note, saved, copy, copyError, highlights[{text, added}]`), `saved/<id>/copy.md`. ID `YYYYMMDD-<slug>-<4 hex>`, slug max 48 chars, ASCII lowercase, `-` separated; empty title → `item`.
  - Commit messages: `Save <title>`, `Update <title>`, `Delete <title>`.

- [ ] **Step 1: Failing tests** with a testgit library + httptest article server + httptest HN server:
  - `TestSaveItemFetched`: saved item has `Copy=="fetched"`, `CopyText` contains fixture text, `item.yml` and `copy.md` exist on the remote branch.
  - `TestSaveItemHN`: input `https://news.ycombinator.com/item?id=42` → `URL` = article URL, `Discussion` = HN URL, title from HN.
  - `TestSaveItemFetchFails`: article server 403 → no error, `Copy=="none"`, `CopyError` contains `403`, no `copy.md`.
  - `TestSaveItemDuplicate`: same URL twice with a new highlight → one item, 2 highlights, `ListSaved` length 1.
  - `TestUpdateSavedPaste`: `CopyText:"pasted text"` → `Copy=="pasted"`, `copy.md` == `pasted text`.
  - `TestDeleteSaved`, `TestListSavedOrder`, `TestSavedNoLibrary` (`ErrNoLibrary`).
  - `TestSaveItemRemoteMoved`: another clone commits a different item first → save succeeds (CommitToMain replays), both items listed.
- [ ] **Step 2: Run** `go test ./core/api/ -run Saved` → FAIL.
- [ ] **Step 3: Implement.** Fetch library before each write; duplicate lookup by exact `url` (after HN resolution).
- [ ] **Step 4: Run** `go test ./core/... && go vet ./core/... && CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` → PASS.
- [ ] **Step 5: Commit** `Save, list and quote-ready items in the library`.

### Task 5: Bindings and bridge

**Files:**
- Modify: `desktop/frontend/bindings/**` (generated), `ui/bridge/src/index.ts`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/src/fakeBridge.ts`, `ui/app/src/fakeBridge.test.ts`

**Interfaces:**
- Produces on `Bridge`: `getLibrary(): Promise<LibraryStatus>`, `setLibrary(repoURL, branch, accountID)`, `removeLibrary()`, `syncLibrary()`, `saveItem(input: SaveItemInput): Promise<SavedItem>`, `listSaved(): Promise<SavedItemSummary[]>`, `getSaved(id)`, `updateSaved(id, edit: SavedItemEdit)`, `refetchCopy(id)`, `deleteSaved(id)`. TS types mirror Task 4 field names in camelCase as the existing bridge does. `isNoLibrary(err): boolean` helper like `conflictOf`.

- [ ] **Step 1:** `pnpm bindings`.
- [ ] **Step 2: Failing test** in `fakeBridge.test.ts`: fake starts with no library (`listSaved` rejects, `isNoLibrary` true); after `setLibrary`, `saveItem` then `listSaved` returns it; saving same URL twice yields one item.
- [ ] **Step 3: Implement** bridge types, wails adapter, fake.
- [ ] **Step 4: Run** `pnpm test` → PASS.
- [ ] **Step 5: Commit** `Expose saved items to the UI`.

### Task 6: Editor reference picker

**Files:**
- Create: `ui/editor/src/references.ts`, `ui/editor/src/references.test.ts`, `ui/editor/src/ReferencePicker.tsx`, `ui/editor/src/ReferencePicker.test.tsx`
- Modify: `ui/editor/src/MarkdownEditor.tsx`, `ui/editor/src/index.tsx`

**Interfaces:**
- Produces:
  - `export interface Reference { id: string; title: string; url: string; discussion?: string; site: string; note?: string }`
  - `export interface ReferenceSource { list(): Promise<Reference[]>; copy(id: string): Promise<{ text: string; highlights: string[] }> }`
  - `export function formatLink(r: Reference, useDiscussion: boolean): string` → `[title](url)`; `]` in title escaped as `\]`
  - `export function formatQuote(text: string, r: Reference): string`
  - `MarkdownEditorProps.references?: ReferenceSource`: when set, a toolbar button "Reference" and keymap `Mod-Shift-k` open `ReferencePicker`; inserts at the cursor via a CodeMirror transaction.

- [ ] **Step 1: Failing tests** `references.test.ts`:
  - `formatLink({title:"A [b]", url:"https://x"}, false)` === `"[A \\[b\\]](https://x)"`; with `discussion` and `true` → discussion URL.
  - `formatQuote("one\n\ntwo", r)` === `"> one\n>\n> two\n>\n> — [T](https://x)\n"`.
  - `formatQuote("# not a heading", r)` starts with `"> \\# not a heading"`; `formatQuote("> nested", r)` starts with `"> \\> nested"`; trailing spaces on lines are trimmed.
- [ ] **Step 2: Failing tests** `ReferencePicker.test.tsx`: lists items from a fake source, filters by typed text across title/site/note; "Insert link" calls `onInsert(formatLink(...))`; "Quote" shows copy text and highlights, choosing a highlight calls `onInsert(formatQuote(highlight, r))`; selecting text in the copy and pressing "Quote selection" uses the selection; an item with empty copy shows "No saved copy" and still offers the link.
- [ ] **Step 3: Run** `pnpm test:ui` → FAIL.
- [ ] **Step 4: Implement.**
- [ ] **Step 5: Run** `pnpm test:ui` → PASS.
- [ ] **Step 6: Commit** `Add link and quote references to the editor`.

### Task 7: Library screen and wiring

**Files:**
- Create: `ui/app/src/library/LibraryScreen.tsx`, `ui/app/src/library/LibrarySetup.tsx`, `ui/app/src/library/SavedItemView.tsx`, `ui/app/src/library/Library.test.tsx`
- Modify: `ui/app/src/nav.ts`, `ui/app/src/Sidebar.tsx`, `ui/app/src/App.tsx`, `ui/app/src/EntryScreen.tsx`, `ui/app/src/FileScreen.tsx`

**Interfaces:**
- Consumes: Task 5 bridge methods; Task 6 `ReferenceSource`; the repository picker used by `onboarding/AddSite.tsx` (extract a shared component if it isn't one already).
- Produces: route `{ screen: "library" }` and `{ screen: "library", item: id }` in `nav.ts`; sidebar entry "Library" above the sites list.

- [ ] **Step 1: Failing tests** `Library.test.tsx` against `fakeBridge`:
  - No library → setup shown (account + repository + branch, default `main`); after submitting, the list shows.
  - "Save link" with URL + note → item appears at the top; while saving, the button is disabled.
  - Item view: copy text shown; selecting text and "Add highlight" adds it; "Paste copy" replaces copy; "Refetch" and "Delete" (with confirm) work; `copy: none` shows `copyError`.
  - EntryScreen passes a `references` source: pressing the Reference button lists saved items; with no library it says "Set up a library to reference saved items" with a link to Library.
- [ ] **Step 2: Run** `pnpm test:ui` → FAIL.
- [ ] **Step 3: Implement.** Functional UI only, existing `app.css` tokens.
- [ ] **Step 4: Run** `pnpm test` and `cd desktop/frontend && pnpm exec tsc --noEmit && pnpm exec vite build` → PASS.
- [ ] **Step 5: Commit** `Add the Library screen and references in entries`.

### Task 8: Docs, verification, review, handoff

**Files:**
- Create: `docs/adr/0022-saved-items.md`, `.handoff/014-2026-11-18-saved-items.md` (not committed)
- Modify: `AGENTS.md` §7 (one sentence: saved items + quoting done, ADR 0022), `docs/plan.md` §10 (mark the reader's first slice done)

- [ ] **Step 1:** Write ADR 0022 in the existing ADR format: context, decision (approach A, library repo layout, HN handling, plain Markdown inserts), consequences (JS-rendered sites fall back, no repo creation yet).
- [ ] **Step 2: Full verification:** `pnpm test`, `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, frontend `tsc` + `vite build`; all pass.
- [ ] **Step 3: Commit** `Record the saved items decision (ADR 0022)`.
- [ ] **Step 4: Fresh review:** one `feature-dev:code-reviewer` subagent (model opus), read-only, over `git diff main...m6/saved-items`, given the spec, this plan and the Review Focus list.
- [ ] **Step 5:** One fix pass on confirmed findings; re-run Step 2; commit `Address review of saved items`.
- [ ] **Step 6:** Write handoff 014 (done, verified commands + results, not verified by hand: `pnpm dev` run of the Library and picker, real-site extraction quality). Don't merge or push.
