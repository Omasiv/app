# 0022: Writing the schema back to its config file, preserving the rest

- Status: accepted (pressroom's writer and its round-trip tests pass unchanged)
- Date: 2026-12-17
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: ADR 0020 (reading the config), ADR 0021 (the inferred proposal the user saves), pressroom ADR 0006
  (frontmatter line patching, the same idea applied to entries)

## Context

A proposed schema (ADR 0021) is saved as `omasiv.yml`, and the user edits collections in the app and writes them
back. The file also holds things the app does not edit: comments, key order, the media settings, other keys. A writer
that re-encodes the whole file would reorder keys and drop comments on every save.

## Decision

1. **`WriteOmasiv(existing, collections, media)` returns the file with only its owned parts replaced.** The
   `collections:` block and the `media:` block are spliced into `existing` by line. Everything else stays byte for
   byte, including comments and key order. With no existing file, it writes a new one with the version line.
2. **Defaults are left out.** A label that is just the name, a `{slug}.md` filename and YAML frontmatter are not
   written, so the file stays short and matches what the reader would infer.
3. **The result must read back.** The writer's output is parsed again and compared with what was asked for. A
   mismatch is an error and nothing is written. Anchors and aliases in the replaced blocks are refused rather than
   copied.
4. **Single files are written by `FilesBlock`, and the view by `viewNode`,** in the same block-splicing way.
5. **The writer does not touch the filesystem.** `WriteOmasiv` returns bytes. The shell writes them through
   `core/repo`, so the write is a commit like any other edit.

## Consequences

- The user's file keeps its comments and layout across saves; only the blocks the app edits change.
- A file the writer cannot splice (for example, `collections:` written in an unusual flow style) is an error that
  names the block, not a silent rewrite.
- Writing `.pages.yml` and Decap configs back is not supported: those files are read-only here, and an edit to them
  is refused. Saving a proposal always writes `omasiv.yml`.

## Alternatives considered

- **Re-encode the whole file with yaml.v3.** Simpler, but it reorders keys and drops comments on every save.
  Rejected.
- **Write `.pages.yml` and Decap configs too.** Each has its own shape and its own tool that owns it; a write that
  Pages CMS or Decap then rewrites would fight the user. Deferred.

## Verification

- `go test ./schema`: the round-trip of a collections, view and media edit; comments and keys outside the blocks
  kept; defaults left out; a write that does not read back is refused.
