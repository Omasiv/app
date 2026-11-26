# 0060: Cross-post model

- Status: accepted (2026-11-22); phases 1 and 2 built (Outbox, bulk and Catch up are in ADR 0061).
- Builds on ADR 0056, 0057, 0058, 0059.
- Spec: `docs/superpowers/specs/2026-11-22-crosspost-redesign-phase1-design.md`. Visual source: the Design canvas boards `XC_*`.

## Context

Cross-posting had four panels in settings, a dialog to post by hand, and a "Also goes to" line in Publish. The words (Off / Ask / Auto) did not say what happens, and there was no single place to see where an entry stood.

## Decision

**Words.** Rules read Never / Ask me / Always everywhere. Stored values stay `off`, `explicit`, `auto`; no migration (`ui/app/src/crosspost/words.ts`).

**One status per destination per entry**, a word plus a mark (✓ ✕ !): Not posted, Will post (only while changes are unpublished), Posted, Signed out, Skipped, Link not saved, Too long, Needs a look. Each has a reason and one next action (`statusOf`). A failed post is not remembered, so Failed is still a one-time notice.

**Entry.** A **Cross-post** pill in the entry header (with a count of what needs attention; also "Cross-posts…" in More actions) opens a modal with one card per destination (`CrossPostCards`) and the fediverse replies. It replaced the Cross-post… dialog; the per-destination post dialogs stay. A persistent panel above the editor and an inspector tab were tried and dropped: the panel took the screen, the tab was not discoverable.

**Publish.** The dialog lists every Always and Ask me destination with the text, its count, Edit for this entry and a skip switch (`CrossPublishRows`). Ask me rows are off until ticked. A warning (over the limit, signed out, shortcodes) never blocks the publish.

**Settings.** One list of destinations and a detail pane (`CrossPostSettings`, items built in `OpenWeb`). A fifth destination is one more item.

**Core.** `CrossDest.LinkUnsaved`; `PublishOptions.CrosspostText` (text per destination for this publish) and `CrosspostAsk` (Ask me destinations to post with it); `PreviewCrosspost` (what a draft would send, from the draft's tree, no network); `CountCrosspostText` (a text counted by a destination's rules, so the interface never re-implements counting). `crossDest` gained `preview` and `post` takes a text.

## Left for phase 2

The Outbox (persistent queue, pacing, Stop, rate limits, retry without double posts), bulk select and review, Catch up, a persisted Failed status, the entry-list status column and filters, and ⌘K bulk commands.

## Known gaps

Signed out is known locally only after a failed post or an explicit sign-out; the fediverse limit uses the default 500 in previews (the instance's needs the network); a text over the limit is only possible when edited, since built text is cut to the limit.
