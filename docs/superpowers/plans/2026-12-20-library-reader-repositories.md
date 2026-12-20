# Library and Reader repositories: implementation plan

**Goal:** a settings page that says where the Library and the Reader are kept.
**Spec:** `docs/superpowers/specs/2026-12-20-library-reader-repositories-design.md`. **ADR:** 0131.
**Constraints:** no network in tests; tokens only per call; forms use `formSheet`; pills from `ButtonChrome`; left uncommitted.

## Review focus

- Pressroom's `library` and `reader` beside the `shell` folder are never touched (OmasivKit test).
- A failed change leaves the repository, the shared record and the page as they were (OmasivUI test).
- A second press while one runs does nothing (OmasivUI test).
- An account with no sign-in here says so, and nothing is sent without a token (OmasivKit test).
- Conflicts that moved since they were shown are shown again (OmasivUI test).

## Tasks

- [x] **1. Core.** `Slot.Replace`, `Slot.Remove(onlyCopy)`, `Slot.MarkSynced`; `LibraryReplace`, `ReaderRepoReplace`; `lastSync`.
- [x] **2. OmasivSync.** `SyncedRepository` in `DeviceState.repositories`, merged like the other records.
- [x] **3. OmasivKit.** `AccountRepository`, `RepositoryStatus`, `RepositoryKeeper`, implemented by `SiteClient`.
- [x] **4. OmasivUI model.** `AppModel+Repositories.swift` and `RepositoryPage.swift`'s rules.
- [x] **5. OmasivUI screens.** The page, the picker sheet (sharing `RepositoryChooser` with "Add site") and the conflict sheet.
- [x] **6. Checks.** Core set, three Swift packages, format lint, Mac and iOS Simulator builds.
