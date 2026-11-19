# Taxonomies Implementation Plan

**Status** — Approved for implementation.

**Goal** — Count terms in a collection field and rename or merge terms through one local draft. Build `TermTable` and `MergeDialog` for later screen integration.

**Spec** — `docs/plan.md`, item 13. Record the approved bulk-edit and conflict semantics in ADR 0035 before implementation.

## Proposed decisions

- Start with top-level string and list-of-string fields. Compare stored values exactly, with case-only renames supported. Keep existing casing distinctions until the user explicitly merges them. Count an entry once per term, including singleton terms. Preserve the existing scalar representation when a list field contains a legacy scalar.
- List terms from the locally synced publish branch. Return its revision and identify terms affected by existing drafts. A write must refuse the entire operation if any affected path is claimed by another draft, or if the published revision has advanced. Keep published counts stable until publish and show the created draft separately.
- Rename accepts a new destination. If the destination already exists, require the explicit merge action. Merge accepts one or more source values and an existing target. Retain the first occurrence of the destination and preserve the relative order and spelling of unrelated terms.
- Stage every patch before saving. If the scan is incomplete, a file cannot be patched, or the result violates configured validation, return actionable details and leave the draft store untouched.

## Implementation

1. **List and preview.** Add `core/api/taxonomy.go` with `ListTerms(siteID, collection, field)`. Reuse collection path enumeration and frontmatter parsing from the suggestion service. Return term counts, conflict information, and a snapshot revision. Keep autocomplete's existing normalization and limits. Write Go fixture tests for singletons, duplicate values, case variants, legacy scalars and incomplete scans. Run them red before adding the service.
2. **Atomic mutation.** Add `RenameTerm(ctx, siteID, edit)` and `MergeTerms(ctx, siteID, edit)`. Share one validation and mutation path. Compare the requested revision under the site lock, verify every affected path against draft ownership, patch only the selected field, and call `gitsync.SaveDraft` once with all changed files. Use the standard publish, sync, conflict and discard flows. Test the multi-file commit, stale bases, existing draft conflicts, list deduplication, no-op requests and discard. Verify exact YAML and TOML patches, including comments and unchanged bodies, and an unchanged read-only JSON fixture.
3. **Bridge and components.** Add shared types, regenerate Wails bindings, and update the Wails and fake bridges together. Build a sortable `TermTable` with counts and a `MergeDialog` that identifies the sources, destination and affected entry count. Keep confirmation tied to the listed revision. Test keyboard operation, stale errors and the transition to the created draft.
4. **Verify and review.** Run the focused suites, `pnpm test`, `go vet ./core/... ./desktop/...`, the cgo-free smoke build and binding regeneration. Request a fresh Superpowers review of byte preservation, atomicity and draft collisions before any merge.

## Publish scope

Taxonomy drafts publish to Git. Standard.site batch updates require a separate design.
