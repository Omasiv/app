# 0259: Notifications come from the device itself, for work the user started and for new replies

- Status: accepted
- Date: 2026-12-27
- Deciders: the user (chose the user's own work and new replies)
- Supersedes: ADR 0255 in one point: that My Posts is never read in the background (its decision 9)
- Related: 0003, 0011, 0103, 0191, 0253, 0254, 0255; [design](../superpowers/specs/2026-12-27-notifications-design.md);
  Pressroom ADR 0074 (its notifications)

## Context

Three things end or arrive when the user is not looking: cross-posts that go out for minutes, a build on the site's deploy host after
a publish, and replies to the user's posts. The app says nothing about them outside itself.

What is known, checked on 2026-12-27:

- There is no server (ADR 0003), so nothing can push. Each device has to look for itself.
- On iPhone and iPad `BGAppRefreshTask` starts the app for a short time, when the system chooses. An app can have one such request
  waiting, its handler must be registered before launch ends, and it needs the `fetch` background mode (the iOS 27.1 SDK,
  `BGTaskScheduler.h`, `BGTask.h`). Developers report hours between runs, and none after a force-quit (Apple's developer forums, threads
  862563 and 808188). `BackgroundTasks` does not exist on macOS.
- The Mac app goes on running with its window closed (`MyApp.swift`).
- `AppModel` is made by the first window (`ContentView.start`). A start in the background may have no window.
- My Posts counts replies. It counts the ones that the user sends from another app as new too (ADR 0255).

## Decision

1. **Three kinds**: cross-posts, builds and replies. Each has a switch in Settings, Notifications, on at first and kept on the
   device.
2. **Cross-posts**: one notification when a run ends or the system pauses it, from the device that sent them.
3. **Builds**: a publish from this device is watched until the site's deploy host has a result for it, for a day at most. A newer
   build of the publish branch counts for it, as the commit of the cross-posts' links can replace the build of the publish.
4. **Replies**: the newest page of every Bluesky and Fediverse account is read in the background. One notification for each post,
   which a later one replaces. The user's own replies are not counted. Bluesky is read without the sign-in, whose session renews
   only once.
5. **The device keeps how many replies it told of**, beside how many were seen, in the same file. Nothing else of a reply is kept.
6. **When it looks**: on the Mac every 15 minutes for replies, and every 30 seconds while a build is awaited. On iPhone and iPad
   when the system allows it.
7. **Only while the app is not in front.** What is found in front shows in the app, and is not told later.
8. **The permission is asked in front, once**, when the user first does something that can lead to a notification: sends cross-posts,
   publishes a site with a deploy host, or opens My Posts.
9. **No other person's name or words** are in a notification.
10. **The core decides, the shell sends.** The core says which replies are new and how a build ended. The shell has the timers, the
    background task, the permission and the system's notifications (ADR 0011).

## Consequences

- The user can leave the app after a publish or a cross-post.
- On iPhone and iPad builds and replies can come hours late, or not at all after a force-quit. Settings says so.
  (Note, 2026-12-28: Settings no longer says so; the footer was taken off the Notifications page in 9e5f6164. The limit itself
  still holds.)
- Bluesky and the user's Fediverse servers are asked while nobody looks. Git is not.
- Each device tells of replies by itself, also of those read on another one, as the marks are not synced (ADR 0255).
- A site without a deploy host has no build notification.
- `AppModel` has to be made by the app and not by its window. `Info.plist` gains the `fetch` mode and a task identifier.
- Revisit trigger: the iPhone's delay makes its notifications useless in practice.

## Alternatives considered

- **Only the user's own work**: smaller, but replies are the one thing that can't be known without opening the app.
- **The Mac tells the iPhone through CloudKit**: prompt while a Mac is awake. It needs a new record type and a rule for who tells.
  It can be added to this later.
- **A server that pushes**: against ADR 0003, and it would hold the user's sign-ins.
- **Each network's own list of notifications**: has replies with who wrote them, but needs the sign-in in the background, and
  new permissions on the Fediverse.
- **A continued processing task that waits for the build**: runs at once, but must report progress, which a build does not give.
- **Notifications of likes, feed posts and failed syncs**: the first two are noise. A sync is asked for by the user, who sees it fail.
- **Asking at launch, or quiet delivery without asking**: the first has no reason to show, the second is easily missed.

## Verification

The core was built on 2026-12-27, with passing tests in `core/myposts` (`told_test.go`), `core/conversation` (`own_test.go`),
`core/deploy` (`outcome_test.go`) and the bridge. Of the app's side the shared `AppModel` (`RunningApp`, 2026-12-27) and the notifications of
cross-posts (`Notifier`, `NotificationDesk`, Settings, Notifications, 2026-12-28) are built, with tests in `NotificationTests` and
`OutboxTests`. Builds and replies, the Mac's timer, the phone's turns (`RefreshTask`) and the way in from a tap were built on
2026-12-28, with tests in `NotificationTests` and `MyPostsTests`. None of it was seen on a device. The iPad has one window for the model (ADR 0260). The design lists the tests and the user's checks on a device.
