# Cross-post redesign, phase 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Give cross-posting one model (rules Never / Ask me / Always, one status per destination per entry), an entry panel with one next action, a publish dialog that shows what will be sent, and one destination list with a detail pane in settings.

**Architecture:** A shared `ui/app/src/crosspost/` module holds the words, the status function and a descriptor table; the entry panel, publish rows and settings list read from it. Three small core additions (a link-not-saved flag, per-publish text overrides, a per-destination publish preview) feed it. No queue: that is phase 2.

**Tech Stack:** Go (core/api), React/TS with Tamagui and the existing CSS files, vitest with the fake bridge.

**Spec:** `docs/superpowers/specs/2026-11-22-crosspost-redesign-phase1-design.md`. Visual source: the Design canvas boards `XC_panel`, `XC_publish`, `XC_pubover`, `XC_pubout`, `XC_nolink`, `XC_sc`, `XC_draft`, `XC_off`, `XC_settings` (https://claude.ai/artifact/7r84ZZSNwWFeeb7xJXgXF7); the canvas was never rendered, so check each against real data.

## Global Constraints

- Stored values `off` / `explicit` / `auto` and the `.pressroom/*.yml` files do not change; only the words do. No migration (project rule).
- State is a word plus a mark (✓ ✕ !), never colour alone. No accent edge on Auto cards.
- Statuses come from the core; do not re-implement rules in the interface (limit counts, shortcode detection, signed-out).
- After any `core/api` change: `pnpm bindings`, then update `ui/bridge`, `desktop/frontend/src/bridge/wails.ts` and the fake bridge in the same change.
- Code in `ui/app/src/` grouped by feature with an `index.ts`; tests only in `ui/app/test/`, mirroring `src/`; no default exports; no new `keydown` listeners outside `ui/commands`; new CSS in `ui/app/src/styles/` feature files, never `app.css`.
- TDD; stage explicit paths; ADR for the decision (0060); commit small, body names M6; ask before merging or pushing.
- Verify at the end of every task: `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, `go test ./core/... ./desktop/...` (background, over 2 minutes), `pnpm exec vitest run ui`, `pnpm typecheck`, `pnpm exec prettier --check .`, `gofumpt -l core desktop tools`, `cd desktop/frontend && pnpm exec vite build`.

## Review Focus

- A draft in progress: the panel and the publish dialog must say cross-posts use the published version, and the preview must come from the draft that will be published.
- Over the limit on one destination: only that row is blocked; the publish and the other destinations proceed.
- Signed out: Sign in and retry goes to Settings > Services and nothing is posted; the publish still succeeds.
- A post that exists but whose link was not saved: the action is Save the link and it never posts again.
- Skipped, then un-skipped, then published: the skip is gone from frontmatter (the `crosspost` key is removed when empty).
- Offline: the panel and dialog explain that nothing is sent; settings stay read-only.

---

### Task 1: Words and statuses

**Files:** Create `ui/app/src/crosspost/words.ts`, `ui/app/src/crosspost/index.ts`, `ui/app/test/crosspost/words.test.ts`.

**Interfaces:**
- Produces:
  - `type Rule = "off" | "explicit" | "auto"`
  - `ruleWord(r: Rule): "Never" | "Ask me" | "Always"`
  - `ruleSummary(r: Rule, collection?: string): string` ("Never sent", "Asks each time you publish", "Sent every time you publish")
  - `type StatusKey = "none" | "will" | "posted" | "out" | "skipped" | "nolink" | "over" | "look"`
  - `interface Status { key: StatusKey; word: string; mark: "✓" | "✕" | "!" | ""; tone: "ok" | "warn" | "off" | "plain"; reason: string; action?: { id: "open" | "signin" | "savelink" | "post" | "edit" | "review" | "unskip"; label: string }; secondary?: { id: "skip" | "unskip"; label: string } }`
  - `statusOf(d: CrossDest, x?: { linkUnsaved?: boolean; over?: { count: number; limit: number }; shortcodes?: number }): Status`
  - `summaryOf(list: Status[]): string` ("1 posted, 1 needs you", "Nothing to send").

- [ ] **Step 1: Failing tests** `words.test.ts`: `ruleWord` for the three values; `statusOf` table: posted (word "Posted", mark ✓, action open, reason names nothing editable), signedout (warn, action `signin`, "Sign in and retry"), skipped (off, action `post` "Post to {name}…", secondary `unskip`), ready+auto+not skipped ("Will post", plain, secondary `skip`), ready+explicit ("Not posted", action `post`, secondary `skip`), `linkUnsaved` (warn, "Link not saved", action `savelink`, reason says retrying only saves the link and will not post again), `over` (warn, "Too long", reason `341 of 300`, action `edit`), `shortcodes: 2` (warn, "Needs a look", action `review`); mark is never empty for warn tones. `summaryOf`: counts posted and needs-you.
- [ ] **Step 2:** `pnpm exec vitest run ui/app/test/crosspost` fails (module missing).
- [ ] **Step 3:** Implement per the table above; precedence: `nolink` > `out` > `over` > `look` > `posted` > `skipped` > `will` > `none`.
- [ ] **Step 4:** Tests pass. Commit `crosspost: words and statuses. M6`.

### Task 2: Core additions

**Files:** Modify `core/api/crosspost.go`, `core/api/crosspost_dests.go`, `core/api/atproto_documents.go` (`PublishOptions`), `core/api/bluesky_post.go`, `fediverse_post.go`, `micropub_post.go`, `devto_post.go` (text override); Create `core/api/crosspost_preview.go`, `core/api/crosspost_preview_test.go`; Modify `ui/bridge/src/types/crosspost.ts`, `ui/bridge/src/bridge.ts`, `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts`.

**Interfaces:**
- Produces:
  - `CrossDest.LinkUnsaved bool` (`json:"linkUnsaved,omitempty"`): true when `describe` took `Post` from the pending record.
  - `PublishOptions.CrosspostText map[string]string` (`json:"crosspostText,omitempty"`): destination ID to the text for this publish; empty or absent means the collection's text. dev.to ignores it.
  - `type CrossPreview struct { Dest, Name, Account, Mode, Text string; Count, Limit int; Warnings []string; Blocked string; Whole bool }` (`Blocked` is `"signedout"` or `""`; `Whole`: the whole entry is sent, as dev.to does).
  - `func (s *Service) PreviewCrosspost(ctx context.Context, siteID string, d DraftRef) ([]CrossPreview, error)`: one item per destination whose mode is explicit or auto and that is not skipped or posted, built from the draft's tip, with no network call.
  - `crossDest` gains `preview(s *Service, siteID string, site fs.FS, ref EntryRef, info crossInfo) (CrossPreview, error)`; `post(...)` gains a trailing `text string` ("" = the collection's text); `publishAndCross` passes `opts.CrosspostText[d.ID]`.

- [ ] **Step 1: Failing tests** `crosspost_preview_test.go` using `crossSite` and `micropubSite`/`devtoSite` helpers: (a) `TestPreviewCrosspostFromTheDraft`: edit the title in a draft, preview shows the new title and the link built from the draft's date; (b) `TestPreviewCrosspostOver`: Bluesky text over 300 gives `Count > Limit` and a warning; (c) `TestPreviewCrosspostSignedOut`: revoked account gives `Blocked: "signedout"`; (d) `TestPublishUsesTheEditedText`: publish with `CrosspostText{"bluesky": "Hand written"}` posts exactly that and the next publish does not post again; (e) `TestLinkUnsavedFlag`: with a pending record and no link, `GetEntryCrosspost` reports `LinkUnsaved` and `State "posted"`; (f) dev.to preview has `Whole: true`, no limit, shortcode warnings; skipped and already-posted destinations are not listed.
- [ ] **Step 2:** `go test ./core/api -run 'PreviewCrosspost|EditedText|LinkUnsaved'` fails (undefined).
- [ ] **Step 3:** Implement. Each destination's `preview` reuses its existing builder over the given `fs.FS` (no new text rules); text destinations count with their `rules()`.
- [ ] **Step 4:** Tests pass; run the full Go suite in the background. `pnpm bindings`; add `linkUnsaved`, `crosspostText`, `CrossPreview` and `previewCrosspost(siteId, draft)` to `ui/bridge`, the Wails adapter and the fake bridge (the fake builds text from the draft's fields, applies `crosspostText` in `publish`). Commit `Cross-post: link-not-saved flag, per-publish text, publish preview. ADR 0060. M6`.

### Task 3: Descriptor table and the entry panel

**Files:** Create `ui/app/src/crosspost/destinations.ts`, `ui/app/src/crosspost/CrossPostCards.tsx`, `ui/app/src/styles/crosspost.css` (add to the `app.css` index), `ui/app/test/crosspost/CrossPostCards.test.tsx`; Modify `ui/app/src/content/EntryScreen.tsx`, `ui/app/src/content/index.ts`; Delete `ui/app/src/content/CrosspostDialog.tsx` and its test coverage in `ui/app/test/content/`.

**Interfaces:**
- Consumes: `statusOf`, `summaryOf` (Task 1); `CrossDest.linkUnsaved` (Task 2).
- Produces:
  - `interface DestDescriptor { id: string; name: string; icon: string; color: string; sends: string; Post(props: { bridge: Bridge; siteId: string; entryRef: EntryRef; onDone(url: string): void; onCancel(): void }): ReactElement; check?(bridge: Bridge, siteId: string, ref: EntryRef): Promise<{ over?: { count: number; limit: number }; shortcodes?: number }> }` and `destinationFor(id): DestDescriptor`, for bluesky, fediverse, micropub, devto (the existing dialogs are the `Post` components; `check` uses the existing per-service preview calls).
  - `CrossPostCards({ bridge, siteId, entryRef, destinations, draftInProgress, offline, onChanged }): ReactElement`: header "Cross-posts" with `summaryOf`, a banner when `draftInProgress` ("Cross-posts use the published version until you publish again."), an offline banner, one card per destination with name, status word and mark, the reason, the link, the primary action and the secondary (Skip / Un-skip saves the `crosspost` field as `setCrossSkip` does today).

- [ ] **Step 1: Failing tests** (fake bridge, `renderScreen`): one card per destination with a status word and mark; a signed-out destination offers Sign in and retry (calls `onOpenServices`) and never posts; a ready destination's Post to… opens that destination's dialog and a post updates the card to Posted with its link; `linkUnsaved` shows Save the link; an over-limit text shows Too long with the count and an Edit and post… action; a dev.to article with two shortcodes shows Needs a look; skip then un-skip writes and then removes the `crosspost` field; the draft banner and offline banner show; the old list dialog is gone.
- [ ] **Step 2-4:** Fail, implement, pass. In `EntryScreen`, render `CrossPostCards` next to `FediversePanel` (check `XC_panel` for the exact spot); the Cross-post… menu item and ⌘K entry scroll to and focus it; remove `crossOpen` state and `CrosspostDialog`. Run the UI verification list. Commit `Cross-post: the entry panel. M6`.

### Task 4: The publish dialog

**Files:** Modify `ui/app/src/content/PublishReview.tsx`; Create `ui/app/src/content/CrossPublishRows.tsx`, `ui/app/test/content/CrossPublishRows.test.tsx`; Modify `ui/app/test/content/PublishReview.test.tsx`, `EntryScreen.tsx` (props).

**Interfaces:**
- Consumes: `bridge.previewCrosspost(siteId, draft)` and `PublishOptions.crosspostText` (Task 2); the existing skip save in `EntryScreen`.
- Produces: `CrossPublishRows({ previews: CrossPreview[]; skipped: Record<string, boolean>; onSkip(id, skipped): void; onText(id, text: string | null): void; onSignIn(): void }): ReactElement` (rows with account and rule word, the text or "the whole article as a draft", a count and bar, warning lines `✕ N over the limit` and `! Signed out`, Edit for this entry (inline textarea, `null` = back to the collection's text), Skip toggle). `PublishReview` passes `crosspostText` for edited rows in `PublishOptions`.

- [ ] **Step 1: Failing tests:** rows from previews for Always and Ask me destinations (Never is not listed); editing a row's text sends `crosspostText` on publish and shows the new count; one row over the limit shows its warning and the Publish button stays enabled; signed out shows Sign in and the publish still goes; skip persists and the row greys; with no destinations the section is absent; the draft's own title shows in the text.
- [ ] **Step 2-4:** Fail, implement, pass; update the existing `PublishReview` tests whose wording changes. Commit `Cross-post: what will be sent, in the publish dialog. M6`.

### Task 5: Settings list and detail pane, and the words

**Files:** Create `ui/app/src/settings/CrossPostSettings.tsx`, `ui/app/test/settings/CrossPostSettings.test.tsx`; Modify `ui/app/src/settings/OpenWeb.tsx` (the Cross-post section only), `ui/app/src/settings/CrossPostPanel.tsx` (mode labels, copy), `ui/app/src/styles/open-web.css`; Modify the tests that name the mode radios: `ui/app/test/settings/OpenWeb.test.tsx`, `Micropub.test.tsx`, `Devto.test.tsx`.

**Interfaces:**
- Consumes: `DestDescriptor`, `ruleWord`, `ruleSummary` (Tasks 1 and 3).
- Produces: `CrossPostSettings({ bridge, site, onChanged, onOpenServices, onDirty })`: a left list (icon, name, status pill Signed in / Signed out / Off, an Add a destination row that opens Settings > Services) and a detail pane: account strip, the existing per-collection cards as "What gets sent" and "When to post, per collection", whose radio group reads Never / Ask me / Always (arrow keys), Save, Turn off. Narrow widths stack the pane below the list.

- [ ] **Step 1: Failing tests:** the list shows every destination with its status pill; selecting a row shows that destination's detail; the radio group is named Never, Ask me, Always and saves the stored values `off`, `explicit`, `auto`; unsaved changes ask before switching destinations; a signed-out destination shows its Sign in strip; adding a destination to the descriptor table adds a row (test with a fake descriptor). Update the three older test files for the new radio names.
- [ ] **Step 2-4:** Fail, implement (reuse `CrossPostPanel` inside the pane; change `MODES` labels and `MODE_SUMMARY` to `ruleWord`/`ruleSummary`; remove the four accordion rows for the cross-post section and `DestRow` use there), pass. Run the UI verification list and a vite build. Commit `Cross-post: one destination list, one detail pane. M6`.

### Task 6: Docs and handoff

**Files:** Create `docs/adr/0060-cross-post-model.md`; Modify `AGENTS.md`; write `.handoff/075-…md` (gitignored).

- [ ] **Step 1:** ADR 0060: the model (rules, statuses, entry panel, publish rows, one list), the three core additions, what phase 1 leaves out (Failed status, Outbox, bulk, Catch up, list column, ⌘K bulk) and why. AGENTS.md: current-focus line and layout row for `ui/app/src/crosspost`.
- [ ] **Step 2:** Run the full verification list; commit `ADR 0060, docs. M6`; write the handoff (what is verified, the open gaps, the first phase 2 steps). Ask before merging or pushing.
