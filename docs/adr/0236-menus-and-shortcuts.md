# 0236: The menus list every command with its key, and the Mac has one window

- Status: accepted
- Date: 2026-12-26
- Deciders: the user (a full set of menus, ⌘1 to ⌘4, one window); the details are proposed with the build, for review
- Related: 0184, 0186, 0188, 0213, 0220, 0233; Pressroom ADRs 0024 and 0025, `desktop/menu.go`

## Context

The app had only the system's menus. A few buttons had keys, which nothing listed. ⌘, did nothing. ⌘N was New Post on a
collection's page and New Window elsewhere, and a second window had its own `AppModel`: its own copy of the sites and settings.

## Decision

1. **The menus have every command, greyed out where it does not apply.** File: New Post ⌘N, New Note ⇧⌘N, Open Scratchpad
   ⇧⌘J, Save Link ⇧⌘L, New Map, Add Site, Sync Now ⇧⌘S. Edit: Search All Sites ⇧⌘F. Format: Bold ⌘B, Italic ⌘I, Link ⌘K,
   Strikethrough, Code, Turn Into. View: the sidebar, Focus Mode ⇧⌘F, Refresh ⌘R. Go: Sites ⌘1, Activity ⌘2, Library ⌘3,
   Reader ⌘4, then the open site's pages. Post: what the post's bar and ⋯ menu have, Publish on ⇧⌘P. Settings is ⌘,.
2. **One list names the commands and their keys** (`AppCommand`). Rule: a page says what it can do now with
   `offers(level, actions)`, and a new shortcut goes in the list, not on a button. The page furthest in runs the command:
   the post, then its page, then the app. A later command palette reads the same list.
3. **⇧⌘F is Focus Mode in a post that can be edited, and Search All Sites everywhere else**, now also on a site's pages.
4. **New Post** goes in the open collection, also from a post in it. Elsewhere on a site it goes in the site's first collection.
   With no site open it is greyed out.
5. **Sync Now** syncs what is on screen: the site, the Library or the Reader. Elsewhere it syncs the list of sites
   with iCloud. Versions to choose, and a site's failure, are shown over any page.
6. **Format works only while the cursor is in the text**, so ⌘K is free elsewhere.
7. **Leaving unsaved edits asks first** from a menu too (ADR 0213), and nothing runs while a sheet or a question is open.
8. **The Mac has one window.** New Window and window tabs are gone. Closing it leaves the app running, and it opens again with
   the same `AppModel`.
9. **The iPad has the same menus and keys.** New Window is gone from its File menu too; the system still opens windows,
   each with its own model, as before.

## Consequences

- Keys work wherever their command does, not only where its button is drawn.
- On the phone's layout New Post works only in a collection's list, as nothing else can open one from outside.
- Two posts can't be side by side on the Mac.
- Revisit if two windows are wanted: they would have to share one `AppModel` and not edit the same draft.

## Alternatives considered

- **Only the File, View and Go items**: Format and Post actions would stay out of the menu bar.
- **Pressroom's keys** (⇧⌘H, ⇧⌘Y, ⇧⌘O, ⇧⌘U): harder to guess.
- **Several windows that share their data**: a bigger change, and two could edit one draft.
- **A focused value for each command**: a page's closures would be sent to the menus again on every key typed.

## Verification

`MenuBoardTests` (which page runs a command, greying out, sheets, ⇧⌘F, no key twice) and the editor's focus test. The menus
themselves are not yet checked on a Mac or an iPad.
