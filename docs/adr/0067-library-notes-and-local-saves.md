# 0067: Library notes and local-first Library writes

- Status: accepted (2026-11-27)
- Supersedes the immediate-push Library save behavior in ADR 0041; Reader synchronization is unchanged.

## Context

The Library needs portable notes and a persistent scratchpad that can be edited without network access. Saved items and notes share one account-wide repository, so immediate saved-item pushes would race local note edits on the same branch. Held main commits already provide durable local commits and explicit batched pushes.

## Decision

- Notes are Markdown files at `notes/<32-character-lowercase-hex-id>.md`, with YAML frontmatter version 1, immutable IDs, and UTC RFC3339 `created`/`updated` values. `scratchpad.md` is the ongoing scratchpad, identified by the reserved `scratchpad` ID and title.
- Tags are explicit frontmatter strings, trimmed and deduplicated case-insensitively. Unknown frontmatter is preserved when editing known fields. Each note has a blob revision, so unrelated Library edits do not stale an open document.
- Every Library write, including saved-item edits and notes, commits locally. `SyncLibrary` fetches first, compares held changes, and pushes them in one request when there is no conflict. Reader writes keep their existing behavior.
- A Library sync conflict is resolved by whole-file choice per path. The UI receives both file versions and must present explicit choices; a stale or incomplete choice set is rejected. Unconflicting local paths are retained, even when a conflicting path chooses the remote version.
- Unlinking a Library promotes the effective held local tip to the device-only branch before dropping the remote, so pending local files remain readable and subsequent writes build on them.
- Scratchpad extraction creates the note and appends its reference in one commit. The note records the operation ID, payload digest, and source in frontmatter so a retry after a lost response can return the same extraction.
- The desktop editor autosaves each note and the scratchpad after a 750 ms pause, serializes writes using the document revision, and reports pending buffers through the existing DirtyProvider close/navigation guard. Extraction pauses and drains that queue, then adopts the returned revision while preserving edits made during the request.

## Consequences

- Library saves work offline and reach the host only through explicit sync or another explicit publish flow.
- A host change to the same path blocks sync until the person chooses a complete local or remote file. The app never combines scratchpad prose automatically.
- Markdown files remain usable outside the app; stable IDs keep relative links intact when titles change.
- A malformed or unsupported document can be diagnosed without preventing healthy notes from loading. Unsupported versions remain read-only.
