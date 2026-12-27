# Notifications: design

- Date: 2026-12-27
- ADR: 0259
- Scope: notifications for cross-posts, builds and new replies, on iPhone, iPad, Mac and Duo
- Status: approved by the user (2026-12-27)

## Why

A cross-post run, a build and a reply all end or arrive after the user has moved on. Today they are found only by opening the app
and looking in the right place.

## Decided by the user (2026-12-27)

- Notifications for work the user started, and for new replies.

## Approaches

| Approach | Trade-off |
|---|---|
| A. Only work the user started | Smallest; replies are still found by looking |
| **B. A and new replies (chosen)** | Needs reading in the background, which is late on the iPhone |
| C. B, with the Mac alerting the iPhone over iCloud | Prompt while a Mac is awake; more parts. Can be added to B later |

## Not in this slice

- The Mac alerting the iPhone.
- Likes, boosts, feed posts, failed syncs and app updates.
- Buttons on a notification, sounds of its own, and a badge on the app's icon.
- A step in the onboarding.
- Sites whose only sign of a build is the build marker (ADR 0088).

## What the user sees

### The notifications

| When | Title | Text | A tap opens |
|---|---|---|---|
| A run ended well | Cross-posts sent | 3 posts are out | Activity |
| Some failed | Cross-posts need you | 2 sent, 1 needs you | Activity |
| The system ended the time early | Cross-posts paused | 4 still wait. Open Omasiv to go on | Activity |
| A build succeeded | webxsid is live | Your changes are on the site | the site's Deploys |
| A build failed | webxsid didn't build | Open its log to see why | the site's Deploys |
| New replies | 3 new replies | Working from train today | the post in My Posts |

- A build that was cancelled, with none after it, is told as "webxsid's build was cancelled".
- Replies to one entry on two networks are one notification, as they are one row in My Posts.
- When more than three posts have new replies in one look, one notification says "12 new replies on 5 posts" and opens My Posts.
- A second notification of a post, or of a site's build, takes the place of the first.
- Opening the post, the site's Deploys or Activity in the app takes its notification away.
- A post's title is the entry's, or the post's first words. A post with a content warning has the warning in place of its words.

### Settings, Notifications

A row under App, between Appearance and Sync & offline, with On, Off or Not allowed as its state.

```
Notifications

 Notify me about
  Cross-posts                                   [on]
  Builds after I publish                        [on]
  New replies                                   [on]
 On iPhone, the system decides when Omasiv may look for builds and replies.
 They can come hours late, and not at all after you force-quit the app.
```

- The note under the switches is on iPhone and iPad. The Mac's says "Omasiv looks while it is open, also with its window closed."
- **Not asked yet**: a line says so, with Allow.
- **Refused**: a line says that the system does not allow them, with Open Settings. The switches keep their values.
- **Background App Refresh is off** for Omasiv or the device: a line says that builds and replies can't be looked for.
- Replies are off when there is no Bluesky or Fediverse account, and the row says that one is needed.

### The permission

The system asks once, in front, the first time the user sends cross-posts, publishes a site with a deploy host, or opens My Posts. It is
asked after the action, so it never stands in its way. This changes what was said in the options: a phone can't ask when there is
something to tell, as the app is then in the background.

## Rules

### Cross-posts

- Told by the device that sent them, when its run ends. A run in which nothing was sent and nothing new needs the user says nothing.
- The counts are of that run, not of the whole queue.
- Pausing by the user's own Stop says nothing.

### Builds

- Every publish from the app on a site with a deploy host starts a watch: the site, the commit and the time. A later publish of the site
  replaces it. The watches are kept in a file, so they survive a restart.
- The result is that of the newest build of the publish branch that is of this commit, or was made after the publish. While one is
  running, there is no result.
- A build that was cancelled counts only when no other does: a host cancels one to go on with the next.
- A host that can't be read is asked again at the next look. After 24 hours the watch is dropped without a word.
- Opening the site's Deploys while a watch is on ends it, if a result is shown there.

### Replies

- Every account is read, whatever My Posts' filter is. Only the newest page of 40 posts, so replies to older posts are found in My Posts
  only by Load Older, as now.
- The entries' links are read from what is on the device. Nothing is asked of git.
- Replies to tell of are the count, less the higher of how many were seen and how many were told of.
- When there are some, that post's conversation is read, to see how many of that many newest direct replies are the user's own. Those are
  not told of, and count as seen. This fixes the mark in My Posts for them too, but only once a background look has found them.
- If the conversation can't be read, the count is told of as it is.
- If the marks can't be saved, nothing is told, as it would be told again at each look.
- The first look at an account tells of nothing, as in My Posts.
- When a switch is off, its kind is not looked for. Turning Replies on starts from the counts of then.

### When it looks

| | Mac | iPhone and iPad |
|---|---|---|
| Cross-posts | when the run ends | the same: the app is awake while it sends |
| Builds | every 30 seconds while one is awaited | when the system allows it, asked for from 2 minutes after the publish |
| Replies | every 15 minutes | when the system allows it, asked for from 15 minutes after the last look |

- The app asks for its next turn when it goes to the background and at the end of each one. There is one request for both kinds, for the
  earlier of the two. If nothing is on, it asks for none.
- In a turn builds are read first, being the quicker. A turn that the system ends early keeps what it has told of.
- The Mac stops while it sleeps and looks once when it wakes. Without a network nothing is asked.
- In front the Mac's look only updates My Posts' number. The phone reads My Posts when it is opened, as now.

## How it is built

### Core

- `core/myposts`: a mark gains how many replies were told of. `Store.Untold` gives the rows with replies to tell of, and `Store.Tell` keeps
  that they were. Both under the file's lock. An older file without the number reads as none told.
- `core/conversation`: how many of a post's newest direct replies are by a given account, read without a session on Bluesky.
- `core/deploy`: `Outcome`, from a host's builds, a commit and a time to `none`, `active`, `success`, `failure` or `canceled`.

### Bridge and wire

| Call | What it gives |
|---|---|
| `MyPostsUntold(file, query)` | The rows with replies to tell of, and how many. The query is that of `MyPostsList` |
| `MyPostsTell(file, told)` | Keeps how many were told of |
| `MyPostsOwnReplies(network, account, server, token, id, fresh)` | How many of the `fresh` newest direct replies are the user's own |
| `MyPostsLinksHere(dir, branch, prefix)` | `MyPostsLinks` from what is on the device, without the network |
| `DeployOutcome(host, token, project, branch, commit, since)` | How the watched publish ended. It asks the host |

### Shell

- `Notifier`: a protocol with the permission, sending, and taking away. The app's is `UNUserNotificationCenter`; the tests' is a stand-in.
- `NotificationDesk`, beside `OutboxRunner`: the switches, the watches, the words, and one `look()` that the Mac's timer and the phone's
  turn both call.
- `RefreshTask`, beside `OutboxTask`: the phone's `BGAppRefreshTask`. Registered in `didFinishLaunching`, as the system requires.
- **`AppModel` is made by the app**, on first need, by the window or by a background start (`RunningApp`). The iPad has
  one window for it (ADR 0260).
- A tap sets where to go on `AppModel`, as `myPostToOpen` does, and `SitesHome` goes there. It waits until the sites are read, and an
  open post is saved first, as when the editor is left in any other way.
- The switches go in `DeviceSettings`. `Info.plist` gains `fetch` and the identifier `$(PRODUCT_BUNDLE_IDENTIFIER).refresh`.

## Which parts are used (AGENTS.md section 7)

| Piece | Uses |
|---|---|
| The settings page | `settingsForm()` or `settingsList()` with `Palette.sunk` rows, and a `SettingsMenu` row, as `SyncPage` |
| The switches | the `Toggle` of `SyncPage` |
| The permission's line | `StatusNote`, with Allow or Open Settings as `pillStyle()` |

There is no other new screen. Pressroom's phone page has the same shape: the permission first, then the switches.

## Privacy

- A notification has numbers and the user's own title or words. Nobody else's name or text, as the lock screen shows it.
- Accounts are asked at the same places as in My Posts (ADR 0255), only more often. Nothing goes to Omasiv or to a push service.

## Tests

- **Core**: told and seen in each order; a reply deleted and another made; a first look; an old marks file; own replies on both
  networks; a build of the commit, a newer one in its place, a cancelled one with and without a newer one, and none.
- **Shell**: each notification's words, one and many; more than three posts; a switch that is off; in front and not; the permission asked
  once and refused; a watch over a restart, replaced and dropped after a day; a tap before the sites are read; a turn that ends
  early.
- No test uses the network or the system's notifications.
- **The user's check on a device**: a publish and a cross-post with the app left, on iPhone and Mac; a real reply on each network; a tap with
  the app closed; the permission refused.

## Steps

1. Core: told replies, own replies and a build's outcome, with the bridge and the wire types.
2. Shell: `AppModel` made by the app, the notifier, the settings page, and cross-posts, which need no looking.
3. Shell: builds and replies, with the Mac's timer and the phone's turns, and the way in from a tap.
4. The user's check.
