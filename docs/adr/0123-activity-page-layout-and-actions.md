# 0123: The Activity page is one column with a site filter, and each event records its action

- Status: accepted
- Date: 2026-12-19
- Deciders: Siddharth Mittal
- Supersedes: none. Amends ADR 0104 (decisions 2 and 5: the event's fields, and which runs collapse).
- Related: ADR 0104 (activity log), 0105 (layout registry), 0108 (target follows the window), 0111 (the split column is
  the page frame), 0116 (grouped site list), 0118 (page margins),
  [design](../superpowers/specs/2026-12-19-activity-page-design.md)

## Context

The Activity page is one plain list on every target (`Sites/ActivityView.swift`). On the Mac and iPad it does not match the site list's cards (ADR 0116).

`AppModel` logs adds, removals and fetches, all with the kind `sync`. `ActivityGroups` collapses neighbouring
successful `sync` events of one site, so a removal can disappear into "3 syncs of crona". The page cannot tell the
three apart except by their message text. A failure's error is cut to two lines, and no row leads anywhere.

## Decision

1. **The page stays in time order, newest first, grouped by day.** Failures are marked but not moved to the top.
2. **Each event records its action.** `ActivityEvent` gains an optional `action`: `add`, `remove` or `fetch`. `kind` is
   unchanged. An event from an older log has no action. It shows its saved message, and the text is not parsed.
3. **Only successful fetches collapse.** They must be neighbours, of one site, on one day. Adds, removals, failures and
   events with no action always have their own row.
4. **Rows act.** A row opens its site while the site is listed. A failure shows its full error. A failed fetch offers
   "Fetch again" while it is the site's newest event and the site is listed.
5. **Every target has one column.** The Mac and iPad show a card per day, in the site list's 900 pt column with its
   shared margins. The iPhone and every Duo posture show one full-width list. With one column everywhere, the page needs
   no entry in the layout registry (ADR 0105).
6. **The page filters by site**, from an icon button with a menu in the page's header. The system places the button (ADR
   0105, decision 5), so it moves to the side rail on the Duo's cover.
7. **A site's own activity uses the same rows**, without the filter and without opening the site.
8. **An event belongs to its site's current id.** Events logged before ADR 0109 hold the site's old, random id. They are
   matched through the retired record the site list keeps, when the log is read. The log file is not rewritten.

## Consequences

- A removal is always visible, and the page no longer depends on message text for new events.
- The log's format grows by one optional field. Existing logs load without a migration.
- Fetches logged before this change stop collapsing, because they have no action. They age out of the 1000-event log.
- A new kind of logged work must set its action, or add one, where it is recorded.
- Revisit trigger: save and publish events reach the log, or an event has enough detail to need its own page.

## Alternatives considered

- **Sites beside the activity on the open Duo in landscape**: built first, then removed. The product owner saw it on the
  Duo and preferred one column with the filter button.
- **A list beside an event detail on the open Duo**: a successful event has nothing more to show. Rejected.
- **Failures pinned on top**: failures that were since fixed would lead the page. Rejected.
- **New `kind` values instead of `action`**: an older app version could not decode them, and its whole log would fail
  to load. Rejected.
- **Reading the action from the message**: it breaks when the wording changes, and a failure's message is only the
  error. Rejected.

## Verification

Run 2026-12-19:

- `swift test`: OmasivKit 29 tests and OmasivUI 117 tests pass. `ActivityLogTests` loads logs with no action and with an
  unknown one. `ActivityGroupsTests` covers merging, the filter and when "Fetch again" shows. `ActivityRowTextTests`
  covers the wording.
- `xcodebuild` for macOS and for the iOS Simulator: BUILD SUCCEEDED.
- `swift-format lint --strict` on the changed files: 0 findings.

Not yet verified: how the page looks and behaves on screen, on any target. The product owner is checking this.
