# Owned-site Cross-post Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Copy an entry to another connected site's independent local draft with reviewed fields, media choices and optional canonical attribution.

**Architecture:** A pure `core/sitecopy` package maps fields and inventories/rewrites references. `core/api` snapshots source/destination state, prepares and validates review models, and orchestrates an idempotent destination draft plus bounded object-storage transfers. Shared React screens consume only JSON bridge types and existing reusable controls.

**Tech Stack:** Existing Go, go-git, frontmatter/schema/validation, reference scanners and S3 abstractions; TypeScript/React/Tamagui; Wails generated bindings; existing testgit and HTTP fakes. No new dependencies. Core does not currently depend on Goldmark; extend a source-span scanner for supported Markdown forms instead of assuming a parser dependency exists.

**Spec:** `docs/superpowers/specs/2026-11-28-owned-site-crosspost-design.md` (approved).

## Global Constraints

- This is an independent action, separate from publishing the source.
- The user chooses between retaining source media links and copying media.
- Include copied bytes and the rewritten entry in the destination draft tree, not as held publish-branch uploads. Preserve source file bytes; do not resize or re-encode while copying.
- Destination path collisions block creation until the author chooses another slug/path; never overwrite an existing entry or draft.
- Creating the draft never publishes it, pushes git, triggers another destination's Outbox, or modifies the source repository.
- Initial engineering limits are 20 MiB per copied asset and 100 MiB total per operation; enforce them before writes where sizes are known and while reading otherwise.
- Receipts are local operation state, not metadata copied into the author's frontmatter.
- Core stays worktree-less, OS-free and cgo-free. Credentials remain in core/secrets; no external network in unit tests.
- Regenerate committed bindings and update ui/bridge plus desktop's bridge adapter in the same change as each public API addition. Never hand-edit generated bindings.
- Shared UI uses existing component/command APIs; no raw screen controls, external control CSS overrides or new global key listeners.
- No automatic publication, bulk copying, mapping presets, synchronization or external-media crawler.

## Review Focus

1. Draft and held source assets must be read from the same pinned snapshot as the entry; test in Task 3.
2. Opposite-direction simultaneous copies must not deadlock by nesting site locks; test in Task 5.
3. Crash after git commit but before receipt completion must recover the original draft; test in Tasks 4–5.
4. Shared credentials with different buckets, or shared bucket with different prefixes, must respectively copy and reuse; test in Tasks 2 and 5.
5. Destination changes during media upload must not cause an unreviewed commit or overwrite; test in Task 5.

## File structure and interfaces

New files stay focused by responsibility:

- `core/sitecopy/model.go`, `mapping.go`, `references.go`, `media.go`; corresponding `_test.go` and `testdata/` goldens. Pure values and source spans, no repository/service/storage access.
- `core/api/sitecopy_types.go`, `sitecopy_prepare.go`, `sitecopy_review.go`, `sitecopy_receipts.go`, `sitecopy_create.go`, `sitecopy_media.go`; corresponding `_test.go`.
- `core/media/s3_copy.go` and `_test.go`: bounded reads and conditional writes, sharing existing S3 signing/error rules.
- `ui/bridge/src/types/sitecopy.ts`; bridge methods and Wails adapter/bindings added with public APIs.
- `ui/app/src/sitecopy/{index,SiteCopyDialog,FieldMapping,MediaChoices,useSiteCopy,words}.tsx` (hooks/words/index use `.ts`), tests in `ui/app/test/sitecopy/` and `test/flows/SiteCopy.test.tsx`.
- Changes to `EntryScreen.tsx`, entry menu/commands, `ui/app/test/support/fakeBridge.ts`, `core/api/api.go`, `core/api/content_publish.go` for receipt lifecycle observations, owner styles only when necessary, ADR 0069 and documentation status.

### Shared DTO contract

Names below are fixed across Go API and camelCase JSON/bridge types. Go API types live in `sitecopy_types.go`; pure equivalents live in `core/sitecopy` where necessary. Never import core/api from the pure package.

- `SiteCopySource { siteId, entry: EntryRef, base }`; base is the editor's saved version.
- `SiteCopyDestination { siteId, collection }`; source and destination site IDs must differ.
- `SiteCopyMapping { sourcePath: string[], destinationPath: string[] }`; paths are segments, not ambiguous dotted strings.
- `SiteCopyMediaChoice { groupId, action: "keep"|"copy", target }`; target is a configured destination media target name, required for copying. A group is a source asset storage location plus destination field-target restriction, not a label guessed by the UI.
- `SiteCopyChoices { slug, mappings, fields: map[string]any, omitted: string[][], media, canonicalField: string[], acknowledge: string[] }`. Fields supplies explicit destination overrides; omitted removes mapped/initialized optional paths. A nonempty canonicalField explicitly opts in. Mapping conflicts with explicit canonical assignment require review, not implicit precedence.
- `SiteCopyPrepareRequest { source, destination }`.
- `SiteCopyPlan { source, destination, sourceRev, destinationRev, schemaDigest, token, sourceFields, destinationFields, suggestedMappings, initialFields, mediaGroups, assets, canonicalUrl, diagnostics }`. SourceFields includes schema plus values; destinationFields includes destination schema. Token is a deterministic digest over relevant source/destination snapshots, not an opaque in-memory handle. No receipt or draft is written during prepare.
- `SiteCopyReviewRequest { plan, choices }`; `SiteCopyReview { token, fields, body, path, mediaChoices, diagnostics, canCreate }`. Token pins normalized reviewed choices plus current preparation. Review never writes git, configuration, storage objects or receipts.
- `SiteCopyCreateRequest { operationId, plan, choices, reviewToken }` (operationId is a UUID created on explicit confirmation); `SiteCopyResult { operationId, state: "draft"|"published"|"deleted"|"unavailable"|"incomplete", draft?: DraftRef, copied, reused, diagnostics }`. Unavailable means the completed draft no longer exists and local evidence cannot establish what happened; it never authorizes recreation.
- `SiteCopySourceField { path: string[], field: Field, value: any }`; `SiteCopyMediaGroup { id, sourceStorage: "repo"|"s3", sourceTarget, requiredDestinationTarget, eligibleTargets: MediaTarget[] }`; `SiteCopyAsset { id, groupIds: string[], reference, kind: "repo"|"s3"|"external"|"contentLink", sourcePath, objectKey, size?: number, publicUrl, occurrences }`. Occurrences name structured field paths or exact Markdown source spans. Optional/empty sourcePath/objectKey apply only to the matching kind; validate combinations at every public boundary.
- `SiteCopyDiagnostic { id, severity: "blocker"|"warning", code, message, fieldPath?: string[], assetId?: string }`; stable IDs permit warning acknowledgment. Known unresolved supported references are blockers; unsupported syntax warnings require explicit acknowledgment.
- Public methods: `PrepareSiteCopy(ctx context.Context, request SiteCopyPrepareRequest) (SiteCopyPlan, error)`, `ReviewSiteCopy(ctx context.Context, request SiteCopyReviewRequest) (SiteCopyReview, error)`, `CreateSiteCopy(ctx context.Context, request SiteCopyCreateRequest) (SiteCopyResult, error)`, `GetSiteCopyOperation(ctx context.Context, operationID string) (SiteCopyResult, error)`.

## Task 1: Pure field mapping and reference adaptation

**Files:** create `core/sitecopy/` files and goldens listed above; inspect `core/schema/schema.go`, `core/frontmatter`, `core/longform`, `core/content` for existing parsing/metadata conventions.

**Interfaces:** produce `SuggestMappings(sourceFields, destinationFields []schema.Field, values map[string]any) []Mapping`; `MapFields(source map[string]any, destination []schema.Field, mappings []Mapping, overrides map[string]any, omitted [][]string) (map[string]any, []Diagnostic)`; `InventoryReferences(body []byte, fields map[string]any, fieldsSchema []schema.Field) Inventory`; `Rewrite(body []byte, fields map[string]any, inventory Inventory, replacements map[string]string) ([]byte, map[string]any, error)`. `Mapping`, `Diagnostic`, `Inventory`, `Asset`, `Occurrence`, `Target`, `StorageLocation { Endpoint, Bucket string }` definitions live in model.go. Inventory records exact source spans and structured field paths; stable asset IDs never embed credentials. Replacements are keyed by occurrence/group identity where the same source asset maps to different targets.

- [x] Write table tests: `TestMappingsPreserveFalseZeroEmpty`, `TestMappingsRejectInvalidSelectAndReference`, `TestMappingsNestedPaths`, `TestMappingsRejectDuplicateDestinations`, `TestMappingsDropDeliveryMetadata`. Assert `false`, `0`, empty list and nested values survive; invalid destination enum/relation/ref values and duplicate targets produce blockers. Reuse the identity exclusion behavior in `entry_ops.go` and existing provider record schemas; metadata stripping applies even to manual mappings/overrides.
- [x] Add goldens for inline/reference-style images and attachment links, encoded spaces, duplicate destinations, query/fragment suffixes, bundle-relative assets and unsupported generator forms. Assert unrelated Markdown remains byte-identical and only recognized spans/field paths change. Preserve reference definitions shared by multiple uses without double replacement; classify ordinary content links separately.
- [x] Run `go test ./core/sitecopy/...` and verify failing tests before implementation.
- [x] Implement mapping/type compatibility from the spec, immutable copies of caller values, and source-span inventory/rewrite extending existing reference scanning logic (`core/api/links_extract.go` and longform helpers). Do not introduce a parser dependency. No source-site relation/ref resolution is assumed; API validation supplies destination existence checks later. Produce diagnostic records for raw/unhandled values.
- [x] Run pure tests and `git diff --check`; commit **Add site copy mapping and reference adaptation** (M7 body).

## Task 2: Bounded storage transfer primitives

**Files:** create `core/media/s3_copy.go`, `s3_copy_test.go`; modify `core/media/s3.go` only to share request/signing helpers if needed. Extend existing fake S3 HTTP test patterns; no SDK dependency.

**Interfaces:** produce `func (s S3) ReadObject(ctx context.Context, key string, limit int64) ([]byte, string, error)` and `func (s S3) PutIfAbsent(ctx context.Context, key string, data []byte, mime string) (string, error)`; export sentinel `ErrObjectExists`. Reuse ordinary S3 object URL/key validation, signed requests and credential-safe error handling. Pure `sitecopy.SameStorage(a, b StorageLocation) bool` compares effective endpoint and bucket, never identity ID or upload prefix.

- [x] Write HTTP-fake tests `TestReadObjectBounded` (20MiB succeeds, 20MiB+1 fails, lying/missing Content-Length bounded while reading), `TestPutIfAbsentPreservesExistingObject` (signed conditional PUT; conflict leaves bytes intact), `TestCopyStorageIdentity` (same endpoint/bucket different prefixes reuses; same credential ID/different bucket copies; unresolved endpoint does not equate). Include malformed key/path, cancelled reads and errors that do not contain keys/secrets.
- [x] Run `go test ./core/media ./core/sitecopy -run 'Object|CopyStorage'`; verify failures, implement smallest capability, rerun green.
- [x] Use client-mediated transfer initially; provider-side copy is optional in the spec and unnecessary for correctness. Do not reuse ReadPreview for arbitrary attachments. A provider refusing conditional create must report unsupported safe copy; never fall back to overwrite.
- [x] Commit **Add bounded conditional object transfers** (M7 body).

## Task 3: Read-only prepare and review APIs

**Files:** create `core/api/sitecopy_types.go`, `sitecopy_prepare.go`, `sitecopy_review.go` and tests; create bridge type module, modify `ui/bridge/src/{bridge,index}.ts`, Wails adapter and generated bindings; fake bridge adds faithful prepare/review methods.

**Interfaces:** produce PrepareSiteCopy and ReviewSiteCopy from the DTO contract. Internal `snapshotSiteCopySource(ctx, SiteCopySource)` reads the exact selected draft or local publish tip and its associated assets; snapshot source and destination sequentially, never nest withSiteRepo locks. Return immutable snapshot data and revisions. Recompute token at review; caller-supplied plan values are untrusted.

- [ ] Write `TestPrepareSiteCopyNoWrites` asserting unchanged repository tips, no S3 PUT, no receipt/configuration files and no network fetch/push. Test saved draft beats main, held source changes, mismatched requested base, unknown/same-site destination, inferred target rejection and read-only MDX.
- [ ] Write `TestReviewSiteCopyFieldsAndCanonical`: field initialization matches existing NewEntry behavior (extract a pure/shared initializer if currently UI-only), required/enum/type/range/unique and destination relation/ref checks; canonical from published counterpart only, no new unknown field/body text, no draft-only URL claim. Reject malformed/nested unknown field paths and reserved metadata.
- [ ] Write `TestReviewSiteCopyMediaChoices`: multiple/missing targets, field target restrictions, shared storage reuse, mixed explicit per-group overrides, known missing private asset blocks keep, unsupported syntax requires acknowledgment, destination filename collisions. Assert source entry+asset snapshot consistency and no guessed media folder.
- [ ] Run `go test ./core/api -run 'PrepareSiteCopy|ReviewSiteCopy'` expecting red, then implement using `newEntryPath`, existing validators/address helpers, schema/media resolution and sitecopy functions. Missing local blobs yield actionable diagnostics rather than implicit network fetch. Review generated filename/target names and media public URLs server-side.
- [ ] Add prepare/review bridge types/methods and fake implementations; run `pnpm bindings`, `pnpm typecheck`, focused Go tests; commit **Prepare and review cross-site entry copies** (M7 body).

## Task 4: Durable operation receipts and recovery identity

**Files:** create `core/api/sitecopy_receipts.go`, `_test.go`; modify `core/api/api.go` for per-operation serialization. No public methods until Task 5.

**Interfaces:** internal `siteCopyReceipt` stores version1, operationID, canonical payload digest, pinned revisions, destination draft name/path, intended files/tree digest, phase, uploaded-object keys/digests and result. Store beneath service dataDir `site-copies/<uuid>.json` using existing atomic private state writes. Helpers: `loadSiteCopyReceipt(id string)`, `saveSiteCopyReceipt(receipt siteCopyReceipt)`, per-operation locking through Service. IDs must parse as UUIDs; no caller filesystem paths.

- [ ] Write `TestSiteCopyReceiptRestart`, `TestSiteCopyReceiptRejectsChangedPayload`, `TestSiteCopyReceiptBeforeAndAfterCommit` and corrupt/future-version tests. Assert immutable payload binding, secret-free state, crash recovery and a new UUID allowing a deliberate second copy.
- [ ] Define ordered journal phases: intent persisted before external writes; each planned object key/digest persisted before PUT; successful upload persisted before the next transfer; intended draft name/tree/message persisted before SaveDraft; completion receipt persisted after commit. Include `Site-Copy-Operation: <uuid>` in the draft commit message only, never frontmatter.
- [ ] Recovery of a lost PUT response checks the operation-owned key and bytes/digest through bounded authenticated read. Recovery of a lost git response checks the reserved draft commit marker/tree before attempting creation; a matching completed copy is returned once. Existing different objects or draft trees are conflicts, not overwritten.
- [ ] Completed receipt records remain authoritative after publish/delete: observe successful Publish/DiscardDraft in `content_publish.go` for matching destination draft identity, and reconcile stored entry/draft identity on lookup. Return the historical outcome instead of recreating; if an external action leaves insufficient evidence, return unavailable with an explanation rather than guessing published/deleted. These observations must not make an otherwise successful ordinary publish/discard fail. Do not auto-delete ambiguous uploaded objects; keep incomplete state and diagnostics for retry. This meets safe retry without adding a cleanup UI or background janitor.
- [ ] Run receipt tests red→green; commit **Persist recoverable site copy operations** (M7 body).

## Task 5: Idempotent create and destination draft transaction

**Files:** create `core/api/sitecopy_create.go`, `sitecopy_media.go` and tests; add CreateSiteCopy/GetSiteCopyOperation bridge methods, adapter, fake behavior and regenerated bindings.

**Interfaces:** produce CreateSiteCopy/GetSiteCopyOperation from DTO contract; use Task2 transfers, Task3 plan reconstruction/validation and Task4 receipt state. Use existing `repo.SaveDraft(ctx, name, gitsync.Change{Files, Message, Author})` once for entry+repo assets. Preserve original bytes and destination format, with existing `applyEdit` for a new entry. Source-only identity metadata never survives.

- [ ] Write `TestCreateSiteCopyLocalOnly`: one local draft commit includes entry+assets, source unchanged, no publish-tip advance, git push/fetch or Outbox writes; test YAML/TOML/JSON targets, ordinary and bundled sources, local checkout destination and changed destination author identity.
- [ ] Write `TestCreateSiteCopyStorage` against fake HTTP storage: same resolved endpoint/bucket retains exact reachable URL without PUT, different buckets copy unchanged bytes; multiple/missing targets and unbound credentials block. Honor 20MiB per asset and 100MiB total, deduplicating source-asset+target before counting/transferring; no image recompression. Preserve fragments/queries in rewritten references.
- [ ] Write `TestCreateSiteCopyRetryWindows`: double call, process restart, failure after any upload, lost upload response, failure before commit, crash after commit/before receipt completion, deleted/published completed draft, externally removed draft with ambiguous outcome, changed payload with reused ID. Assert one successful destination draft and no overwrite/deletion of reused or unrelated objects.
- [ ] Write `TestCreateSiteCopyConcurrentDirections` and `TestCreateSiteCopyDestinationChangedDuringUpload`: no nested site-lock deadlock; final stale/collision check blocks unreviewed writes, leaves an incomplete receipt and no successful result. Assert source snapshot remains pinned. Path validation forbids `..`, absolute or escaping asset paths.
- [ ] Implement serialization and lock ordering: operation mutex → sequential source/destination snapshots; release repository locks during storage transfers; acquire destination lock for final state validation and single SaveDraft. Recheck source before mutation, never silently replace payload if it changed. Reconstruct reviewed data and verify reviewToken; never trust client-provided rewritten body/assets.
- [ ] Run `go test ./core/api -run 'CreateSiteCopy|SiteCopyOperation|SiteCopyReceipt'` red→green; add bridge/adapter/fake APIs, regenerate bindings, typecheck; commit **Create independent cross-site drafts safely** (M7 body).

## Task 6: Review dialog, mappings, media and attribution

**Files:** create `ui/app/src/sitecopy/` files listed above, tests `ui/app/test/sitecopy/{fields,media,workflow}.test.tsx`; fake support only through bridge; new layout styles in `ui/app/src/styles/sitecopy.css` imported from app.css. Missing generic shared component pieces, if any, get component tests and gallery examples in this same task.

**Interfaces:** export `SiteCopyDialog({ bridge, sourceSiteId, sourceEntry, onClose, onCreated, onConfigureMedia, onAddSite })`; `onCreated(destinationSiteId: string, draft: DraftRef): void`. Hook `useSiteCopy` owns prepare/review requests, choices, operation identity and generation guards; no direct Wails imports. Source is already saved before dialog entry.

- [ ] Write fake-bridge flow tests: choose another site/collection, inspect suggested mappings, edit structured values and missing required values, omit unmatched optional data, select canonical string field/omit attribution, inspect filename and blocking diagnostics.
- [ ] Add media tests for keep/copy and explicit group overrides, matching object-storage reuse, target menus, no configuration → configure/keep/cancel, unbound credentials via existing binding dialog, warning acknowledgment, size failures, offline copy explanation and zero automatic target/config writes.
- [ ] Add request-lifecycle tests: switch destination mid-load (late result ignored), stale plan refresh retains only valid choices and clears outdated acknowledgments, double click cannot create twice, retry uses same operationID, choosing changed reviewed payload starts a new operation explicitly with prior incomplete state disclosed, lost response checks operation status. Block dismissal while creation is active unless existing cancellation path safely completes receipt state.
- [ ] Build shared-control sections with a clear summary and Create draft action. Use existing EntryForm/FieldControl capabilities for final values; mapping selection uses source paths, target-specific media choices and explicit omission. Avoid ad hoc JSON textareas for structured data or raw controls. Keep backend errors actionable and credential-free.
- [ ] Run `pnpm exec vitest run ui/app/test/sitecopy ui/app/test/guards`; typecheck; commit **Review fields and media before copying an entry** (M7 body).

## Task 7: Entry action, save boundary and destination navigation

**Files:** modify `ui/app/src/content/EntryScreen.tsx` and its existing action/menu command builders; `ui/app/src/sitecopy/index.ts`; test `ui/app/test/flows/SiteCopy.test.tsx`; fake fixture sites with distinct schemas/media; route definitions only if required by existing route types.

**Interfaces:** use SiteCopyDialog's onCreated; route through `useNav`/existing entry navigation, not shell globals. Register independent action with ui/commands, enabled only for supported editable source content. Add navigation callback prop only through established screen/router wiring if necessary.

- [ ] Write flow tests for published source, saved draft, dirty editor → **Save and continue** or cancel, failed save → no prepare, read-only source disabled, zero eligible sites → existing Add Site flow, and destination configuration round-trip with re-preparation.
- [ ] Verify action never calls Publish or Outbox; success refreshes destination drafts and opens the returned draft. Dialog close/focus handoff must not return focus to source actions after destination editor takes focus. Keep source editor/draft state independently intact.
- [ ] Implement action and command using existing save coordinator. Preserve only supported user choices when returning from media configuration; do not open destination settings while a create operation is mutating.
- [ ] Run `pnpm exec vitest run ui/app/test/flows/SiteCopy.test.tsx ui/app/test/content/EntryScreen.test.tsx ui/app/test/sitecopy ui/app/test/guards`; typecheck; commit **Open copied drafts from an independent entry action** (M7 body).

## Task 8: Integration, decisions and running-app verification

**Files:** create `docs/adr/0069-owned-site-cross-post.md` using current ADR format; update docs/m7.md, foundation.md and README links as warranted. Add any missing integration fixtures to owner test packages.

- [x] Record source snapshot/independent draft boundary, field compatibility/canonical selection, media destination identity, copy-size limits and durable receipt/recovery decisions in ADR0069. Mark M7 owned-site cross-post implemented only after checks pass.
- [x] Run `pnpm bindings` and inspect regenerated diff (no hand edits), `pnpm test`, `pnpm format:check`, `go vet ./core/... ./desktop/...`, `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`, `git diff --check`. Escalate test-server binding restrictions rather than misclassifying sandbox errors as code failures.
- [x] Review the whole feature against the approved spec and all five Review Focus scenarios; fix demonstrated failures and rerun covering tests. No real storage/network services required for automated tests.
- [ ] Launch the app and inspect the complete flow using two fixture sites: keep links, repository copy, missing/multiple targets, fields/canonical, errors/retry and destination navigation. Use fake/local storage for any write checks. If environment prevents visual QA, report it as outstanding instead of claiming it passed.
- [ ] Commit documentation/integration fixes with an M7 body; write the next handoff with exact results and residual limits. Do not merge or push unless the user requests it.

## Execution notes

This is one feature plan with dependencies, not eight independently shippable products. Tasks1–2 provide independently testable primitives; Tasks3–5 build orchestration, then Tasks6–7 consume its fixed interfaces. Start in an isolated `m7/site-crosspost` branch/worktree, preserve the approved spec and this plan, and keep task commits focused. Check AGENTS.md and current handoff before execution. No product implementation has been performed by writing this plan.

### Execution record — 2026-11-29

Implementation was delivered in the user's requested Luna medium batches: tasks 1–2 (`6f29690`), 3–5 (`dbeca08`), and 6–7 (`9f0324b`), with integration fixes in `31c1944`, `44509fc`, and `e80b6ee`. These batches superseded the granular task-by-task commit sequence above. Sol low reviewed the whole feature; all reported blockers and follow-up findings were fixed and re-reviewed.

Verification passed: `pnpm test` (frontend build, all Go tests, typecheck, 1,657 UI tests); the final UI tree was rechecked with typecheck and all 1,659 UI tests. Covering API and pure tests passed after review fixes, including Markdown-field byte preservation, nested source values, operation recovery, conditional storage transfers, and exact/over-limit 20/100 MiB cases. Bindings were regenerated; formatting, vet, portable-core build, and diff checks passed.

Manual visual QA was attempted with a temporary in-memory fixture, but browser access returned `The browser access host is unavailable`. The fixture and server were removed. Running-app visual QA remains outstanding; no real site or storage was used for write verification. The feature remains on its branch pending integration into main.
