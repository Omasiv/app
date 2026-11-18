# 0026: Editor banners and a review before publishing

- Status: accepted (2026-11-18)

## Context

The redesign (canvas boards S3 "Entry editor" and G3 "Publish review") shows the editor's states as banners and puts a review step between "Publish" and the push. Until now conflicts, "changed on another device" and read-only were loose paragraphs and Publish pushed at once.

## Decision

- **Core:** `Entry.ReadOnlyReason` ("JSON front matter" or "MDX file") and `GetDraftChanges(siteID, draft)`: the files a draft changes (added, changed or deleted, with size and whether the file is in Git LFS) and `Behind`, whether the publish branch, as last fetched, changed a file the draft touches since the draft began. It uses no network (`gitsync.Repo.DraftBehind`).
- **Banners** (`EntryBanners`, on `Notice` with an `actions` slot), top to bottom: conflict (Compare, Start again from published, Keep mine), offline, updated from another device, read-only with its reason.
  - Keep mine restarts the draft on the current publish branch (`RestartDraft`, as the conflict dialog does); Start again from published discards the draft. Both wait while there are unsaved changes.
  - "Keep editing this one" after another device saved a newer draft is a confirmed overwrite, not a merge (ADR 0002): the editor rebases onto the newer draft and the next save makes the draft equal to what the user sees. On a published entry that changed, it just lets the user carry on and save a draft on top.
  - Offline is `navigator.onLine`. The banner says saving and publishing need a connection; there is no write queue (see below).
- **Publish review** (`PublishReview`, on `Dialog`): a card per changed entry with a field diff and a body line diff (`diffFields`, `diffLines`: in-repo LCS, two lines of context, "N unchanged lines" gaps, a plain replace above 4 million cell comparisons so a huge body never hangs the window), a card per other file with its size, warnings (`Entry.warnings`, and a note when the draft is behind), the atproto opt-in, `⌘↵`, then push → deploy → live steps from `useDeployStatus`. A path conflict closes it and opens the conflict dialog; a stale draft closes it and the editor offers Reload.
- Entries only. Single-file drafts and Drafts rows without a collection still publish directly.

## Left out on purpose

- Offline write queue ("3 queued", Retry) and a commit message field: the core has neither.
- "Post to Bluesky after deploy": Bluesky posting stays its own dialog after publishing.
- Link, heading and description-length checks ("2 things to check" in the design): they come with the Health screen.

## Consequences

- `ui/app` depends on `@pressroom/components` and `@tamagui/core` 3.3.1 (the same pin).
- Tests that publish go through the review (`test/support/review.ts`).
