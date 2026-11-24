# 0062: Hold publish-branch writes until Push changes or Publish

- Status: accepted (2026-11-22); built.
- Changes ADR 0013 (direct edits), ADR 0032 (settings writes stay immediate), ADR 0050 (marker per save).
- Spec: `docs/superpowers/specs/2026-11-22-held-publish-branch-design.md`. Plan: `docs/superpowers/plans/2026-11-22-held-publish-branch.md`.

## Context

Most sites build and deploy from the publish branch through CI (GitHub Actions, Cloudflare Pages, Netlify). Every direct write to that branch was pushed at once (`CommitToMain` → `pushLoop`): a direct save, a settings save, a media commit, a link written back after a cross-post. Each push started a build. Fixing typos in three posts and changing one SEO setting meant four builds, and only the last mattered. CI runs once per push, not per commit, so the fix is fewer pushes, chosen by the user.

A "local checkout mode" (system git on a folder the user already has) was considered and dropped here: avoiding the builds was the only need behind it. It was later built for a different need (ADR 0063).

## Decision

- **`gitsync.Options.HoldMain`.** On (site repositories), `CommitToMain` commits on a local tip of the publish branch and touches no network, like a draft save (ADR 0032). The local tip is `refs/pressroom/main/local`, the host tip it was built on `refs/pressroom/main/synced`. They live outside `refs/pressroom/local/`, so `PushDrafts` (Sync) never pushes them. Library and Reader repositories keep immediate writes.
- **Readers see held work.** `MainRev` is the effective tip (held, else fetched); `RemoteMainRev` is the host's. New drafts, `RestartDraft`, `KeepMine` and `DraftBehind` build on the effective tip.
- **Every fetch rebases held work** onto the new host tip, so other devices' changes show under it. A held commit whose paths also changed on the host stops the rebase and is marked blocked.
- **Held commits go out in one push**, only when asked: `PushMain` (API `PushHeld`, the Push changes pill) or a `Publish`, whose push carries them under the squash commit. If the host moved they are replayed onto it; a clash refuses the push (tagged conflict) and marks the clashing commits. `ResolveHeld(rev, "mine"|"theirs")` settles one: mine writes it over the host's version at the next push, theirs discards it. `DiscardHeld(rev|"all")` throws held work away; dropping one is refused while a later held commit changes the same path.
- **Quiet commits.** Links written back after a cross-post or Standard.site document (`Change.Quiet`) wait like the rest but are not counted on the pill (`SiteSummary.held`) or in the quit nudge. They are counted in `QueueCount`, so removing a site still warns.
- **Deploy marker per push.** `SaveDirect` no longer writes the marker; `PushMain` adds a fresh token to the last held commit, and Publish writes one in its squash commit. Deploy status follows the build.
- **Offline publish requests** record the newest held change when asked (`publishRequest.HeldUpto`, `gitsync.HeldNone` if none) and carry only those when they run.
- **Rewritten hashes.** Replays and discards record old → new under `refs/pressroom/main/map/`, used to resolve `HeldUpto`. A draft's conflict check keeps the commit it started from, which is still in the object database.
- **Interface.** A Push changes (N) pill beside the sync status opens Waiting to push: rows with Discard, a quiet section, Keep mine / Use theirs for clashes, Discard all (asks first), and Push ("Starts one build"; disabled offline). Save & publish works offline and says the change is not on the site yet. The publish review says "Also pushes N waiting changes". Removing a site and closing the window warn about changes not pushed. Push changes is in the palette.

## Consequences

- One build per decision; direct and settings saves work offline.
- Held work lives only on this device until pushed. Another device doesn't see it.
- A clash with another device surfaces at push time, not save time.
- Each fetch with held work does a small local rebuild.
- Quiet links alone don't trigger the quit nudge, so a link written back after a cross-post can stay on the device until the next Push changes or Publish (which always carry it). Until then another device doesn't see the record in the entry's frontmatter.
- A held clash during Publish is its own conflict kind (`held`): the publish stops and says to settle it in Push changes. A host that already has a held commit's exact content is not a clash.
- While a clash is unresolved, nothing is rebased: readers see the site as it was before the other device's change.
- Not done: a per-site "push at once" setting (add it if a site without CI asks); a toast after each settings save (the pill shows instead); `LinkPending` after a link write-back now only happens on a local write failure, which no test reaches.
