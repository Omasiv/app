# Media Library Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans for native execution or superpowers:subagent-driven-development for delegated execution. Use superpowers:test-driven-development for each behavior and request a fresh review of the complete change.

**Goal:** Browse media, inspect its usage, edit reusable image metadata and select assets for an entry.

**Architecture:** Query Git trees locally, merge configured S3 listings with references found in the site's content, and write per-asset metadata through the existing draft pipeline. Expose the service through the Wails and fake bridges to reusable components.

**Tech stack:** Go, go-git, existing SigV4 client, Wails, React, Tamagui and Vitest.

**Spec:** `docs/adr/0034-media-library.md`

## Global constraints

- All repository paths are site-relative. Core stays worktree-less, cgo-free and OS-independent.
- Listing never downloads missing Git blobs or LFS objects. Unit tests use local fixtures and in-process HTTP.
- API changes include generated bindings, Wails adapter, bridge types and fake bridge in the same changeset.
- Build services and reusable components. Screen wiring and image fixes are follow-on work.

## Review focus

- Overlapping target folders and conflicting draft versions must preserve path identity and revision context.
- A published reference and a draft that removes it must retain published usage.
- A templated S3 prefix and an interrupted listing must not silently widen access or appear complete.
- Stale metadata writes and competing drafts must preserve the other editor's work.
- An asset from another unpublished draft must remain unavailable through keyboard selection.

## Baseline

- [ ] Use the worktree skill to isolate an `m6/media-library` branch. Run the baseline from handoff 026, building frontend assets before desktop tests if needed. Confirm binding regeneration leaves no generated diff.

## 1. Local inventory and usage

**Files:** Create `core/api/media_library.go`, `core/api/media_usage.go` and their tests. Reuse `core/api/media.go`, the link extractor, revision filesystem and draft helpers.

**Interface:** `ListMedia(ctx context.Context, siteID string, query MediaQuery) (MediaPage, error)`. Query carries target, kind, cursor and limit. Page carries items, next cursor, target statuses and usage completeness. Items carry canonical identity, kind, optional byte size, LFS status, revision choices and usage records. Each usage carries entry and revision context. Stable sort by canonical identity before applying the page limit. Default limit 50, maximum 100. Invalid or stale cursors return an error with a restart path.

- [ ] Add `TestListMediaLocalInventory`. Assert a monorepo fixture omits files outside the root, overlapping folders return one row per path, an absent blob has unknown size, a pointer declares its object size, and an LFS-tracked path with absent blob retains unknown pointer status. Assert two draft versions remain distinct and a draft delete retains the published row.
- [ ] Run `go test ./core/api -run '^TestListMediaLocalInventory$'` and observe failure.
- [ ] Implement the local inventory and paging. Use published trees plus touched draft paths. Distinguish missing size from zero-byte files and verify pointer syntax with bounded reads.
- [ ] Add `TestListMediaUsage`. Assert a published image reference survives a draft removing it, nested media fields resolve, a referenced bundle asset appears, and unreadable content marks coverage incomplete.
- [ ] Run the usage test to see it fail, implement revision-aware resolution, then run `go test ./core/api -run '^TestListMedia'` to pass. Keep usage keyed by asset and deduplicated per entry revision.

## 2. S3 inventory

**Files:** Extend `core/media/s3.go` with a listing operation in `s3_list.go` and tests. Add `core/api/media_library_s3.go` and service tests.

**Interfaces:** `S3.ListObjects(ctx context.Context, prefix, token string) (S3ObjectPage, error)` returns keys, exact byte sizes and an opaque continuation token. Extend `ListMedia` with per-query target opt-in for bucket-wide listing when the static prefix is empty.

- [ ] Add `TestS3ListObjects` using an HTTP fixture. Assert the signed request carries the scope and opaque token and decodes sizes and pagination. Run it red, implement the operation using the existing client and signer, then run `go test ./core/media -run '^TestS3ListObjects$'` green.
- [ ] Add `TestListMediaS3Fallback`. Assert a `media/{year}/{month}` target includes prior months and excludes siblings, a blank static prefix makes no request without explicit opt-in, and a denied or interrupted listing retains usable rows and marks the target incomplete. Reference-only rows have unknown size and existence. Run it red.
- [ ] Implement scope matching, cancellation, pagination and target-local errors. Merge listed and referenced objects by target and key. Reject repeating pagination tokens and bound remote work per request. Run `go test ./core/api -run '^TestListMediaS3'` green.

## 3. Metadata drafts

**Files:** Create `core/api/media_metadata.go` and tests. Extend library results with metadata and an edit base.

**Interface:** `SaveMediaMetadata(ctx context.Context, siteID string, edit MediaMetadataEdit) (DraftRef, error)`. Edit carries asset identity, owning revision when needed, edit base and metadata. Metadata has optional alt text and optional normalized focal point. Store a full replacement of this asset's sidecar after base validation.

- [ ] Add `TestSaveMediaMetadata`. Assert empty alt differs from absent, focal points outside 0–1 fail, and different assets write different deterministic sidecars. Assert saving twice with a stale base fails. Check draft-only sidecars publish and discard with their asset and that a published-sidecar edit opens a separate draft.
- [ ] Run `go test ./core/api -run '^TestSaveMediaMetadata'` red. Implement local saves, stale-base checks, conflict handling and revision-aware reads. Use the existing draft lifecycle and verify synthetic metadata drafts are supported through listing, publishing and discard.
- [ ] Run `go test ./core/api -run '^(TestSaveMediaMetadata|TestListMedia)'` green.

## 4. Bridge and reusable components

**Files:** Extend `ui/bridge/src/types/media.ts`, the bridge interface and barrel exports, `desktop/frontend/src/bridge/wails.ts` and `ui/app/test/support/fakeBridge.ts`. Add `ui/app/src/media/` and mirrored `ui/app/test/media/` tests.

**Interfaces:** Bridge methods `listMedia(siteId, query)` and `saveMediaMetadata(siteId, edit)` mirror Go contracts. `MediaGrid` emits a selected row. `MediaDetail` displays usage and source, `AltTextEditor` emits optional text, and `FocalPointPicker` emits a normalized coordinate pair. A picker wrapper returns identity, destination-relative insertion reference and default alt text.

- [ ] Add component tests for keyboard selection, selection blocked for a foreign draft, unknown size, incomplete target status, and explicit empty alt text. Assert arrow keys move the focal point and clamp its coordinates. Run `pnpm test:ui ui/app/test/media` red.
- [ ] Run `pnpm bindings`, adapt the shared and fake bridges and implement the components. Reuse existing primitives and keyboard conventions. Supply bundle links relative to the destination entry and use configured public paths for target assets.
- [ ] Run `pnpm test:ui ui/app/test/media` and `pnpm typecheck` green.

## 5. Verify and review

- [ ] Run `pnpm test`, `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/` and `git diff --check`. Regenerate bindings again and confirm they are stable.
- [ ] Have a fresh reviewer read ADR 0034 and the whole branch diff using superpowers:requesting-code-review. Address findings and rerun affected checks.
- [ ] Update the build list and local handoff with results. Report the branch for user-authorized merge.
