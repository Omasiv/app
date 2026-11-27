# Library notes and scratchpad

Status: approved by the user on 2026-11-27. M7 foundation before maps. Scope: docs/m7.md.

## Intent

Capture thoughts in one ongoing scratchpad and extract reusable, independent Library notes. Notes remain readable without the app and later become map sources through links and tags. No graph UI, site publishing conversion, or MCP work in this increment.

## Approaches

The user selected notes-first rather than maps-first, and one Markdown file with YAML frontmatter per note rather than a directory with separate metadata. This keeps prose and metadata portable while requiring preservation-aware frontmatter edits.

## Storage

Use the existing account-wide Library repository, device-only or remotely attached, without a checkout. Store notes as notes/<random-stable-id>.md and the ongoing scratchpad as scratchpad.md. Titles do not determine filenames. Reserve version, id, title, tags, created, and updated frontmatter fields for notes; use UTC RFC3339 timestamps and version 1. Preserve unknown fields, comments, formatting, and unchanged bytes with the existing frontmatter patch facilities. Body-only updates must not reserialize all metadata. The scratchpad uses the same document conventions, a reserved ID, and a fixed title; it is not an ordinary deletable note.

IDs are random, immutable, and path-safe; generate them in core. Reject path traversal and duplicate IDs. List ordering is updated descending, then ID. Malformed individual notes produce visible diagnostics without hiding valid notes; opening a malformed note does not overwrite it. Unsupported versions are read-only errors. Missing scratchpad reads as an empty document and is created on first edit.

Tags are explicit frontmatter strings, trimmed, deduplicated case-insensitively with first spelling retained; empty tags are removed. Filtering is case-insensitive exact matching. No inline hashtag inference. Notes have ordinary Markdown relative links. Stable filenames preserve note-to-note links across title changes. Existing saved-item directories can be referenced using relative paths; public site URLs remain ordinary URLs. Site identity and move tracking are future maps design work.

## Saves and synchronization

Proposal: make Library writes local-first as a repository-wide policy, using the existing held-main mechanism for attached Libraries. This avoids mixing immediate saved-item pushes with local note commits on one branch. Reader storage remains unchanged. All Library writers must be audited, including saved items and attach/unlink flows.

Local note/scratchpad saves never fetch or push. SyncLibrary must fetch, compare, and push pending Library changes, preserving held work on failure. Existing held-main conflict handling should be exposed through Library-specific status and explicit resolution. Proposal: show a local/remote comparison and require a whole-file choice per conflicting path; allow exporting either version before choosing. Do not auto-combine scratchpad text; never silently overwrite a remote change. No merge/rebase engine. Attach must include pending local state; unlink must retain it; replacing/removing a Library with pending changes requires the existing destructive-action flow to show those changes.

Use document blob revision preconditions (not the whole Library commit, so unrelated writes do not conflict) on edits and extraction to reject stale writes, including concurrent windows or overlapping autosaves. No-op saves create no commit. Editor autosave is debounced 750 ms, serialized per document, and flushes on blur and in-app navigation. A failed save retains the editor buffer with retry and visible unsaved state; navigation must not discard it. App-close handling must use the shell's existing lifecycle pattern and cannot claim success until durable persistence is acknowledged.

## Notes and scratchpad interactions

Library offers saved items, notes, and its persistent scratchpad within existing navigation conventions. Notes support create, open, edit title/body/tags, filter/search title/body/tags, and confirmed deletion. Reuse the Markdown editor and shared UI components. Register shortcuts through ui/commands and addresses through shell routes. Search is local to loaded Library content; no network or embeddings.

Extracting a selected scratchpad passage copies the exact Markdown substring into a new note and appends a relative Markdown link in an extracted-notes section at the end of the scratchpad. This avoids inserting generated markup inside a selected link, list item, or code fence. An unclosed trailing code fence must be detected and extraction blocked with an actionable message, without changing either document. The original substring remains byte-identical. Selection offsets refer to the editor's current document; submit the current scratchpad body and its persisted base revision together so unflushed edits are included. Core validates the range and expected selected text. Creation of the note and update of the scratchpad happen in one tree commit: both succeed or neither does. The caller supplies an operation ID so retry after a lost response returns the same result without creating duplicate notes or links. Persist the operation ID and source reference in the new note's frontmatter. An extracted note starts with a user-supplied title, defaulting to Untitled note, and empty tags; it links back to ../scratchpad.md. This provenance goes in frontmatter so the extracted body stays exact.

Deleting a note leaves inbound Markdown links intact; broken references remain visible instead of silently deleting other content. Deletion cannot discard an unsaved editor buffer without confirmation. There is no scratchpad reset action in this increment.

## Technical boundaries and validation

Core document parsing/patching and extraction belong in a focused core package, orchestrated by core/api with existing Library locking and object database writes. API changes update generated bindings, bridge types, desktop adapter, and fake bridge together. Shared UI never imports Wails. No large dependency is needed for this foundation.

Tests cover golden frontmatter preservation, Unicode selection offsets across JS/Go, stale revisions, extraction atomicity/idempotency, malformed notes, local-only saves with zero HTTP requests, sync divergence, attach/unlink with pending work, and UI recovery after save failure/navigation. Use in-process git fixtures, never real services. Finish with UI/type checks, relevant Go tests, vet, formatting, and CGO_ENABLED=0 core/mobile smoke build.

An ADR must record the Library local-first policy and Markdown note format when the design is approved. Implementation details left to the builder include component decomposition, error names, and precise API signatures; the implementation plan must lock those down.

## Builder review

A fresh reviewer identified conflict resolution policy, safe link placement for arbitrary selections, and revision scope. The design now proposes explicit whole-file conflict choices with export, appending extraction links outside selected Markdown structures, and document-scoped revisions.

## Calls proposed by the author

Repository-wide local-first Library writes; 750 ms autosave debounce; tag normalization; revision preconditions and persisted extraction operation IDs; malformed-document diagnostics; note deletion preserving inbound links. These are proposals for review, not prior user decisions.
