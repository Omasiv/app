# 0186: A post's bar has Publish, its ⋯ menu, and the reading controls

- Status: accepted
- Date: 2026-12-22
- Deciders: Siddharth Mittal
- Supersedes: none
- Related: 0045, 0179, 0185; Pressroom `ui/app/src/content/EntryScreen.tsx` (header actions, confirm dialogs); Craft's
  document bar (screenshot the user supplied, 2026-12-22)

## Context

The post editor's bar had only Fields and Open on the Web: a post could be edited into its draft but not published or
discarded from the app. Pressroom's header had one primary action chosen by the draft's state and a ⋯ menu; Craft's
bar keeps the main action (Share) alone on the right and a group of controls (Aa, style, info) after it. The core has
`Publish` (squash a draft onto the publish branch and push it, ADR 0045), `DiscardDraft`, `DeleteEntry` and `Drafts`.
Our post saves to its draft as it is typed (ADR 0179), so Pressroom's Save draft and Update draft are not needed.

## Decision

On the Mac and the iPad, the bar of an open post has, after the back button:

1. **One main pill, by the post's state:**
   - with a draft: **Publish**, which asks once ("Publish “title”? It goes on the site when the host builds it.") and
     then publishes the post's draft, refusing if the draft moved since it was read;
   - when a draft deletes the post: **Publish Deletion** (red), and **Keep the Post** beside it, which discards that
     draft;
   - with no draft: Publish, disabled, saying there is nothing to publish.
   Waiting edits are saved first. A path changed on both sides, or a draft that moved, is shown as the reason it did not
   publish; choosing versions comes later.
2. **A ⋯ menu**: Discard Draft (with a draft; asks first, "Its changes are deleted for every device."), Delete… (without
   a draft; makes a draft that deletes the post), Open on the Web (when the post has an address).
3. **A group of the reading controls and the fields**: the app's **Aa** button (`ReadingButton`, as notes and saved
   items have it) and Fields.

The phone and the Duo keep their bar for now.

## Consequences

- A post can go from first word to the site without leaving the app.
- Kit gains `drafts`, `publish`, `discardDraft` and `deleteEntry`.
- Focus mode and Pressroom's publish review (a diff of the changes) are left out; Revisit trigger: the user wants to
  see what a publish changes before it goes.

## Verification

`PostActionsTests` (OmasivUI): the main action and menu for each state. The user checks the bar.
