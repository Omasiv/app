# 0150: Feeds are managed in one list

- Status: accepted
- Date: 2026-12-20
- Deciders: the user
- Supersedes: point 5 of 0068 (options are changed one subscription at a time)
- Related: 0068, 0077, 0130, 0148

## Context

A feed could be followed, but not renamed, moved, paused or left. The user does not want to open each feed to manage it. An imported list can
have dozens.

## Decision

1. **"Manage feeds" in the Reader's menu opens one list of every feed**, by folder, with its address and what is wrong with it. It is a dialog
   on the Mac and the iPad, and a sheet on the iPhone and the Duo (0130).
2. **A click or tap on a row selects it.** A bar at the foot moves, pauses or unfollows all that are selected. A folder's heading selects its feeds.
3. **Each row has a menu** with the same actions for that feed, and its settings: name, folder, pause, how often it is asked, and whether the
   whole page is always read.
4. **Unfollowing asks first.** It removes the posts and read marks from this device. Saved links stay.
5. **In the core, `ReaderChangeSources` changes only the named fields** of any number of subscriptions, and `ReaderRemoveSources` removes any
   number. Each is one commit. If one subscription is gone, a change is refused whole. They take the place of `ReaderSetOptions` and
   `ReaderRemoveSource`.

## Consequences

- A folder exists while a feed is in it. It is renamed by selecting its feeds and moving them to a new one.
- A field that another device changed is not overwritten by a change to a different field.

## Alternatives considered

- **Menus on the sidebar and on an open feed only**: changes one feed at a time, and the phone has to show a feed first.

## Verification

`TestReaderManagesSeveralFeeds` in the core's bridge, and `ReaderTests` in OmasivKit and OmasivUI.
