# 0020: Entry operations, history and deploy status

- Status: accepted (2026-11-17)

## Context

Editing entries isn't enough: people need to delete, rename, move and copy them, see and restore older versions, forget a site on a device, and know whether a publish actually went live.

## Decision

**Delete, rename/move and duplicate are drafts.** Each starts a draft branch like an edit (ADR 0002), so it can be reviewed, discarded and published the same way.

- **Delete** is a draft whose change removes the entry's files. A page bundle (an `index.*` in its own folder) is removed with its whole folder.
- **Rename or move** removes the old path and writes the new one in one draft named after the new path. A bundle keeps its form, `<collection>/<slug>/<index name>`, and moves all its files. Other entries take the target collection's file name pattern. Links to the old address are not rewritten.
- A Hugo section index (`_index.*`) is not moved or duplicated: it belongs to its section's folder. Deleting it removes only that file.
- **Duplicate** copies the entry (from its draft, if it has one) to a new slug as a new entry, without its atproto link.
- Delete and move need the entry to have no other draft (`ConflictHasDraft`). While one is pending, the entry is shown as on the publish branch, read-only, marked `pending: "delete" | "move"`, with `movedTo` for a move. Drafts carry an `action` (edit, create, delete, move).
- **Publishing a delete deletes the entry's Standard.site document** when it had one and no file still names it, so a move keeps its record (atproto outcome `"deleted"`).

**History and deploy status ask GitHub.** Clones are shallow, so there is no local history.

- `EntryHistory` lists the publish branch's commits touching the entry through GitHub's commits API (up to 50). `GetEntryAt` reads an old version with git: `gitsync.FetchFile` now fetches a commit the clone never saw (depth 1, same blob filter) before reading. `RestoreEntry` saves that version to the entry's draft; a bundle's other files are not restored.
- `DeployStatus` combines commit statuses (Netlify, Vercel, Cloudflare Pages post these) and check runs (GitHub Actions) on a commit. The worst state wins: failure > pending > success; neutral and skipped don't count. The UI polls after a publish until it settles.
- The GitHub App needs read access to **Checks** and **Commit statuses**. Without it the API answers 403, and the status says which permission is missing instead of failing. A rate limit (403 with no requests left, or 429) is reported as such, not as a missing permission.
- Sites on other hosts report that history and deploy status need GitHub for now.

**Remove a site** forgets it on this device only: its entry in the sites file and its local clone. Nothing on the host changes. Work already waiting on the clone stops with "not found" instead of recreating it.

## Consequences

- History needs the network and a GitHub sign-in that can read the repository (public repositories also work signed out, within GitHub's rate limits).
- Restoring an entry that was moved restores the content at its current path; history follows the path, not renames.
