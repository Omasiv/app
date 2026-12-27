# 0260: The iPad has one window

- Status: accepted
- Date: 2026-12-27
- Deciders: the user
- Supersedes: ADR 0236 in one point: that the iPad opens several windows, each with its own model (its decision 9)
- Related: 0213, 0236, 0259

## Context

Xcode's generated scene manifest sets `UIApplicationSupportsMultipleScenes`, so the iPad could open several windows of Omasiv. Each had
its own `AppModel`: its own copy of the sites and settings, and its own Outbox. ADR 0259 has the app make one `AppModel`. Two windows
that share it would also share the mark for unsaved edits (ADR 0213) and where to go next, and could edit one post in two drafts.

## Decision

1. **The iPad has one window**, as the Mac has. It can still be resized and used beside other apps.
2. **The app states its scene manifest itself**, in `Omasiv-Info.plist`, with `UIApplicationSupportsMultipleScenes` false. The project's
   `UIApplicationSceneManifest_Generation` stays off, as the generated manifest replaces the file's.

## Consequences

- There is one `AppModel` on every device, and it can hold what belongs to the window.
- Two posts can't be side by side on the iPad.
- Revisit if two windows are wanted: what belongs to one window has to leave `AppModel` first.

## Alternatives considered

- **Several windows that share the model**, with each window's own state in its `MenuBoard`: works, but two windows can still edit one
  post, and nobody asked for several windows.
- **A model for each window**: the background work of ADR 0259 would have several to choose from.

## Verification

`plutil -p` on the built iOS app's `Info.plist` shows `UIApplicationSupportsMultipleScenes => false`. Not yet checked on an iPad.
