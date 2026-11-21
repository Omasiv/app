# Auto cross-post and manual cross-post Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans. Steps use checkbox syntax.

**Goal:** Collections can auto-post to Bluesky and the fediverse on publish; one entry can be skipped persistently; one "Cross-post…" dialog posts or retries by hand.

**Architecture:** `post` gains `auto`. A fixed frontmatter key `crosspost` holds per-destination skips. `Publish` runs the existing per-destination posts after the push (never inside the site lock), returning outcomes. UI replaces the fediverse checkbox with an "Also goes to" line and replaces "Post to Bluesky…" with "Cross-post…".

**Tech Stack:** Go (core/schema, core/api), React/TS (ui/app), fakes `fakepds` and `fakemasto`.

**Spec:** `docs/superpowers/specs/2026-11-21-auto-cross-post-design.md`

## Global Constraints

- Auto posting never fails or blocks a publish; a failure leaves the entry "ready" with Retry.
- A post is made at most once per entry and destination (the link in the entry stops a second one).
- The skip key is the constant `crosspost`; no service key may equal it; the form never shows it.
- No migration, no backward compatibility (no user data yet). Tests first; `pnpm format` before committing.

## Review Focus

- A skipped destination is never posted on any later publish.
- An entry already posted is not posted again on republish.
- Signed-out account: publish succeeds, outcome `signedout`, entry stays ready.
- The queued (offline) publish replay posts too.

---

### Task 1: `auto` mode and the skip key in the schema

**Files:** Modify `core/schema/bluesky.go`, `core/schema/fediverse.go`; create `core/schema/crosspost.go`; tests `core/schema/bluesky_test.go`, `fediverse_test.go`, `crosspost_test.go`.

**Interfaces:** Produces `const CrosspostKey = "crosspost"`, `BlueskyPostAuto`, `FediversePostAuto` (`"auto"`), and `func CrosspostSkips(fields map[string]any) map[string]bool` (destination id → true when `fields["crosspost"][dest] == false`).

- [ ] Tests: `post: auto` parses and round-trips for both files; an unknown mode is still refused; a service `key: crosspost` is refused; `CrosspostSkips` reads `{bluesky: false}` and ignores `true`, non-maps and other types.
- [ ] Run, see red. Implement; run green.
- [ ] Commit "Cross-post: auto mode and the skip key in the schema. ADR 0056. M6"

### Task 2: auto-post after publish, and the entry's cross-post state

**Files:** Create `core/api/crosspost.go`, `core/api/crosspost_test.go`; modify `core/api/content_publish.go` (result type and `Publish`), `core/api/queue.go:208`, `core/api/bluesky_site.go` and `core/api/fediverse_site.go` (accept `auto`).

**Interfaces:** Produces
`type CrossDest struct{ ID, Name, Mode, State string; Skipped, WillAuto bool; Post *CrossPost }` (`ID` is `bluesky` or `fediverse`; `State` is `off|ready|posted|signedout`),
`type EntryCrosspost struct{ Key string; Destinations []CrossDest }`,
`type CrossOutcome struct{ Dest, State, URL, Detail string }` (`State` is `posted|failed|signedout`),
`PublishResult.Crosspost []CrossOutcome`,
`func (s *Service) GetEntryCrosspost(ctx, siteID string, ref EntryRef) (EntryCrosspost, error)`,
`func (s *Service) autoCrosspost(ctx, siteID string, ref EntryRef) []CrossOutcome`.

- [ ] Tests (fakepds + fakemasto, one site with both on, `posts` set to auto in both): publish posts to both once; republish posts nothing more; `crosspost: {bluesky: false}` in the draft posts only the fediverse, and still posts nothing to Bluesky on a later publish; revoked fediverse token gives outcome `signedout` while the publish succeeds; `ask` and `off` destinations are not auto-posted but are listed by `GetEntryCrosspost` with `WillAuto` false; the queued replay posts.
- [ ] Run, see red. Implement: one wrapper `publishAndCross` (publishNow, then `autoCrosspost`) used by `Publish` and `queue.go`; `autoCrosspost` calls `PreviewBlueskyPost` + `PostToBluesky` and `PreviewFediversePost` + `PostEntryToFediverse` with the collection's template, link card and visibility; failures become outcomes. Run green, then the whole `./core/...` suite.
- [ ] `pnpm bindings`; commit "Cross-post: auto-post after publish, entry state. ADR 0056. M6"

### Task 3: bridge, adapter and fake

**Files:** Create `ui/bridge/src/types/crosspost.ts`; modify `ui/bridge/src/bridge.ts`, `ui/bridge/src/index.ts`, publish result type, `desktop/frontend/src/bridge/wails.ts`, `ui/app/test/support/fakeBridge.ts`.

**Interfaces:** Produces `CrossDest`, `EntryCrosspost`, `CrossOutcome` (as above, camelCase), `Bridge.getEntryCrosspost(siteId, ref)`, `PublishResult.crosspost?: CrossOutcome[]`; the fake posts to Auto destinations on `publish`, honours `crosspost` skips and keeps `getEntryBluesky`/`getEntryFediverse` consistent.

- [ ] Typecheck is the test here; the screens' tests in Tasks 4 and 5 drive the fake. Commit "Cross-post: bridge types and fake. ADR 0056. M6"

### Task 4: Auto in Open web

**Files:** Modify `ui/app/src/settings/CrossPostPanel.tsx`, `ui/app/src/settings/OpenWeb.tsx`; test `ui/app/test/settings/OpenWeb.test.tsx`.

- [ ] Tests: the mode select offers Off, Ask on each publish, Auto (posts on publish); saving Auto sends `post: "auto"`; the row's fact line reads "ask on each publish", "posts automatically" or both when mixed.
- [ ] Red, implement, green. Commit "Open web: Auto mode per collection. ADR 0056. M6"

### Task 5: Publish review line, skip popover, Cross-post dialog

**Files:** Modify `ui/app/src/content/PublishReview.tsx`, `ui/app/src/content/EntryScreen.tsx`; create `ui/app/src/content/CrosspostDialog.tsx`, `ui/app/src/content/AlsoGoesTo.tsx`; tests in `ui/app/test/flows/` (`Crosspost.test.tsx`; update `AtprotoEntry.test.tsx` and the fediverse flow test that used the checkbox).

- [ ] Tests: review shows "Also goes to Bluesky and the fediverse" only for Auto destinations that are not skipped; Change opens a popover with a switch per Auto destination; turning one off writes `crosspost: {bluesky: false}` into the entry and the review line drops it; no line when nothing is Auto; the entry menu has "Cross-post…" listing every destination with its state, and Post/Retry call the existing post calls; the form never shows `crosspost`; a failed auto-post shows "Not posted yet" and Retry in the dialog.
- [ ] Red, implement (remove the fediverse checkbox and "Post to Bluesky…"), green. Full UI suite, typecheck, build, format check.
- [ ] Commit "Cross-post: review line, skip, and one Cross-post dialog. ADR 0056. M6"

### Task 6: docs

- [ ] ADR 0056 (auto mode, the skip key, post-after-push, supersedes the checkbox in ADR 0054's "Decided while building"); update ADR 0055's still-to-do; AGENTS.md line; handoff. Commit.
