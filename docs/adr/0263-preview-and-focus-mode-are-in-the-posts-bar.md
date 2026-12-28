# 0263: Preview and Focus Mode are in the post's bar, and a list's row takes its post away

- Status: accepted
- Date: 2026-12-28
- Deciders: Siddharth Mittal (asked for both)
- Supersedes: point 1 of 0215 (a bar of three), and the part of its point 2 and of 0188 that puts Focus Mode in the ⋯ menu
- Related: 0181, 0186, 0215, 0216, 0222

## Context

Preview and Focus Mode were in the phone's ⋯ menu, two taps away while writing. A post could be deleted, and its draft
discarded, only from its own page or by selecting posts. Discarding the draft of a post that was never published left its
page open with an error, because the post was gone.

## Decision

1. **Preview (or Edit) and Focus Mode are buttons in the post's bar** on every device, and not in the ⋯ menu. On the phone and
   the Duo the bar is: the main action, Preview, Focus Mode, the post's sheet, ⋯. Focus Mode is disabled in the preview.
2. **A row in a collection's list offers one removal, by the post's state:** Delete… when it is published, Discard Draft when it has
   a draft, Keep the Post when a draft deletes it. It is in the row's menu, and in the phone's and the Duo's list also a swipe. It
   asks first, and does what the post's page does (ADR 0186).
3. **A post that is gone after an action closes its page:** a new post whose draft was discarded, and a post whose deletion was
   published. A discarded rename still opens the old post (ADR 0222).

## Consequences

- The phone's bar has up to five items beside Back. No title is in it, so they are expected to fit.
- The table on the Mac and the iPad has no swipe, because the system's table has none.
- Revisit trigger: the bar is too full on the smallest iPhone.

## Verification

`EntryRemovalTests` (what each state offers), the OmasivUI tests, and the iOS and Mac builds. The user checks the bar, the swipe and
discarding a new post on their devices.
