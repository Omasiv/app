# Long-form destinations (dev.to; Hashnode deferred) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Copy a published entry (title, Markdown body, tags, cover) to dev.to, then Hashnode, as a create-only draft with a canonical link to the site.

**Architecture:** One `core/longform` package prepares an `Article` from an entry; a small client per platform sends it; each platform is a `crossDest` in the existing registry (ADR 0058) with its own `.pressroom/<name>.yml`, account type and Open web row. The pending-remember pattern from Micropub prevents double posts.

**Tech Stack:** Go (core, no cgo), React/TS (ui), Wails bindings, vitest, in-process fakes.

**Spec:** `docs/superpowers/specs/2026-11-22-longform-destinations-design.md`

## Global Constraints

- `core/` stays cgo-free and OS-free; no network in unit tests (fakes in `core/internal/`).
- Credentials only in the keychain (`core/secrets`), keys `devto:<id>`, `hashnode:<id>`; never in git, logs or fixtures.
- Frontmatter edits patch only changed lines; golden test for every frontmatter change.
- Reserved frontmatter key `crosspost` is never a destination key; destination keys default `devto`, `hashnode`.
- After any `core/api` change: `pnpm bindings`, then update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts` and the fake bridge in the same change.
- Pin any new dependency (none expected). ADR for the decision (0059). Commits small, body names M6.
- Verify before closing a task: `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, `go test ./core/... ./desktop/...` (background, over 2 min), `pnpm exec vitest run ui`, `pnpm typecheck`, `pnpm exec prettier --check .`, `gofumpt -l core desktop tools`.

## Review Focus

- Body with no images, with only absolute images, and with a `![](../img/a.png)` path: rewritten correctly, never doubled slashes.
- Shortcode-only body (`{{< youtube x >}}`): posts nothing silently; the preview warns.
- Entry with more than four tags, or tags with spaces and punctuation, on dev.to.
- Empty title or empty body: refused with a clear message, nothing posted.
- Response lost after the platform created the article: retry writes only the link.
- Token refused mid-publish: auto post reports `signedout`, publish still succeeds.

---

### Task 0: Confirm the APIs (DONE, see the spec's findings)

**Files:** Modify: `docs/superpowers/specs/2026-11-22-longform-destinations-design.md` (Risks section only).

- [ ] **Step 1:** Read the current dev.to (Forem) and Hashnode API docs. Record in the spec: auth header names, create endpoint/mutation, field names, tag limits and format, draft versus publish flag, whether a repeated `canonical_url` is rejected, rate limits.
- [ ] **Step 2:** Where a fact differs from the spec's design, change the spec and note it in the commit. Commit `Spec: confirm dev.to and Hashnode API details. M6`.

### Task 1: Article preparation

**Files:** Create `core/longform/article.go`, `core/longform/article_test.go`.

**Interfaces:**
- Produces: `type Article struct{ Title, Markdown, CanonicalURL, Cover, Description string; Tags []string; Warnings []string }`; `type Options struct{ SiteURL, EntryURL string }`; `func Prepare(title, body string, tags []string, cover string, o Options) (Article, error)`.

- [ ] **Step 1: Failing tests** `TestPrepareRewritesRelativeLinks` (relative image and link become `SiteURL`-based absolute; absolute left alone; `../img/a.png` resolved against `EntryURL`), `TestPrepareWarnsOnShortcodes` (`{{< x >}}` and `{% x %}` each add one warning, text unchanged), `TestPrepareRefusesEmpty` (empty title or body returns an error), `TestPrepareKeepsCodeBlocks` (links inside fenced code are not rewritten).
- [ ] **Step 2:** `go test ./core/longform` fails (package missing).
- [ ] **Step 3:** Implement `Prepare`; rewriting uses a Markdown-aware scan that skips fenced and inline code; `CanonicalURL = o.EntryURL`.
- [ ] **Step 4:** Tests pass. Commit `longform: prepare an entry as an article. M6`.

### Task 2: dev.to client and fake

**Files:** Create `core/devto/devto.go`, `core/devto/devto_test.go`, `core/internal/fakedevto/fakedevto.go`.

**Interfaces:**
- Consumes: `longform.Article`.
- Produces: `devto.New(key string, hc *http.Client) *Client`; `(*Client).Check(ctx) error` (key valid); `(*Client).Create(ctx, a longform.Article, publish bool) (Created, error)` with `Created{ID int64; URL string}`; `ErrUnauthorized`; `CleanTags([]string) []string` (up to four, letters and digits, lower case).
- `fakedevto.New() *Server` with `Client()`, `Articles()`, `Revoke()`, `DropNextResponse()`, const `Key`.

- [ ] **Step 1: Failing tests** against the fake: check accepts the key and refuses another (`ErrUnauthorized`); create sends title, body, `canonical_url`, cleaned tags, `published` false by default; `CleanTags` table (5 tags to 4, `C#`, spaces); a 401 maps to `ErrUnauthorized`.
- [ ] **Step 2:** Fails (no package). **Step 3:** Implement client and fake per the Task 0 notes. **Step 4:** Pass. Commit `dev.to client and fake. M6`.

### Task 3: Schema `.pressroom/devto.yml`

**Files:** Create `core/schema/devto.go`, `core/schema/devto_test.go`; Modify `schema.go`, `load.go`, `crosskeys.go` (add `Devto`, `DevtoError`, `devto` key).

**Interfaces:** Produces `schema.Devto{URL, Key string; Collections map[string]DevtoCollection}`, `DevtoCollection{Post, URL string; Publish, Tags, Cover bool}`, `ParseDevto`, `MarshalDevto`, `CheckDevto`, `DevtoFile`, `DefaultDevtoKey = "devto"`.

- [ ] **Step 1:** Tests mirroring `micropub_test.go`: parse with defaults, round trip (quote `"off"`), refusals (http site, bad mode, unknown collection, no URL pattern, reserved key, key clash with another destination).
- [ ] **Step 2-4:** Fail, implement (copy the Micropub loader shape), pass. Commit `Schema: .pressroom/devto.yml. M6`.

### Task 4: dev.to API

**Files:** Create `core/api/devto_identity.go`, `devto_site.go`, `devto_post.go`, `devto_test.go`; Modify `api.go`, `api_types.go` (`SiteSummary.DevtoAccount`), `crosspost_dests.go`, `crosspost.go` (registry, `ErrDevtoNoSession`).

**Interfaces:** Produces `ListDevto`, `AddDevto(ctx, key)`, `RemoveDevto`, `Get/Save/DisableDevtoSettings`, `PreviewDevtoArticle(ctx, siteID, ref) (DevtoPreview{Article fields, Warnings []string})`, `PostEntryToDevto(ctx, siteID, ref) (DevtoPost{URL string; ID int64})`, `devtoDest` in `crossDests`.

- [ ] **Step 1: Failing tests** (fake as in `micropub_test.go`): account add checks the key and refuses a wrong one; Auto posts once on publish and a republish posts nothing; Ask mode posts by hand once and a second post returns `ErrDevtoAlreadyPosted`; retry after a lost response writes only the link (server has one article); revoked key gives `signedout` and the publish succeeds; shortcode body shows a warning in the preview; empty body refused with nothing sent; frontmatter golden for the saved `devto: {url, id}`.
- [ ] **Step 2-4:** Fail, implement following `micropub_post.go` (pending `Location` becomes pending URL+ID), pass. Run `pnpm bindings`. Commit `dev.to: accounts, settings, posting. ADR 0059. M6`.

### Task 5: dev.to in the UI

**Files:** Create `ui/bridge/src/types/devto.ts`, `ui/app/src/settings/DevtoIdentities.tsx`, `ui/app/src/content/DevtoPost.tsx`, `ui/app/test/settings/Devto.test.tsx`; Modify `ui/bridge/src/bridge.ts`, `index.ts`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts`, `ui/app/src/settings/OpenWeb.tsx`, `CrossPostPanel.tsx` (article mode: Draft/Publish switch, tags and cover options, article preview with warnings instead of post text), `AccountSettings.tsx`, `content/CrosspostDialog.tsx`, `content/PublishReview.tsx`, `styles/open-web.css`.

- [ ] **Step 1: Failing tests:** add account (key only; refused key shows why); Open web row turns dev.to on with Ask and shows the article preview and a shortcode warning; the post dialog shows title, tags, canonical URL and warnings, then posts.
- [ ] **Step 2-4:** Fail, implement reusing `AccountRowView` and the shared account form design (see Micropub accounts), pass. Run the full UI verification. Commit `dev.to in the UI. M6`.

### Task 6: Hashnode (DEFERRED: needs a Pro publication and unverified API details; see the spec's Task 0 findings)

**Files:** Create `core/hashnode/`, `core/internal/fakehashnode/`, `core/schema/hashnode.go`, `core/api/hashnode_*.go`, UI files as in Tasks 4-5.

**Interfaces:** Same shapes as dev.to, plus `Publication` on the account (list the user's publications at sign-in and store the chosen ID) and tags as slug and name pairs.

- [ ] **Step 1-4:** Repeat Tasks 2-5 for Hashnode with the same test list, plus: sign-in with several publications asks which one; tags become slug and name. Commit per layer (client, schema, API, UI).

### Task 7: Docs and handoff

**Files:** Create `docs/adr/0059-long-form-destinations.md`; Modify `AGENTS.md` (current focus, layout rows for `core/longform`, `core/devto`, `core/hashnode`, fakes); write `.handoff/074-…md` (gitignored).

- [ ] **Step 1:** Write the ADR (decision, create-only and draft-by-default, shortcodes reported not converted, known crash gap and the Task 0 finding on repeated canonical URLs). Update AGENTS.md. Run the full verification list; commit `ADR 0059, docs. M6`. Ask before merging or pushing.
