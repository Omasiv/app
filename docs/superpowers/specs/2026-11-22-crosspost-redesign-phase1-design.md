# Cross-post redesign, phase 1: the model and the per-entry flow (design)

- Date: 2026-11-22. Status: proposed, awaiting approval.
- Source design: the Design canvas "Cross-posting, end to end" (boards `XC_*`, 32 boards, light and dark; the canvas notes say none was rendered).
- Builds on ADR 0056, 0057, 0058, 0059. Phase 2 (Outbox, bulk) is a separate design.

## Intent

One cross-post model people can hold in their head, applied to what exists today: a rule per collection, a status per destination per entry, one next action, and one list of destinations instead of a panel per destination. Phase 1 changes the interface and adds only the small core pieces the interface needs; it adds no queue.

## Goals

- **Rules in plain words**: Never / Ask me / Always, everywhere the app says Off / Ask / Auto. Stored values (`off`, `explicit`, `auto`) and files do not change (no migration).
- **One status per destination per entry**, as a word plus a mark (✓ ✕ !), never colour alone: Not posted, Will post, Posted, Signed out, Skipped, and the two states the design adds: Link not saved, and (derived in the panel) Too long and Needs a look (shortcodes).
- **The entry's panel** replaces the list inside the Cross-post… dialog: one card per destination with its status, the reason in a sentence, the link when there is one, and one next action (Open post, Sign in and retry, Save the link, Post to…, Edit and post…, Review and post…) plus Skip or Un-skip.
- **Publish** lists every destination whose rule is Always or Ask me, shows what will be sent (text, count against the limit, warnings), lets the user skip one or edit its text for this entry, and never waits on a cross-post.
- **Settings**: one list of cross-post destinations and one detail pane (account, what gets sent, rule per collection with its text, a preview), so a new destination is a row, not a panel.

## Non-goals (phase 2)

The Outbox, bulk select and bulk review, Catch up, Retry all, pacing, Stop, rate-limit handling, a persisted **Failed** status (a failed post is not remembered today; it shows once, as a notice after publish), the entry-list status column and filters, ⌘K bulk commands.

## Anti-goals

Sending anything the user did not see. A second copy of the rules in the interface (statuses come from the core). Colour as the only signal. An accent edge on Auto cards.

## Approaches considered

1. **Restyle in place**: keep four accordions and the dialog, swap the words. Cheapest, but it keeps a fifth destination as a fifth panel, which the design removes. Rejected.
2. **Descriptor table plus shared components (chosen)**: a `destinations.ts` table (id, name, icon, colour, what it sends, option fields, which dialog and preview to use) drives the list, detail pane, panel cards, publish rows and the post dialogs. This is the table ADR 0058 deferred. A new destination is one table entry plus its dialog.
3. **Generic core "destination" API** replacing the typed per-service calls. Cleaner on paper, but the Wails bindings need the typed calls and it touches every destination. Rejected for now.

## Design

**Words.** `ui/app/src/crosspost/words.ts`: `ruleWord(post)` (Never / Ask me / Always), `ruleSummary(post, collection)` ("Never sent", "Asks each time you publish", "Sent every time you publish"), `statusOf(dest, extra)` returning `{word, mark, tone, reason, action}`.

**Core additions (small).**
- `CrossDest.LinkUnsaved bool`: true when the post exists on the service (pending record) but the entry has no link; the state becomes "Link not saved", action "Save the link" (calls the existing post call, which writes only the link).
- `PublishOptions.CrosspostText map[string]string` (destination ID to text): replaces the collection's text for this publish for Bluesky, the fediverse and Micropub. Empty means the collection's text. dev.to ignores it (the whole entry).
- A per-destination publish preview so the publish dialog shows what will be sent: `PreviewCrosspost(siteID, ref) []CrossPreview{Dest, Text, Count, Limit, Warnings []string, Blocked string}` for the entry as it will be after publishing (the draft), using the same builders as posting. `Blocked` carries "signed out".

**Entry panel.** Cards in the entry screen where the replies panels sit today (the builder checks `XC_panel` for exact placement), a header "Cross-posts · {n posted, n needs you}", a banner when a draft is in progress ("Cross-posts use the published version until you publish again"), an offline banner. The Cross-post… button and ⌘K entry open and focus it. The old list dialog is deleted; the per-destination post dialogs stay.

**Publish dialog.** Rows from `PreviewCrosspost`: destination, account, rule, text in a box with count and bar, warning line (✕ N over the limit; ! signed out, with a Sign in action), Edit for this entry (an inline textarea; the result goes in `CrosspostText`), and a Skip toggle (the existing skip save). Over the limit or shortcode warnings block Publish only for that destination's row, never the publish itself.

**Settings.** `Settings > Open web` keeps the Publish section (Standard.site) as is. The Cross-post section becomes `CrossPostSettings`: a left list (icon, name, status pill: Signed in / Signed out / Off) and a detail pane: account strip (and Sign in), "What gets sent" (text destinations: the text per collection with value chips and preview as today; dev.to: draft or publish, tags, cover), a "When to post, per collection" group with a Never / Ask me / Always radio group per collection (arrow keys), Save and Turn off. One component; per-destination differences come from the descriptor.

## Order of work

1. Words and statuses (`words.ts`) with tests; vocabulary swept through the existing UI.
2. Core: `LinkUnsaved`, `CrosspostText`, `PreviewCrosspost`; bindings, bridge, adapter, fake bridge.
3. `destinations.ts` descriptor and the entry panel; delete the list dialog.
4. Publish dialog rows, editing and skip.
5. Settings list and detail pane replacing the four accordions.
6. ADR 0060, AGENTS.md, handoff.

## Left to the builder

Exact placement of the panel, the detail pane's responsive behaviour (the canvas stacks below 760px), icon art, copy for rarer states, focus order. Check each against the matching `XC_*` board (default state, plus pubover, pubout, nolink, sc, draft, off, settings).

## Risks

- `PreviewCrosspost` for an unsaved or draft entry must build from the draft, not the published file; if that is not cheap, the dialog uses the published text and says so.
- The Failed status needs persistence, so it stays out: users lose the reason a post failed once the notice closes until phase 2.
- The canvas boards were never rendered; some copy or layout may not survive real data.
