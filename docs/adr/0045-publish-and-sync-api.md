# 0045: The publish and sync API: sending drafts to origin, and choosing sides

- Status: accepted (tested against a real origin with two clones over the in-process git server)
- Date: 2026-12-17
- Related: ADR 0006 (path-scoped conflicts, one side per path), ADR 0013 (sync replays by path), ADR 0007 (leased
  updates), ADR 0008 (drafts as branches), ADR 0044 (local writes; this is the step that pushes)

## Context

Local edits (ADR 0044) stay on the device until a draft is published or synced. Publish and sync are the first
operations that push to origin, and they can need the author's choice: when a path changed on both sides, the core
refuses to pick one and returns both versions. Until now the conflict detail carried only paths, so a shell could not
show the author what it was choosing between.

## Decision

1. **`Publish(dir, branch, prefix, username, token, draft, message, expectTip, resolveJSON, name, email)`** squashes
   the draft onto the publish branch and deletes it in one push. Value is the new publish commit.
   - `expectTip` is the draft tip the caller read (`wire.Draft.Tip`, or `Saved.Rev`). If the draft has moved since, the
     result is `draftMoved` and nothing is published. An empty value means no check.
   - `resolveJSON` is an object from path to `"mine"` or `"theirs"`. Mine is the draft's version, theirs the publish
     branch's. Paths that do not conflict need no entry.
2. **`Sync(dir, branch, prefix, username, token, resolveJSON, name, email)`** sends every local draft in one push, as
   the core already does. `resolveJSON` is an object from draft name to such a path object. For sync, theirs is origin's
   copy of the draft.
3. **Conflicts carry both versions.** `conflict` and `syncConflict` now return, in `DetailJSON`, each path with `mine`
   and `theirs`. A version has `exists`, `binary`, `size` and `text`. Text is sent up to 64 KiB and cut on a character
   boundary, with `truncated` set. Binary content (a NUL byte, or bytes that are not UTF-8) is not sent as text. This
   changes the earlier shape, which listed paths only; no shell consumed it yet.
4. **A refused publish or sync writes nothing**, to origin or locally. Publish with a conflict leaves the draft and the
   publish branch as they were.
5. **Credentials are required** for both: they fetch and push.
6. **New codes:** `draftMoved`. Bad side names or a malformed tip are `invalid`.
7. **`wire.Draft` gains `tip`**, the draft's latest commit, which `Publish` uses as `expectTip`.

## Consequences

- A shell can show a conflict and the author's choice before anything is pushed, and a publish that loses the choice
  is a value, not a surprise.
- The shell has to send choices for every conflicting path. A missing choice is a conflict again, not a guess.
- Publish takes the path's whole file, not a line. Front matter and body are one version, as ADR 0006 states.
- Sync's replay and ADR 0013's clash rule are unchanged; only the detail returned to the shell is new.

## Not included

- **Override** (`PublishOptions.Override`): the caller's edited content for a conflicting path. It needs an editor for
  merging the two versions, which is the shell's, so it waits for that screen.
- **Retrying a publish that lost a race** is the core's job already; the shell sees only the final result.
- **Pushing without a draft** (publishing the publish branch itself) and **deleting a draft on origin** outside discard
  are not exposed here.

## Verification

`go test ./bridge` (publish and sync tests use two clones of one origin):

- a published draft lands on origin, read back from a fresh clone, and the draft is gone;
- two clones edit the same entry; the second publish is a `conflict` with the entry's path and both versions, origin is
  unchanged by the refused publish, and choosing `mine` publishes the draft's text;
- a publish with a moved draft tip is `draftMoved`;
- a short tip and an unknown side name are `invalid`;
- a sync sends the draft, which a second device sees after fetching;
- two devices diverge on one entry: the second sync is `syncConflict` with both versions, and a choice sends it.

`go test ./cmd/gen-swift` passes against the regenerated models, which also parse.
