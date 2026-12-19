# Deploy hosts, Appearance and About Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Several checked deploy tokens per host with the project picked from a list, a theme and palette kept on the device, and an About page.

**Architecture:** `core/deploy` says which accounts a token reads and lists its projects, through two stateless bridge calls. `OmasivSync` holds token records and decides which one a site uses, as it does for git accounts. `AppModel` moves the old tokens and holds the actions; a pure `DeployTokens` value makes the rows. `Palette` reads one observed `Appearance`, so screens redraw without changes.

**Tech Stack:** Go 1.26 (core), Swift 6.4, SwiftUI, Observation, Swift Testing, Keychain, CloudKit.

**Spec:** `docs/superpowers/specs/2026-12-19-app-settings-pages-design.md`, ADR 0126 and ADR 0127

## Global Constraints

- Work on `dev`. Do not commit; the user asks for commits.
- Go commands go through the `pnpm core:*` scripts. No network in unit tests. No new dependencies.
- A token never appears in a record, a log, an error message or test output. It is never sent to another host.
- The synced list stays at `v2`. Keychain service names do not change.
- The app shows no licence. Do not add a licence file or text.
- Nothing is behind a long press. Remove asks first.
- Colours come from `Palette`, except the palette previews, which show fixed values.
- On-screen checks are the user's. Do not start simulators or preview apps. Never run a test against the user's real keychain, iCloud or data folder.
- `Sync/`, `Kit/` and `UI/` mean the `Sources` folders of `OmasivSync`, `OmasivKit` and `OmasivUI` under `apple/Packages/`. Tests go in the matching `Tests` folder.

## Review Focus

- An older build saves the list without the new fields: the next sync puts back the tokens and each site's token. (Task 2)
- A token is removed on one device while another, offline, still has the old `deploy:<host>` item: the token does not come back. (Task 4)
- The host is changed in a site's settings while the first host's projects are still loading: the late list is not shown. (Task 6)
- Turning iCloud sync on or off keeps the theme and palette. (Task 7)
- A Cloudflare token can list Pages but not Workers: the Pages projects still show. (Task 1)

---

### Task 1: The core checks a token and lists its projects

**Files:**
- Modify: `core/deploy/deploy.go`, `core/deploy/netlify.go`, `core/deploy/vercel.go`, `core/deploy/cloudflare.go`, `core/bridge/deploy.go`, `core/wire/deploy.go`
- Test: `core/deploy/deploy_test.go`, `core/deploy/cloudflare_test.go`, `core/bridge/deploy_test.go`; update `core/deploy/realhost_test.go` to the new signatures

**Interfaces:**
- Produces, in `core/deploy`:
  - `type Account struct { ID, Name string }`
  - `Provider.Verify(ctx, token, account string) ([]Account, error)`: the accounts the token reads. Netlify and Vercel ignore `account`.
  - `Provider.Projects(ctx, token, account string) ([]Project, error)`
  - `Project.Kind string`: `"worker"` for a Worker, otherwise `""`. `Project.Account` is a name to show, `""` for Vercel.
- Produces, in `core/wire`: `DeployAccount{ID "id", Name "name"}`, `DeployProject{ID "id", Name "name", Account "account", Kind "kind"}`.
- Produces, in `core/bridge`: `DeployAccounts(host, token, account string) *Reply` with `[]DeployAccount`, and `DeployProjects(host, token, account string) *Reply` with `[]DeployProject`, sorted by account, then name, ignoring case. Both use `deployStatusTimeout`.

- [ ] **Step 1: Write the failing tests.**
  - Netlify: `/user` with `{"id":"u1","full_name":"Alice","email":"alice@example.com"}` gives `{u1, Alice}`; with no name, the email.
  - Vercel: `/v2/user` with `{"user":{"id":"v1","username":"alice"}}` gives `{v1, alice}`.
  - Cloudflare: two accounts give both. No accounts and no account ID is `invalid`, and the message names the account ID. With account ID `acc1` and `/accounts` answering 403, listing that account's Pages projects is the check, and gives `{acc1, acc1}`.
  - `TestCloudflareProjectsWithoutWorkersPermission`: Pages projects are returned when `/workers/scripts` answers 403. IDs are `pages/acc1/blog` and `worker/acc1/tag1`.
  - Bridge: both calls on each host; a refused token is `auth`; an unknown host and an empty token are `invalid` with no request made; a closed server is `network`; no reply holds the token; no projects gives `[]`, not `null`.
- [ ] **Step 2:** Run `pnpm core:test`. Expected: it fails to compile on the new names.
- [ ] **Step 3: Implement.** A Netlify or Vercel user with no id in the answer is a `network` error, since an empty id would match every other one.
- [ ] **Step 4:** Run, with independent checks at the same time: `pnpm core:gen`, then `pnpm core:test`, `pnpm core:vet`, `pnpm core:format:check`, `pnpm core:lint`, `pnpm core:gen:check`, `pnpm core:build`, `(cd core && go mod tidy -diff)` and the `swiftc -parse` check. Expected: all pass, lint "0 issues".
- [ ] **Step 5:** Run `scripts/build-core-xcframework.sh`. Expected: exit 0.

### Task 2: Token records, and the token a site uses

**Files:**
- Create: `Sync/SyncedDeployToken.swift`
- Modify: `Sync/DeviceState.swift`, `Sync/DeviceStateStore.swift`
- Test: `DeployTokenTests.swift` (new), `DeviceStateTests.swift`

**Interfaces:**
- Produces:
  - `struct SyncedDeployToken: Codable, Equatable, Identifiable, Sendable` with `let id: UUID`, `let host: String`, `var label: String`, `var accounts: [DeployAccountRef]`, `var accountID: String` (typed, `""` when none), `var updatedAt: Date`, `var removed: Bool`
  - `struct DeployAccountRef: Codable, Equatable, Sendable { id, name: String }`
  - `SyncedDeployToken.legacyID(host: String) -> UUID`: version 5 with its own fixed namespace, from the host.
  - `SyncedSite.deployTokenID: UUID?`, `SyncedSite.deployProjectName: String?`
  - `DeviceState.deployTokens`, `activeDeployTokens` (by host, then label), `upsert(_: SyncedDeployToken)`, `deployTokenID(for: SyncedSite) -> UUID?`, `namingDeployTokens(on host: String, as: UUID, now: Date) -> DeviceState`
  - `mergedKeepingAccounts` becomes `mergedKeepingChoices` and covers both.

- [ ] **Step 1: Write the failing tests.**
  - `aListWithoutTokensDecodes`: JSON from the current build gives no tokens and keeps its sites.
  - The three rules, and `aTokenForAnotherHostIsNeverUsed`, `aSiteDoesNotMoveWhenItsTokenIsRemoved`.
  - `tokensMergeInAnyOrder`, with equal times and records that differ only in label, accounts or typed account ID; merging twice changes nothing.
  - `anOlderBuildsListDoesNotLoseTokens`: encode the state, drop `deployTokens`, `deployTokenID` and `deployProjectName` from the JSON, merge with the original in both orders. Tokens, the site's token and the project's name are back.
  - `aSiteMovedToAnotherHostDoesNotTakeTheOldToken`: the newer record names another deploy host and no token; it stays without one.
  - `aMergeThatBringsASecondTokenKeepsTheFirstOnItsSites`.
  - `theLegacyIDIsTheSameOnEveryDevice`, pinned to the literal value it first produces.
- [ ] **Step 2:** Run `swift test` in `OmasivSync`. Expected: it fails to compile.
- [ ] **Step 3: Implement.** `DeviceState` needs a decoder that reads a missing `deployTokens` as none. The project's name is put back only when host and project are the same on both sides. Both new site fields join the tie order.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 3: The client uses a site's token

**Files:**
- Modify: `Kit/Core/Deploy.swift`, `Kit/Core/Sites.swift`, `Kit/Core/SiteClient.swift`, `Kit/Core/Credentials.swift` (comment)
- Test: `DeployTests.swift`, `SitesTests.swift`

**Interfaces:**
- Consumes: `BridgeDeployAccounts`, `BridgeDeployProjects`, `DeployAccount`, `DeployProject` (Task 1).
- Produces:
  - `GitCredential.key(deployToken: UUID) -> String`: `"deploy:<lowercase uuid>"`. `DeployHost.credentialKey` is renamed `legacyCredentialKey`.
  - `Site.deployTokenID: UUID?`, `Site.deployProjectName: String?`, optional when decoding.
  - `DeployHost.title` for Cloudflare is `"Cloudflare"`. `projectHint` goes in Task 6, with the form that uses it.
  - `DeployHost.tokenPage: URL`: `https://app.netlify.com/user/applications#personal-access-tokens`, `https://vercel.com/account/settings/tokens`, `https://dash.cloudflare.com/profile/api-tokens`.
  - `DeployHost.needsProjectAgain(_ project: String) -> Bool`: true for Cloudflare when the project starts with neither `pages/` nor `worker/`.
  - `SiteClient.deployAccounts(_ host: DeployHost, token: String, accountID: String) async throws -> [DeployAccount]` and `deployProjects(_:token:accountID:) -> [DeployProject]`

- [ ] **Step 1: Write the failing tests:** the keys, titles and links; `aPlainCloudflareNameIsAskedForAgain` with `blog`, `pages/a/blog`, `worker/a/t`, and a Netlify id; `deployStatus` throws `"Choose a deploy token in this site's settings."` with no token named, `"This device has no token for Netlify."` with one named but no secret, and `"Choose this site's project again."` for a plain Cloudflare name; none of these reach the network.
- [ ] **Step 2:** Run `swift test` in `OmasivKit`. Expected: it fails to compile.
- [ ] **Step 3: Implement.**
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 4: Moving the old tokens, and the actions

**Files:**
- Modify: `UI/App/AppModel.swift`
- Test: `DeployTokenModelTests.swift` (new); update `setDeploy` callers in `ICloudSyncGateTests.swift`, `GitAccountModelTests.swift`, `AppModelTests.swift`

**Interfaces:**
- Consumes: Tasks 2 and 3.
- Produces, on `AppModel`:
  - `deployTokens: [SyncedDeployToken]`, published with the sites.
  - An init parameter `deployHosts: any DeployHostReader`, a protocol with `accounts(_:token:accountID:)` and `projects(_:token:accountID:)`. The default is the client. Tests pass a fake.
  - `addDeployToken(_ host: DeployHost, token: String, accountID: String, label: String) async throws -> SyncedDeployToken`
  - `replaceDeployToken(_ token: String, for: SyncedDeployToken) async throws`
  - `removeDeployToken(_: SyncedDeployToken) async throws`
  - `isDeployTokenShared(_: SyncedDeployToken) async -> Bool`
  - `deployProjects(for: SyncedDeployToken) async throws -> [DeployProject]`
  - `setDeploy(for: Site, host: DeployHost?, token: UUID?, project: String, projectName: String) async throws`. `hasDeployToken(for:)` goes.

- [ ] **Step 1: Write the failing tests**, with a memory store, a fake host and a temporary folder.
  - Moving: `anOldTokenBecomesARecordAndItsSitesUseIt`, with the old item still there; `twoDevicesMakeTheSameRecord`; `aFailedCopyIsTriedAgain`, with the sites still loading; `aNewerTokenIsNotReplacedByTheOldOne`; `aRemovedTokenIsNotMadeAgain`, also when the removal arrives from iCloud; `anOldTokenThatArrivesLaterDoesNotChangeWhatSitesUse`.
  - Adding: refused or offline saves nothing, in the keychain or the list; with no name the label is `"Alice"`, or `"Acme, Home"` for two accounts; the same accounts in another order replace the token and keep its id and its label unless a new one is given; a second token leaves existing sites on the first; a saved token whose accounts are unknown is checked first, so that it is not added twice.
  - Replacing: for another account it fails with `"This token is for another account. Add it as a new token instead."` and the old one stays; with accounts unknown it is accepted and they are filled in.
  - Removing: both keychain items go; when the keychain fails the token stays listed; the site keeps its host and project and does not take another token.
  - `setDeploy`: a token for another host is refused; an empty project is refused; None clears host, token, project and name; the git account stays.
  - `addingOrRemovingATokenForgetsTheDeployStatusOfItsSites`.
- [ ] **Step 2:** Run `swift test` in `OmasivUI`. Expected: it fails to compile.
- [ ] **Step 3: Implement.** `moveDeployTokens()` runs before the first sync and after each one, beside `moveSignIns()`. A moved record has `updatedAt` at 1970, so any later change or removal wins. The keychain is written before the list when adding, and cleared before it when removing.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 5: What the deploy pages say

**Files:**
- Create: `UI/Sites/DeployTokens.swift`
- Test: `DeployTokensTests.swift` (new)

**Interfaces:**
- Produces:
  - `DeployTokens(tokens:sites:present:shared:)` with `sections: [Section]`, one per `DeployHost` in order Netlify, Vercel, Cloudflare; `Section { host, rows }`; `Row { token, uses, accounts, needsToken, removeMessage }`
  - `DeployProjectChoice(saved: String, savedName: String, projects: [DeployProject]?)` with `options: [Option]` (`id`, `title`) and `selected: String?`

- [ ] **Step 1: Write the failing tests** for the exact text:
  - `uses`: "Used by Field Notes, Darkroom", "Not used by any site yet". `needsToken` is true when this device has no secret.
  - `removeMessage`: "Field Notes uses this token. It stops showing its deploy status until you choose another.", "Field Notes and Darkroom use this token. They stop showing their deploy status until you choose another.", "No site uses this token.", and with sharing " Your other devices lose it too." Long lists shorten as in `GitAccounts`.
  - Options: "blog", "Acme / blog" when there are several accounts, "blog (Worker)".
  - The saved project is an option and selected before the list loads, and when the list does not have it. A plain Cloudflare name selects the only project with that name, and nothing when two have it.
- [ ] **Step 2:** Run the tests. Expected: they fail to compile.
- [ ] **Step 3: Implement.** Move the "A, B and 2 more" helper out of `GitAccounts` so both use it.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 6: The deploy screens

**Files:**
- Create: `UI/Sites/DeployHostsView.swift`, `UI/Sites/DeployTokenForm.swift`, `UI/Sites/SettingsParts.swift` (`RowWithActions`, `WrappingButtons`, `NameAndBadge`, moved from `GitAccountsView.swift`), `UI/Sites/SiteSettingsView.swift` (moved from `SiteSections.swift`)
- Modify: `UI/Sites/AppSettingsPage.swift`, `UI/Sites/SitesHome.swift`, `UI/Sites/GitAccountsView.swift`, `UI/Sites/SiteSections.swift`, `Kit/Core/Deploy.swift` (remove `projectHint`)

**Interfaces:**
- Consumes: Tasks 4 and 5.
- Produces: `SettingsRoute.deployHosts`, `.deployToken(UUID)`, `.addDeployToken(DeployHost)`, `.replaceDeployToken(UUID)`.

- [ ] **Step 1: Build the page** as the spec's "The page" has it: buttons on the rows on `.mac` and `.iPad`, a page per token elsewhere.
- [ ] **Step 2: Build the form.** Steps "Create a token on Cloudflare" (the permission table and "Open Cloudflare API tokens") and "Paste the token", then Name ("Leave empty to use the account's name.") and, for Cloudflare, Account ID ("Only if the token can't list accounts. It is in your dashboard's address."). Netlify and Vercel have the link too. The button reads "Connect", and "Checking the token…" while it works.
- [ ] **Step 3: Change the site's settings** as the spec's "A site's settings" has it. The list is read in `.task(id:)` on the token, and an answer for another token is dropped. "Connect Netlify" opens the form as a sheet and selects the new token.
- [ ] **Step 4: Add the rows:** "Deploy hosts" (`paperplane`) under Accounts in the sidebar and the list, with the number of tokens or "None".
- [ ] **Step 5:** Run `swift test` in all three packages at the same time, then `swift-format lint --strict`. Expected: all pass.

### Task 7: Theme and palette

**Files:**
- Create: `UI/Theme/Appearance.swift`, `UI/Theme/Palettes.swift`
- Modify: `Sync/DeviceSettings.swift`, `UI/Theme/Palette.swift`, `UI/App/AppModel.swift`, `UI/Root/OmasivRootView.swift`
- Test: `DeviceSettingsTests.swift` (new, OmasivSync), `PaletteTests.swift`, `AppearanceTests.swift` (new)

**Interfaces:**
- Produces:
  - `DeviceSettings.theme: String?`, `DeviceSettings.palette: String?`; `DeviceSettingsStore.change(_ edit: (inout DeviceSettings) -> Void) throws`, which reads, edits and writes.
  - `enum ThemeMode: String, CaseIterable { system, light, dark }`, `enum PaletteName: String, CaseIterable { standard = "default", paper, slate, contrast }`, each with `title`
  - `struct SwatchSet` with `panel, sunk, line, text, muted, accent, accentInk, red, accentFill`; `PaletteName.swatches: SwatchSet`
  - `@MainActor @Observable final class Appearance { static let shared; private(set) var theme; private(set) var palette }`
  - `AppModel.setTheme(_:) throws`, `setPalette(_:) throws`, and an init parameter `appearance: Appearance = .shared`

- [ ] **Step 1: Write the failing tests.**
  - `changingOneSettingKeepsTheOthers`; `turningSyncOffKeepsTheThemeAndPalette` and the reverse; `anOldSettingsFileDecodes`.
  - `anUnknownPaletteShowsAsDefaultAndStaysInTheFile`.
  - `theSavedChoiceIsReadWhenTheModelIsMade`, before `load()`.
  - `aFailedSaveDoesNotChangeTheLook`.
  - `everyPaletteIsReadable`: text, muted, accent and red on panel and sunk, and accentInk on accent, at least 4.5:1, for each palette in light and dark; white on `accentFill` at least 3:1.
  - `thePalettesArePressrooms`, pinning each value in the table below.
- [ ] **Step 2:** Run the tests in `OmasivSync` and `OmasivUI`. Expected: they fail to compile.
- [ ] **Step 3: Implement.** Values, light / dark:

  | | panel | sunk | line | text | muted | accent | accentInk |
  |---|---|---|---|---|---|---|---|
  | Paper | f5eedf / 211d15 | ece4d1 / 2b261c | cfc2a2 / 433b2c | 2b2317 / eee5d2 | 5b4d38 / bdb29b | 8a4b1f / e6aa72 | ffffff / 1f1408 |
  | Slate | f3f6fa / 141a23 | e5ebf3 / 1c2430 | c6d1df / 2f3b4d | 16202e / e3eaf3 | 475567 / a7b4c5 | 2a5bd7 / 93b8ff | ffffff / 0c1730 |
  | Contrast | ffffff / 000000 | f0f0f0 / 121212 | 000000 / ffffff | 000000 / ffffff | 1a1a1a / f0f0f0 | 0000b8 / ffff4d | ffffff / 000000 |

  Default keeps today's values. `red` is Default's everywhere. `accentFill` is the palette's light accent in both schemes. `Palette`'s colours read `Appearance.shared.palette`. The theme is set with `NSApp.appearance` on the Mac and `overrideUserInterfaceStyle` on every window of every connected scene on iOS, when it changes and when a scene becomes active.
- [ ] **Step 4:** Run the tests again. Expected: all pass. `grep` for `Swatches.` in `Sources`. Expected: no screen uses it directly.

### Task 8: The Appearance and About pages

**Files:**
- Create: `UI/Sites/AppearancePage.swift`, `UI/Sites/AboutPage.swift`
- Modify: `UI/Sites/AppSettingsPage.swift`, `UI/Sites/SitesHome.swift`, `UI/Sites/SettingsLayouts.swift`
- Test: `AboutTests.swift` (new), `SettingsLayoutsTests.swift`

**Interfaces:**
- Consumes: Task 7.
- Produces: `SettingsRoute.appearance`, `.about`; `AppVersion.text(version: String?, build: String?) -> String`

- [ ] **Step 1: Write the failing tests:** `AppVersion` gives "1.0 (1)", "1.0" with no build, and "Unknown" with no version; the settings groups are Accounts (Git accounts, Deploy hosts) and App (Appearance, Sync & offline, About), in that order, from one list that the sidebar and the phone both use.
- [ ] **Step 2:** Run the tests. Expected: they fail to compile.
- [ ] **Step 3: Implement.** The palette grid or list follows the spec, with the target deciding. Each palette is one button: VoiceOver reads its name and whether it is selected, and the preview is hidden from it. About has Version, Source and Release notes, and the line under them. It has no licence row.
- [ ] **Step 4:** Run the tests again. Expected: all pass.

### Task 9: Final checks

- [ ] Run the core checks of Task 1, the three Swift test suites and `swift-format lint --strict`, independent ones at the same time.
- [ ] Build the Mac app, then the iOS Simulator app, one after the other. Expected: BUILD SUCCEEDED with no new warnings.
- [ ] One independent read-only review of the whole change, with the Review Focus. Fix Critical and Important findings test-first.
- [ ] Record the results in the Verification of ADR 0126 and 0127, and say what is not verified: real hosts, the real keychain, iCloud between devices, and how the screens look.
- [ ] Write the next handoff in `.handoff/`. Leave everything uncommitted.
