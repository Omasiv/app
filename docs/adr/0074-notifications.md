# 0074: System notifications for updates, cross-posts and sync failures

- Status: accepted (2026-11-30). Builds on ADR 0073 (the updater) and ADR 0061 (the Outbox).
- Uses Wails v3.1.0's notifications service (`pkg/services/notifications`), which covers macOS, Windows and Linux. Nothing here changes what `core/` does on its own: it only reports outcomes through callbacks.

## Context

The app now stays open with no window (macOS), so a result that finishes while the window is closed is invisible. Three results matter:

1. An update is downloaded and ready to restart into. The in-app toast is the only place it appears, and nobody sees a toast with no window.
2. A cross-post run drains its queue. Runs are paced, so they can take a while, and the person has moved on.
3. A site starts failing to sync. Until now it appeared only on the site's own screen.

## Decision

- **Three kinds, on by default**: `update`, `crosspost`, `sync`. Each can be switched off in Settings > Preferences > Notifications. The choices are kept per device in `notifications.json`, and a missing file means all on.
- **Only when the window is not in front.** A notification is sent when the main window is not both visible and focused. The in-app toast and the page already cover the focused case.
- **One notification per event.** A cross-post run sends one summary when it ends, not one per post. A sync failure is news once per streak: the first failure, not each repeat, and not while offline. A success clears the streak.
- **Permission is asked once**, the first time a notification would be sent, and never at launch. If the OS refuses, nothing is sent, and Settings says so and offers to allow it again.
- **A click opens an address** in the app (`/settings/about`, `/sites/<id>/overview`). The shell keeps the target, brings the window forward, and emits `notification-opened`. The page takes the target once and navigates with its normal `go` action, so the unsaved-changes guard still applies.
- **The core stays OS-free.** `api.Options` gets two callbacks, `OnOutboxFinished` and `OnSyncFailed`, in the same style as `CloneProgress`. The updater gets an `OnReady` option, which fires once per version. The OS-specific code lives in `desktop/notify`, behind a `Sender` interface so tests run without a desktop.

## Consequences

- A notification is only sent from the shell, so the core's behaviour and tests do not change when notifications are switched off.
- A cross-post notification opens the site's overview, not the Outbox dialog. The Outbox is a dialog inside the entry list, and it has no address to open. Opening it directly would need a route for it.
- On macOS, notifications need a signed app with a bundle identifier. `pnpm dev` may not show them, so the signed-build check is a manual step before release.
- On Linux they need a notification daemon. Some desktops run none, and then nothing is shown, without an error in the app.
- Clicking a notification with the app closed opens a new main window, the same way a Dock click does (ADR 0073 and the macOS change).

## Not in this version

- Publish results, and sign-in expiry on its own. A sync failure that needs a sign-in is already reported, with that wording. The rest needs its own wording and gating.
- Notification actions (buttons on the notification). Wails supports them, but a plain click covers the need.
