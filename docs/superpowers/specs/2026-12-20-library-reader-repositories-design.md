# The Library and Reader repositories in the settings: design

- Date: 2026-12-20
- ADR: 0131
- Scope: slice 4 of the settings parity with Pressroom, on Mac, iPad, iPhone and Duo

## Why

The user's saved links and feeds live in git repositories they own, and are the same on every device. The core can keep them
(ADR 0071, 0075-0078). The app has no way to say where.

## Design (approved by the user, 2026-12-20)

- One page, "Library & Reader", under Accounts, with a section for each: where it is kept, the last sync, the changes to send.
- **Not set up**: Start on this device, or Use a repository. Starting needs no account.
- **On this device only**: Sync with a repository, which must be empty, or Remove.
- **Linked**: Sync now, Use another, Unlink, Remove. Use another downloads the new one before it replaces the old.
- **Other devices**: the choice travels through iCloud, as the sites do. Another device offers "Use it here" and downloads
  nothing by itself.
- **Changed on two devices**: nothing is sent until the user picks this device's version or the repository's for each file.
- Forms open as a dialog or a bottom sheet (ADR 0130), with the account and repository list of "Add site".
- On the iPhone and the Duo only the main action is a row. The others are in a ⋯ menu. A long press opens all of them, and a
  swipe offers Remove and the sync (the user, 2026-12-20). The Mac and the iPad keep the buttons side by side.
- Removing the only copy has a stronger warning. A sync runs only when the user presses Sync now.

## Not in this slice

- The Library and Reader screens. Automatic sync. A choice of branch: the core keeps both on `main`.

## Approaches

1. **The choice follows the user through iCloud, and each device is asked before it downloads** (chosen).
2. **Each device is set up by itself**, as in Pressroom. Simpler, but two devices can end up on different repositories.

## The builder's calls

- The app keeps both under its own `shell` folder. Pressroom's Library and Reader are in the data folder under the same names,
  and removing one there would delete the user's data.
- A download goes on when its sheet is closed, as for "Add site". The page shows that it runs, and a failure.
- Unlink and Remove leave the shared choice as it is, so the repository can be used again with one press.
