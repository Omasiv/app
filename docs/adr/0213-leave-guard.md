# 0213: Leaving a site page with unsaved edits asks first

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0192, 0201, 0202; Pressroom's `useLeaveGuard`

## Context

The site settings pages that edit a form (General, Collections and a collection's page, Media, Feed) keep the edits in the page until Save. Choosing another page in the sidebar, or going back on the phone, dropped them without a word. Pressroom's phone holds such a leave and asks "Discard your changes?".

## Decision

1. **The page says so.** A page with a form marks itself with `.leaveGuard(model, changed:)`, which keeps `AppModel.unsavedEdits` true while it has edits on screen, set again when it reappears and cleared when it goes.
2. **The sidebar asks.** On the Mac and the iPad, a sidebar choice made while `unsavedEdits` is true is held, and "Discard your changes?" offers Discard (go) or Keep Editing (stay).
3. **The phone's back asks.** A pushed page with edits swaps the system back button, and with it the back swipe, for one that asks the same. A page that edits its parent's unsaved form (a collection's page) passes `asksOnBack: false`: going back loses nothing.
4. There is no Save choice in the question: saving publishes, which the page's own button does.

## Consequences

- Edits on the guarded pages are not lost by a stray click.
- Leaving through another route (a link inside a page, closing the window) is not guarded.
- A new page with a form must add `.leaveGuard`.
- Revisit trigger: forms outside the site pages that need the same.

## Alternatives considered

- **Save on leave**: saving publishes to the site, too much to do without asking.
- **Keep edits per page across navigation**: forms would show stale edits after another device changed the site.

## Verification

The iOS and Mac builds and the UI tests; the guard itself is a visual check.
