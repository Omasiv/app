# 0013: Publish, discard and conflicts

- Status: accepted (2026-11-17)

## Decision

**Publish is pinned to the draft the user saw.** `Publish(name, rev)` fetches, refuses with a *stale* conflict if the draft's tip is no longer `rev`, refuses with a *path* conflict if the publish branch changed a file the draft touches (since the draft's `Draft-Base`), and otherwise squashes the draft's touched files onto the current publish branch as one commit. The publish-branch update and the draft deletion go in one atomic push, each leased on the value it was built on (ADR 0005), so a failed or refused push changes neither ref.

**Discard is leased.** `DiscardDraft(name, rev)` deletes the draft branch only if it is still at `rev`; otherwise it is a stale conflict. A missing draft is not found.

**Conflicts are resolved by choosing a whole version, never by merging** (ADR 0002). After a path conflict the interface shows the published version and the draft side by side:
- *Keep my draft* calls `RestartDraft(name, rev)`: one commit on the current publish branch holding the draft's touched files exactly as they are at `rev`, with a fresh `Draft-Base`, pushed to the draft branch leased on `rev`. It also takes the publish-branch revision of the version the dialog showed (`seenMain`); if the file changed there again since, it is a path conflict and the dialog shows the newer version, so another device's publish is never replaced unseen. This rewrites the draft branch (not a fast-forward), so a host that protects draft branches against force pushes refuses it. The user then publishes as usual.
- *Use the published version* discards the draft.

A stale conflict is not a choice: the user reloads, as with a stale save (ADR 0011). A draft that vanished (published or discarded elsewhere) is also stale for Publish and Restart; Discard reports it as not found.

**Conflict kinds cross the bridge as a tag.** Errors reach the interface only as text, so `api.ConflictError` (which wraps `ErrConflict`) ends its message with `[conflict:<kind>:<path>]`, kind `stale`, `path` or `has-draft`. `@pressroom/bridge` reads it with `conflictOf` and strips it for display with `errorText`. The interface never matches prose.

**Direct edits.** `SaveDirect` commits an edit straight to the publish branch (`CommitToMain` with the base the user opened), patching only changed lines as `SaveDraft` does. It is refused for new entries (they start as drafts), for read-only entries, and with a `has-draft` conflict while any draft touches the entry, so a direct edit can never silently diverge from a pending draft. The interface asks once per session before the first direct save.

**Background sync.** The interface syncs on opening a site, every five minutes, on window focus and when the network comes back. It skips while a save or publish is in flight or the window is hidden, and never runs two syncs at once. After a sync, lists re-fetch in place (open dialogs and filters stay). An open entry is checked: a draft by its tip, a published entry by its content, because its base is the whole branch's revision and moves with any commit. If it changed, a clean screen reloads quietly and a dirty one keeps its text and shows "changed on another device" with Reload. The next save of such an entry is a conflict as before. A sync never unmounts a dirty entry: if the new config drops its collection or cannot be read, the open screen keeps the collection it had and the error is shown.

## Consequences

- Every write that replaces or removes a ref is leased on what the user last saw; there is no path that overwrites another device's work.
- Deleting and renaming entries, and media (M5b), are separate plans.
- The fake bridge mirrors these rules (`publish`, `discardDraft`, `restartDraft`, `saveDirect`, `getPublished`, tagged conflicts) and offers `editMainElsewhere` / `editDraftElsewhere` for screen tests.
