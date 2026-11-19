# 0035: Taxonomy edits as a single draft

- Status: accepted (2026-11-19)

## Context

M6 item 13 adds collection-level term counts, renames and merges. The suggestion service already enumerates published entries, but folds case and limits results for autocomplete. Taxonomy editing needs exact stored values and a revision against which a bulk edit can be confirmed.

## Approaches

- Edit each entry through its ordinary draft. This supports reviewing entries separately, but a partially completed operation can leave the taxonomy split across several drafts and publish actions.
- Build one draft containing all affected files. The existing worktree-less publish path can apply it atomically. Use this approach and refuse to start while an affected file belongs to another draft.

## Proposed decision

- `ListTerms` reads the locally synced published revision for a collection and a top-level string or list-of-string field. It counts each entry once per exact value, including singleton terms, and identifies affected entries with existing drafts. Keep autocomplete behavior independent. Report incomplete scans explicitly. JSON frontmatter and MDX entries can contribute counts and remain read-only.
- Preserve distinct spellings such as `Go` and `go`. `RenameTerm` accepts a destination absent from the published terms, including case-only renames. `MergeTerms` accepts one or more distinct sources and an existing destination. Reject empty destinations, missing sources and self-merges.
- When a list already contains the destination, keep its first occurrence and remove the sources and redundant destination occurrences. Otherwise replace the first matching source in place and remove subsequent matching sources. Preserve unrelated list members and their ordering. Preserve legacy scalar representations.
- Require the listed published revision. Under the site repository lock, recompute the affected paths and verify the revision and draft ownership. If the scan is incomplete, an affected path is claimed, or a patch or validation fails, leave all files and draft refs untouched. Report affected paths so the user can resolve the issue and retry.
- Stage all field patches in memory and make one local `gitsync.SaveDraft` call. Reuse the normal sync, publish, discard and conflict flow. If an affected path changes on the publish branch, discard the bulk draft and rerun the edit against a fresh listing. Single-entry keep-mine actions cannot review a bulk overwrite. Bulk edits also refuse multiline values that may contain comments. Published counts reflect the edit after publish. Publishing a taxonomy draft updates Git only. The single-entry Standard.site publishing path cannot represent this batch.
- Build `TermTable` and `MergeDialog` against the shared bridge. Screen wiring follows in the integration phase.

## Verification

Test exact counts, spelling variants, stale confirmation, draft-path collisions and atomic failure. Use YAML, TOML and JSON golden fixtures for frontmatter patching. Exercise the generated and fake bridges and keyboard confirmation. Run the repository suites and request a fresh review before requesting a merge.
