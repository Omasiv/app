# 0065: Copying an entry between sites (first slice)

- Status: accepted
- Date: 2026-12-17
- Related: ADR 0055 (drafts and the publish branch), ADR 0061 (a base check on edits). In pressroom: `core/sitecopy/`
  (mapping, references, model), `core/api/sitecopy_prepare.go`, `sitecopy_review.go`, `sitecopy_create.go`,
  `sitecopy_receipts.go`, `sitecopy_storage.go`, and the design spec `docs/superpowers/specs/2026-11-29-site-copy-navigation-design.md`.

## Context

An author copies an entry from one site into a collection of another: a post becomes a note, say. Pressroom does this in
three steps, each with its own guard: a review (`prepare`) that reads both sites and writes nothing; a `review` that checks
the author's choices; and a `create` that records the copy as a draft, guarded by a signed review token and a receipt so
a retry after a lost reply cannot copy twice. A copy also moves the images and files the entry uses, and rewrites the
references between entries.

That is about 4,900 lines of pressroom core code, plus the UI. Omasiv takes it in slices. This is the first.

## Decision

1. **This slice copies entries whose values are plain.** Text, numbers, dates, lists of those, and the body. An entry with
   an image, a file, a relation, a reference, an object field, an image in its Markdown, or a relative link to a path on
   the source site is **blocked**. The review names the field, and `create` refuses the copy with `invalid`. Nothing is
   written. Media transfer and reference rewriting are the next slices.
2. **Two steps, both over one snapshot per site.** `Prepare` reviews a copy and writes nothing: it returns the source
   fields, the destination fields, the suggested mappings (same name, compatible type; body to body), the values those
   mappings give, and the diagnostics. `Create` records the draft.
3. **Mappings are by field name.** A mapping names one top-level source field and one top-level destination field. The
   body maps only to the body. Nothing is guessed across names: a destination `summary` is not filled from a source
   `description` unless the author maps them.
4. **The review is checked, not trusted.** `Create` reads the source entry again and compares its revision, the
   destination's revision and the entry's base with the review. Any difference is `stale`, and the author reviews again. It
   also re-runs the blockers, so a forged review cannot copy a blocked entry.
5. **Writes go through `content.New`.** The draft starts from the destination collection's file pattern and slug, and
   the content layer's path checks apply. A slug already taken on the publish branch or in a draft is refused, and nothing
   is written. The author's destination values win over mapped values. A value for a field the destination does not have
   is `invalid`.
6. **Two sites in one call.** The bridge takes both sites' folders and credentials, as the review and the copy need both.
   The same folder for both sides is `invalid`.
7. **Not in this slice:**
   - **Retries.** Pressroom's receipts make a retry after a lost reply return the same draft. Here a retry finds the draft
     already there and is refused as a taken slug. It cannot copy twice, but it does not return the first result. A
     receipt is the next slice.
   - **Review tokens.** The review is checked by revision (point 4), not by a signed token.
   - **Media, references, storage targets and canonical links.**
   - **Multi-collection copies, and entries that are drafts only.** The source entry is read as the snapshot shows it, so a
     draft's version of it is what gets copied.

## Consequences

- A copy never writes a half-copied entry: it is one draft, or nothing.
- An entry with an image cannot be copied yet. An author who wants it copied must remove the image first. This is
  deliberate until media transfer exists.
- The source site is never changed.

## Verification

- `go test ./sitecopy`: a review suggests the same-named and body mappings, leaves out a field with no source, and writes
  nothing to the destination; a copy records one draft in the destination with the mapped values, the body and the author's
  value, and leaves the source unchanged; an image in a body and a relative link are blocked and refused; external links
  are not blocked; a destination that has moved since the review is `stale`; a slug the destination already has is refused
  and writes nothing.
- `go test ./bridge -run SiteCopy`: a review over two sites returns the revisions and non-null lists; the same folder for
  both sides is `invalid`.
