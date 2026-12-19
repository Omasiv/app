# Git accounts Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Several git accounts per host, each site using one of them, and a Git accounts page that shows, renews, replaces and removes sign-ins and edits the commit identity.

**Architecture:** `OmasivSync` gives accounts a derived id and decides which account a site uses. `OmasivKit` keeps one token per account and is the only place that refreshes one. `AppModel` moves the old sign-ins and holds the actions. A pure `GitAccounts` value turns accounts, sites and checks into rows, and the views draw it. The core gains one call per host that says who a token belongs to.

**Tech Stack:** Go 1.26 (core), Swift 6.4, SwiftUI, Swift Testing, Keychain, CloudKit.

**Spec:** `docs/superpowers/specs/2026-12-19-git-accounts-design.md` and `docs/adr/0125-several-git-accounts-per-host.md`

## Global Constraints

- Work on `dev`. Do not commit; the user asks for commits.
- Go commands go through the `pnpm core:*` scripts. No network in unit tests.
- A token never appears in a record, a log, an error message or test output.
- An account is never used for a host other than its own.
- Deploy tokens keep their keychain keys (`deploy:<host>`). The keychain service names do not change.
- Nothing is behind a long press. Sign out and Remove ask first.
- Colours come from `Palette`. No new dependencies.
- On-screen checks are the user's. Do not start simulators or preview apps. Never run a test against the user's real keychain, iCloud or data folder.
- `Sync/`, `Kit/` and `UI/` mean `apple/Packages/OmasivSync/Sources/OmasivSync/`, `apple/Packages/OmasivKit/Sources/OmasivKit/` and `apple/Packages/OmasivUI/Sources/OmasivUI/`. Tests go in the matching `Tests` folder.

## Review Focus

- The page checks an account while one of its sites is being fetched and the token is about to expire: the refresh token is used once, not twice. Using it twice signs the person out. (Task 4)
- GitHub limits requests and answers 403: the account does not show as expired. (Task 1)
- iCloud cannot be reached on the first launch after the update: the old shared list is still merged in later. (Task 3)
- Changing a site's deploy settings keeps its account. (Tasks 2 and 5)
- A second account is added on a host: existing sites keep the first one. (Task 5)

---

### Task 1: The core says who a token belongs to

**Files:**
- Modify: `core/github/github.go`, `core/gitlab/gitlab.go` (`User`, `Verify`), the bridge files that hold `GitHubPollSignIn` and `GitLabPollSignIn`
- Create: `core/wire/gitaccount.go`
- Test: `core/github/github_test.go`, `core/gitlab/gitlab_test.go`, `core/bridge/github_test.go`, `core/bridge/gitlab_test.go`

**Interfaces:**
- Produces: `type GitAccount struct { Username string "username"; Avatar string "avatar" }` in `core/wire`; `GitHubAccount(token string) *Reply` and `GitLabAccount(token string) *Reply` in `core/bridge`, each with a `GitAccount` value. In Swift: `GitAccount`, `BridgeGitHubAccount`, `BridgeGitLabAccount`.

- [ ] **Step 1: Write the failing tests**, with the fake servers the bridge tests already have (add `"avatar_url":"https://example.com/a.png"` to the `/user` answers):
  - `TestGitHubAccountReturnsTheUserAndPicture` and the GitLab twin: username `alice`, avatar `https://example.com/a.png`.
  - `TestGitHubAccountOfARefusedTokenIsAuth` and twin: a 401 gives code `auth`.
  - `TestGitHubAccountWhenLimitedIsNotAuth` and twin: a 403 gives a code other than `auth`.
  - `TestAnAvatarThatIsNotHTTPSIsLeftOut`: `http://example.com/a.png` gives an empty avatar.
  - `TestGitHubAccountWithoutATokenIsInvalid` and twin: code `invalid`, no request made.
- [ ] **Step 2:** Run `pnpm core:test`. Expected: the new tests fail to compile because the functions do not exist.
- [ ] **Step 3: Implement.** `Verify` reads `avatar_url` into `User.Avatar` (https only) and treats only 401 as `auth`; 403 goes to `statusError`. If an existing test expects 403 to be `auth` from `Verify`, change that test and say so in the ledger.
- [ ] **Step 4:** Run `pnpm core:gen`, then `pnpm core:test`, `pnpm core:vet`, `pnpm core:format:check`, `pnpm core:lint`, `pnpm core:gen:check`, `pnpm core:build`, `(cd core && go mod tidy -diff)` and the `swiftc -parse` check. Expected: all pass, lint "0 issues".
- [ ] **Step 5:** Run `scripts/build-core-xcframework.sh`. Expected: exit 0.

### Task 2: Accounts with an id, and the account a site uses

**Files:**
- Create: `Sync/AccountIdentity.swift`
- Modify: `Sync/DeviceState.swift`, `Sync/SiteIdentity.swift` (`migratingSiteIDs`)
- Test: `AccountIdentityTests.swift` (new), `DeviceStateTests.swift`, `SiteIdMigrationTests.swift`

**Interfaces:**
- Produces:
  - `enum AccountIdentity { static func id(host: String, username: String) -> UUID }`: version 5, from `"<host>\n<username>"` in lower case, with its own fixed namespace. Reuse `SiteIdentity.uuidV5`.
  - `SyncedAccount: Identifiable` with `id: UUID` (computed in `init` and when decoding, never read from the file), `label: String` (default `username@host`), `authorName: String`, `authorEmail: String` (default `""`).
  - `SyncedSite.accountID: UUID?`
  - `DeviceState.accountID(for: SyncedSite) -> UUID?`: the spec's three rules, over active accounts. A named account that is signed out is returned as it is, so the site does not move to another one.
  - `DeviceState.namingAccounts(on host: String, as id: UUID, now: Date) -> DeviceState`: sets the account of active sites on that host that name none.
- `activeAccounts` is sorted by host, then username.

- [ ] **Step 1: Write the failing tests**
  - `theSameSignInHasTheSameIdInAnyLetterCase`; `theSameUsernameOnAnotherHostIsAnotherAccount`.
  - `aRecordWithoutAnIdOrLabelGetsThem`: decode the JSON an older build writes; label is `alice@github.com`, author fields are empty.
  - `twoAccountsOnOneHostBothSurviveAMerge`, in both merge orders, and merging twice changes nothing.
  - `atTheSameTimeEveryDevicePicksTheSameRecord`, for accounts that differ only in label or author, and sites that differ only in account.
  - `aSiteUsesTheAccountItNames`, `aSiteThatNamesNoneUsesTheOnlyAccountOnItsHost`, `withSeveralAccountsASiteThatNamesNoneUsesNone`, `anAccountOnAnotherHostIsNeverUsed`, `aSiteDoesNotMoveWhenItsAccountIsSignedOut`.
  - `aSiteKeepsItsAccountWhenItsIdIsMigrated`.
- [ ] **Step 2:** Run `swift test` in `apple/Packages/OmasivSync`. Expected: it fails to compile on the missing names.
- [ ] **Step 3: Implement.** Accounts merge by `id`. The tie order adds label, author name and author email for accounts, and account id for sites (Swift compares tuples of at most six). `migratingSiteIDs` copies the record and changes what differs, instead of listing every field; `SyncedSite.id` becomes settable inside the package.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 3: The shared list moves to a v2 record

**Files:**
- Modify: `Sync/DeviceStateStore.swift`
- Test: `DeviceStateTests.swift`

**Interfaces:**
- Produces: `DeviceStateStore.key(namespace:)` returning `omasiv.device-state.v2` and `omasiv.device-state.<namespace>.v2`; `previousKey(namespace:)` returning the `v1` names; `func previous() async throws -> DeviceState?`, the v1 record.
- `legacyKeyValueState` reads `previousKey`: the key-value store only ever held v1.

- [ ] **Step 1: Write the failing tests:** `savesGoToTheV2RecordAndLeaveV1Alone`, `theV1RecordCanBeRead`, `theKeyValueStoreIsStillReadUnderItsOldKey`. Update the existing tests that name the v1 key for a CloudKit save.
- [ ] **Step 2:** Run the package's tests. Expected: the new tests fail.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 4: A token per account, refreshed in one place

**Files:**
- Create: `Kit/Core/TokenKeeper.swift`
- Modify: `Kit/Core/Credentials.swift`, `Kit/Core/Sites.swift`, `Kit/Core/SiteClient.swift`, `Kit/Core/Deploy.swift`, and the callers in `UI/App/AppModel.swift`
- Test: `TokenKeeperTests.swift` (new), `SitesTests.swift`

**Interfaces:**
- Consumes: `BridgeGitHubAccount`, `BridgeGitLabAccount`, `GitAccount` (Task 1).
- Produces:
  - `CredentialStore.load(key:)`, `save(_:key:)`, `remove(key:)`: the `host:` label becomes `key:`, because the key is no longer a host.
  - `GitCredential.key(account: UUID) -> String`: `"git:<uuid>"`.
  - `Site.accountID: UUID?`, optional when decoding.
  - `actor TokenKeeper { init(credentials: CredentialStore, refresh: @escaping @Sendable (GitCredential) async throws -> GitCredential); func credential(for account: UUID) async throws -> GitCredential? }`: refreshes when less than 120 seconds are left, and saves before returning. Calls for the same account that arrive during a refresh wait for that one.
  - `enum AccountCheck: Equatable, Sendable { case working(avatar: URL?), refused, unknown }`
  - `SiteClient.check(_ account: UUID, provider: String) async -> AccountCheck`: code `auth` is `refused`; any other failure, and a pasted token, is `unknown`.

- [ ] **Step 1: Write the failing tests** with `MemoryCredentialStore` and a counting refresh closure
  - `aTokenAboutToExpireIsRefreshedAndSavedFirst`
  - `twoCallsAtOnceRefreshOnce`: both get the new token and the count is 1.
  - `aFailedRefreshIsNotRemembered`: the next call tries again, and the saved credential is unchanged.
  - `aPastedTokenIsNeverRefreshed`; `anAccountWithNoTokenGivesNone`.
  - `anOlderSiteRecordHasNoAccount`.
- [ ] **Step 2:** Run `swift test` in `apple/Packages/OmasivKit`. Expected: it fails to compile on the missing names.
- [ ] **Step 3: Implement.** `SiteClient` takes a token only from `TokenKeeper`, by `site.accountID`; with none it passes empty strings, as it does today for a public repository.
- [ ] **Step 4:** Run the Kit tests. Expected: all pass. The UI package is checked in Task 5.

### Task 5: The model moves old sign-ins and holds the actions

**Files:**
- Modify: `UI/App/AppModel.swift`
- Test: `GitAccountModelTests.swift` (new), `AppModelTests.swift`

**Interfaces:**
- Consumes: Tasks 2 to 4.
- Produces, on `AppModel`:
  - `@discardableResult func saveCredential(_ credential: GitCredential, host: String) async throws -> SyncedAccount`
  - `func replaceToken(_ token: String, for account: SyncedAccount) async throws`
  - `func signOut(_ account: SyncedAccount) async throws`
  - `func updateIdentity(_ account: SyncedAccount, label: String, authorName: String, authorEmail: String) async throws`
  - `func setAccount(_ id: UUID, for site: Site) async throws`
  - `func hasSignIn(_ account: SyncedAccount) async -> Bool`
  - `func repositories(for account: SyncedAccount) async throws -> RepoList`, replacing `repositories(on:)`
  - `addSite(…, account: UUID?, …)`: the account is used only when it is for the address's host.
- `sites` carry the account from `DeviceState.accountID(for:)`.

- [ ] **Step 1: Write the failing tests**, in a temporary folder with memory stores
  - Moving: `anOldSignInMovesToItsAccount` (the old item stays), `aMovedSignInIsNotCopiedAgain` (a newer token is kept), `anOldSignInForSomeoneElseIsNotCopied`, `aFailedCopyLeavesTheSitesAndIsTriedAgain`, `anAccountThatArrivesFromICloudIsMovedToo`.
  - The shared list: `theOldSharedListIsMergedOnce`, `whenICloudCannotBeReachedTheOldListIsMergedLater`, `theOldListIsMergedWhenSyncIsTurnedOnLater`.
  - Signing in: `aSecondAccountDoesNotReplaceTheFirst`, `sitesKeepTheFirstAccountWhenASecondIsAdded`, `signingInAgainKeepsTheLabelAndAuthor`.
  - Signing out: `signingOutRemovesBothCopiesAndKeepsTheSites`, `signingBackInReconnectsTheSites`, `whenTheTokenCannotBeRemovedTheAccountStays`.
  - Editing: `theLabelIsRequired`, `anEmailNeedsAnAtSignAndNoSpaces` (empty is allowed), `replacingATokenKeepsTheAccount`, `changingTheDeployHostKeepsTheAccount`, `anAccountOnAnotherHostIsRefusedForASite`.
- [ ] **Step 2:** Run `swift test` in `apple/Packages/OmasivUI`. Expected: it fails to compile on the missing names.
- [ ] **Step 3: Implement**
  - Sign-ins are moved after the list is read and again after each sync, for active accounts with no token of their own. The old item is copied only when its username gives the same account id, then read back. A failure is logged without the token and does not become `problem`.
  - The v1 record is merged in `syncNow`, only while syncing. The marker file `shell/accounts-v2` is written after the merged state is saved.
  - Adding an account to a host that has exactly one other calls `namingAccounts` with that one first.
  - Signing out removes the token, then the old item when it is the same account's, then marks the record removed.
  - `setDeploy` and `resetDevData` change a copy of the record instead of listing every field.
- [ ] **Step 4:** Run the tests again, with the Sync and Kit tests. Expected: all pass.

### Task 6: What the page says

**Files:**
- Create: `UI/Sites/GitAccounts.swift`
- Test: `GitAccountsTests.swift`

**Interfaces:**
- Produces:
```swift
enum SignInState: Equatable { case signedIn, token, expired, missing
    var title: String }   // "Signed in", "Token", "Sign-in expired", "Needs sign-in"

struct GitAccounts: Equatable {
    struct Row: Identifiable, Equatable {
        let account: SyncedAccount
        let state: SignInState
        let avatar: URL?
        let uses: String          // "Field Notes, Darkroom" or "No sites"
        let identityUses: String  // also "All sites" and "All sites except Docs"
        let commitsAs: String?    // "commits as Alice <alice@example.com>"
        let isDefault: Bool
        let signOutMessage: String
        var id: UUID { account.id }
    }
    let rows: [Row]
    init(accounts: [SyncedAccount], sites: [Site], present: Set<UUID>, checks: [UUID: AccountCheck], syncs: Bool)
    static func defaultAccount(_ accounts: [SyncedAccount], sites: [Site]) -> SyncedAccount?
    static func initials(_ name: String) -> String
    static func noteAfterSignIn(wanted: SyncedAccount, got: SyncedAccount) -> String?
}
```

- [ ] **Step 1: Write the failing tests**
  - State: no token is `missing` before anything else; a pasted token is `token`; `refused` is `expired`; `unknown` and no check yet are `signedIn`.
  - Uses: the three wordings of `uses.ts` in Pressroom, for one account, two accounts, and no sites.
  - Default: the account most sites use; on a tie the first; nil with no accounts.
  - `commitsAs`: name and email, only a name, only an email, neither.
  - Sign-out message, exact: `"Field Notes and Darkroom use this account. They stay on this device, and signing in to it again reconnects them."`, then, when syncing, `" Your other devices are signed out too."` One site uses "uses" and "It stays … reconnects it". With no sites: `"You can sign in again later."` plus the same sync sentence. Four or more sites: `"A, B and 2 more"`.
  - Initials: `alice` gives `AL`, `sam@example.com` gives `SA`.
  - Note: nil for the same account; otherwise `"You signed in as bob. alice still needs signing in."`
- [ ] **Step 2:** Run the UI tests. Expected: they fail to compile on `GitAccounts`.
- [ ] **Step 3:** Implement.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 7: The Git accounts page

**Files:**
- Create: `UI/Sites/GitAccountsView.swift` (the page for every target), `UI/Sites/GitAccountPage.swift` (the phone's page for one account, and the identity form the other targets use)
- Modify: `UI/Sites/AppSettingsPage.swift` (remove `AccountsPage`; routes), `UI/Sites/SitesHome.swift` (sidebar label and name), `UI/Onboarding/DeviceSignInView.swift`, `UI/Onboarding/TokenSignInView.swift`

**Interfaces:**
- Consumes: Tasks 5 and 6.
- Produces: `SettingsRoute` cases `.accounts`, `.account(UUID)`, `.identity(UUID)`, `.sync`, `.signIn(SignInHost, again: UUID?)`, `.token(replacing: UUID?)`; `DeviceSignInView.onSignedIn: (SyncedAccount) -> Void`; `TokenSignInView.onSaved: (SyncedAccount) -> Void`, with `replacing: SyncedAccount?`, which shows only the token field and the title "Replace the token for <label>".

- [ ] **Step 1: Build the page**
  - The wording, sections and order are the spec's. The row and the page are called "Git accounts", in the settings list and the sidebar. The sidebar's header shows the default account's username.
  - Mac: the grouped form, with the actions as buttons on the row. iPad: the list, with the same buttons, under the name when they do not fit (`ViewThatFits`). Everything else, including a narrow iPad window: rows that open `.account`, with the add actions in a + menu in the header labelled "Add an account".
  - The state is words, not only a colour. A picture is decorative for VoiceOver and falls back to initials.
  - On appear, and after any change to the accounts, read which accounts have a token here and check GitHub and GitLab accounts at the same time. The page shows at once and fills in the answers.
  - Sign out uses a confirmation dialog: title "Sign out of <label>?" (or "Remove <label>?"), `signOutMessage`, a destructive button and Cancel. A failure shows above the list in `Palette.red`.
  - "Sign in again" shows `noteAfterSignIn` above the list when someone else signed in.
  - Mac and iPad edit the identity on a pushed page. The phone's account page holds the same form. Save is off while the label is empty.
  - No accounts: "No accounts yet." and the add actions.
- [ ] **Step 2:** Run the UI tests and build for the Mac and the iOS Simulator, one after the other (commands in Task 9). Expected: tests pass, both `BUILD SUCCEEDED`.

### Task 8: Choosing the account for a site

**Files:**
- Create: `UI/Sites/SiteAccountChoice.swift`
- Modify: `UI/Onboarding/AddSiteView.swift`, `UI/Onboarding/OnboardingView.swift`, `UI/Sites/SiteSections.swift` (`SiteSettingsView`)
- Test: `SiteAccountChoiceTests.swift`

**Interfaces:**
- Produces: `struct SiteAccountChoice { let options: [SyncedAccount]; let isShown: Bool; let signedOut: Bool; init(site: Site, accounts: [SyncedAccount]) }`: the accounts on the site's host; shown when there are several, or when the site's account is signed out.

- [ ] **Step 1: Write the failing tests:** one account is not shown; two are; a signed-out account is shown, even with one option left; accounts on other hosts are never options; no accounts on the host is not shown unless the site named one.
- [ ] **Step 2:** Run the UI tests. Expected: they fail to compile.
- [ ] **Step 3: Implement**
  - Adding a site: an "Account" picker above the repositories when there are several accounts. Changing it clears the chosen repository and reads the new list. An answer for an account that is no longer chosen is dropped. The chosen account is passed to `addSite`.
  - Onboarding passes the account that just signed in, instead of its host.
  - Site settings: an "Account" section with a picker, when `isShown`. With none chosen the picker says "Choose an account"; signed out, the footer says "This site's account is signed out. Choose another, or sign in to it again in Git accounts." It saves with the page's Save button.
- [ ] **Step 4:** Run the UI tests. Expected: all pass.

### Task 9: Checks, review and records

- [ ] **Step 1:** Run the core checks of Task 1 again, `swift test` in the three packages, and `xcrun swift-format lint --strict` on every changed Swift file. Expected: all pass. Then, one after the other:
```sh
xcodebuild -project apple/apple.xcodeproj -scheme Omasiv -configuration Debug -jobs 6 -destination 'generic/platform=macOS' -allowProvisioningUpdates build
xcodebuild -project apple/apple.xcodeproj -scheme Omasiv -configuration Debug -jobs 6 -destination 'generic/platform=iOS Simulator' CODE_SIGNING_ALLOWED=NO build
```
Expected: `BUILD SUCCEEDED` twice.
- [ ] **Step 2:** One independent review of the whole change against the spec, with Review Focus. Fix Critical and Important findings test-first, then run the affected checks again.
- [ ] **Step 3:** Record the results in ADR 0125. Say what is not verified: the real keychain, CloudKit between two devices, a real host, and the look on each target.
- [ ] **Step 4:** Write the next handoff in `.handoff/`. Leave everything uncommitted for the user.
