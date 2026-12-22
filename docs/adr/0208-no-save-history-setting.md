# 0208: No "how saves are kept" setting

- Status: accepted
- Date: 2026-12-22
- Deciders: the user ("drop it")
- Supersedes: none
- Related: 0008 (publish and its atomic push), 0045 (publishing a draft), 0192 (the settings pages, which left this
  open); Pressroom `ui/app/src/settings/SaveHistory.tsx`, its ADR 0032 (local-first saves)

## Context

Pressroom has a per-site, per-device choice of how saves are kept: every save a commit, or one commit per sync, where
unsent saves replace each other. There, saves become the site's lasting history, so the choice shapes what a file's
history shows. ADR 0192 left the same setting open for later.

In Omasiv, a save is a commit on the post's draft branch. Publishing squashes the whole draft into one commit on the
publish branch and deletes the draft branch. The site's history is therefore already one commit per publish, whatever
the saves were; per-save commits live only on draft branches until the post is published.

## Decision

The setting is not built. The settings pages of ADR 0192 are complete without it.

## Consequences

- No mode to explain, and no change to the save path or to the save calls.
- Draft branches keep one commit per save until publish. If they ever need to be thinner (on a host that counts
  them, say), a later ADR can fold unsent saves; the publish branch is unaffected either way.

## Alternatives considered

- **Build Pressroom's two modes.** They would only change how many commits short-lived draft branches carry.
  Rejected as a setting with no lasting effect.
- **Show a post's publish history instead.** A different feature, not a replacement for this setting; it would need
  its own plan.
