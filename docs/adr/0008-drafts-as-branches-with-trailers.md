# 0008: Drafts are branches, described by commit trailers

- Status: accepted
- Date: 2026-12-16
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: pressroom ADR 0002, ADR 0005, ADR 0032; `docs/design/old-gitsync-review.md`
  (section "Business logic in git trailers")

## Context

A draft is an unpublished entry. The old design stored each draft as a branch and wrote
draft metadata into commit trailers, so a draft could be read, published and recovered
from another device without any app state. That is a strength. The review also warned that
product state should not spread into refs and scans of history.

## Decision

- Each draft is a branch `<prefix>/drafts/<collection>/<slug>`. The prefix is configurable.
- Each draft commit carries two trailers: `Draft-Base:` (the publish-branch commit the draft
  started from) and `Draft-Touched:` (the paths the draft changes). Publish reads these
  instead of walking history.
- Saves are local commits on a local ref. Sync fast-forwards the remote draft branch in
  one push (ADR 0007).
- Publish squashes the touched paths onto the latest publish branch and deletes the draft
  branch in one atomic push.
- No other product state is written into refs or trailers. Trailers record only what
  publish needs.

## Consequences

- Drafts survive reinstalling the app and work on another device.
- Refs and trailers are part of the site's on-disk format. Changing them later needs a
  migration, so the trailer names are fixed now.
- Hosts that build every branch build drafts too (see ADR 0003).

## Alternatives considered

- **Drafts stored only in the app's database**: rejected; drafts would not be on the other
  device and the site would not be self-describing.
- **Drafts as files in a `drafts/` folder on the publish branch**: rejected; it would
  publish drafts with every build and conflict with the publish branch's history.

## Verification

- Tests that a draft published from a clone with blob filter and full history produces the
  same tree as the expected squash.
- A golden test for the trailer format.
