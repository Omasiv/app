# File Attachments Implementation Plan

> **For agentic workers:** Use superpowers:executing-plans or superpowers:subagent-driven-development to implement this plan task by task. Steps use checkbox syntax for tracking.

**Goal:** Upload, browse and link common downloadable files from Media and the Markdown editor.

**Architecture:** Add an optional attachment flag to the existing upload requests. Validate file payloads before passing them through the existing Git and S3 write paths. Reuse the existing draft-aware picker and upload queue.

**Tech Stack:** Go, React, CodeMirror, Wails bindings.

**Spec:** [File attachments design](../specs/2026-11-20-file-attachments-design.md)

## Global constraints

Pure Go core, no new dependencies, existing credentials and storage targets, 20 MiB ceiling, PDF/TXT/CSV/ZIP allowlist.

## Review focus

- An invalid file must not create a draft, commit or object.
- A collision must not overwrite a file or bypass an LFS rule on the final path.
- A failed upload must not insert a link. A retry must only insert after success.
- A draft must not link a file available only in another unpublished draft.
- Markdown punctuation in filenames and URLs must preserve the destination and display label.

### Task 1 — Core transport and contracts

- [ ] Add a bounded attachment validator beside `core/media/process.go` returning the existing processed payload type with unchanged bytes, MIME and canonical extension. Cover empty, oversized, uppercase extension, mismatched file content and unsupported format.
- [ ] Add `Attachment bool` with JSON key `attachment,omitempty` to `MediaUpload` and `MediaFileUpload` in `core/api/media.go` and `core/api/media_upload.go`. Route only explicit attachments through the validator. Preserve the existing image path and check the resolved Git filename against LFS before writing.
- [ ] Extend fixtures in `core/api/media_test.go` to exercise draft publish/discard, standalone upload, filename collision, LFS refusal, and S3 MIME and byte preservation. Assert rejected uploads leave no writes and image callers still reject non-images.
- [ ] Run `pnpm bindings`. Add `attachment?: boolean` to the matching requests in `ui/bridge`, forward it in `desktop/frontend/src/bridge/wails.ts`, and mirror supported behavior in the fake bridge under `ui/app/test/support/`.
- [ ] Run `go test ./core/media ./core/api` and `CGO_ENABLED=0 go build ./core/... ./tools/gomobile-smoke/`. Commit the core and bridge changes together when verified.

### Task 2 — Media and editor flows

- [ ] Extend `ui/app/src/media/UploadFlow.tsx` and `MediaLibrary.tsx` with an Add files action using the existing target selection, progress and retry flow. Carry the attachment flag through retry and show per-file errors.
- [ ] Extend `ui/app/src/media/MediaPicker.tsx` with an optional file mode, defaulting to images. Keep the version and draft eligibility checks for file rows and use existing inventory URLs.
- [ ] Wire attachment actions through `ui/app/src/content/EntryScreen.tsx` and `ui/editor/src/editor/MarkdownEditor.tsx`. Reuse the entry upload queue and insert the escaped Markdown link after successful upload or selection. Keep the cursor location mapped through intervening edits and preserve the existing image commands.
- [ ] Add flow coverage under `ui/app/test/` and editor coverage under `ui/editor/test/` for retry, cross-draft exclusion, link punctuation, picker insertion and the existing image flow.
- [ ] Run `pnpm typecheck`, `pnpm test:ui` and `pnpm build:frontend`. In the desktop app, upload a PDF from Media, attach and discard a TXT from an entry, and link an existing CSV. Record the shipped behavior in the next ADR and update the plan's media row before committing.
