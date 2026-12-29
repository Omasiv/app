# 0265: The system makes a bar's ⋯ menu, and every bar has one order

- Status: accepted
- Date: 2026-12-29
- Deciders: Siddharth Mittal
- Supersedes: the order of the Mac's and the iPad's bar in 0186 and the phone's bar in point 1 of 0263, Select as a word on the open
  Duo's list in point 2 of 0174, and, for how the menu is
  made, the ⋯ menus of 0149, 0186 and 0215
- Related: 0149, 0169, 0174, 0216, 0219, 0220, 0263

## Context

The bars were built one by one. Sync is in one capsule with + and ⋯ in the Library and the Reader, and alone on other pages. The
⋯ is in the middle of the bar in Library › Media and on the Mac's and the iPad's post page.

The phone's post bar has up to five items beside Back. A screenshot from the phone shows three of the four symbols the code puts
beside Publish, so it seems the system moved some into its own overflow menu. That is the revisit trigger of 0263. Our ⋯ is an
ordinary button to the system, so it can end up inside that menu, or beside it.

iOS 27 has an API for this. `ToolbarOverflowMenu` holds actions that are always in the system's menu, and `visibilityPriority`
says which buttons go into it first when there is no room. The Mac has the second but not the first. The app is built for 27; the
OmasivUI package still allows older systems.

## Decision

1. **Every bar has one order:** the main action, then sync or refresh, then the page's tools, then +, then ⋯.
2. **Sync or refresh has a capsule of its own**, because it also shows a status.
3. **⋯ is last, and on iOS 27 it is the system's.** What is seldom used goes in `ToolbarOverflowMenu`. On the Mac, and before
   iOS 27, the same actions are in a menu of our own in the same place.
4. **Buttons have a priority.** The main action goes into the menu last. On a post: Preview, then Focus Mode, then the rest, which
   go first.
5. **A menu does not hold one ordinary action.** That is a button. Library › Media keeps its ⋯ for Delete Unused Pictures, which
   deletes many files.
6. **An action that waits for something is dimmed in the menu** when the menu would be empty without it, so that ⋯ does not come
   and go.
7. **One component, `PageBar`, does all of this.** A page gives it its actions and does not make a ⋯ menu itself. The list's header
   on the Mac and the iPad is one view of ours in the bar, so the system can't move its buttons: it keeps a menu of our own, with
   sync in a capsule before it.
8. **The way back up through the media folders is plain text**, "All › CDN › 2026 › 12", with the parents in the accent colour and no
   pills, as Pressroom had it.

9. **Select in Library › Media is a symbol** on the iPhone, the iPad and the Duo. On the open Duo it is in the rail with the other
   buttons, since the rail takes symbols.
10. **On the open Duo a list and the item open beside it share the system's one menu**, each with its own section.

The post's page came first, and the user checked it before the other pages followed.

## Consequences

- A page lists its actions once, and a large phone shows more of them than a small one.
- The menu can't be disabled as a whole, so its actions are while the page works.
- New Post and Add Site are now before the other buttons, and sync is after Add Site.
- The map shows an export with the bubble at its foot, since the system's ⋯ can't become a spinner.
- Revisit trigger: the Duo's rail or the reading options do not work in the system's menu.

## Alternatives considered

- **Every action an ordinary button, and the system moves what does not fit**: a wide bar would show Delete, Rename and History as
  symbols.
- **`topBarPinnedTrailing` for Publish**: Apple's documentation says it pins an item to the trailing edge, which is the place of ⋯.
- **Focus Mode in the bar above the keyboard, or Publish as a symbol**: they make room, but the system now does that.
- **A folder as a page of its own, or a menu on the title**, for the media folders: the first needs another design for the Mac and the
  picture chooser, and the second hides the path.

## Verification

The OmasivUI tests and the iOS and Mac builds. The user checks the post's bar on a small and a large iPhone, the iPad, the Mac and
the Duo closed and open: the order, what is in ⋯, and the reading options in it.
