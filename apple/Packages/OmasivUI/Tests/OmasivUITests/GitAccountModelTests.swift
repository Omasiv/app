import Foundation
import OmasivInbox
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let past = Date(timeIntervalSince1970: 1_000)

private func credential(_ username: String, token: String = "t", provider: String = "github") -> GitCredential {
    GitCredential(provider: provider, username: username, token: token)
}

private func account(_ username: String, host: String = "github.com") -> SyncedAccount {
    SyncedAccount(host: host, provider: "github", username: username, updatedAt: past)
}

private func site(_ name: String, host: String = "github.com") -> SyncedSite {
    let url = "https://\(host)/a/\(name).git"
    return SyncedSite(
        id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: name, url: url, updatedAt: past)
}

/// A store that fails the steps it is told to, as a locked keychain does.
actor FaultyStore: CredentialStore {
    private var items: [String: GitCredential]
    private var refusesSaves = false
    private var refusesRemovals = false

    init(_ items: [String: GitCredential]) { self.items = items }

    func refuse(saves: Bool = false, removals: Bool = false) {
        refusesSaves = saves
        refusesRemovals = removals
    }

    func load(key: String) async throws -> GitCredential? { items[key] }
    func save(_ credential: GitCredential, key: String) async throws {
        if refusesSaves { throw OmasivError(code: "keychain", message: "locked") }
        items[key] = credential
    }
    func remove(key: String) async throws {
        if refusesRemovals { throw OmasivError(code: "keychain", message: "locked") }
        items[key] = nil
    }
    func setSynchronizable(_ on: Bool) async throws {}
    func isShared(key: String) async throws -> Bool { false }
}

/// iCloud that can be cut off and brought back.
private actor FlakyCloud: StateBacking {
    private let inner = MemoryStateBacking()
    private var reachable = true

    func setReachable(_ on: Bool) { reachable = on }
    func fetch(key: String) async throws -> StoredState {
        guard reachable else { throw OmasivError(code: "network", message: "offline") }
        return try await inner.fetch(key: key)
    }
    func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        guard reachable else { throw OmasivError(code: "network", message: "offline") }
        return try await inner.replace(state, key: key, ifVersion: ifVersion)
    }
}

/// iCloud that does not answer until it is let go.
private actor SlowCloud: StateBacking {
    private let inner = MemoryStateBacking()
    private var waiting: [CheckedContinuation<Void, Never>] = []
    private var answers = false

    var isAsked: Bool { !waiting.isEmpty }

    func answer() {
        answers = true
        for one in waiting { one.resume() }
        waiting = []
    }

    func hold(_ state: DeviceState) async throws {
        _ = try await inner.replace(state, key: "omasiv.device-state.test.v2", ifVersion: nil)
    }

    func fetch(key: String) async throws -> StoredState {
        if !answers { await withCheckedContinuation { waiting.append($0) } }
        return try await inner.fetch(key: key)
    }

    func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        try await inner.replace(state, key: key, ifVersion: ifVersion)
    }
}

@Suite("The app opens while iCloud is slow", .timeLimit(.minutes(1)))
@MainActor
struct SlowICloudTests {
    /// A model that is loading and has asked iCloud.
    private func opening(_ cloud: SlowCloud, sites: [SyncedSite]) async throws -> (AppModel, Task<Void, Never>) {
        let device = Device(cloud: cloud)
        try device.seed(DeviceState(sites: sites))
        let model = AppModel(
            dataDir: device.dir, credentials: device.store, signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: cloud, namespace: "test")
        let load = Task { await model.load() }
        while await !cloud.isAsked { await Task.yield() }
        return (model, load)
    }

    private func derived(_ name: String) -> SyncedSite {
        let url = "https://github.com/a/\(name).git"
        return SyncedSite(
            id: SiteIdentity.id(url: url, branch: SyncedSite.defaultBranch, prefix: SyncedSite.defaultPrefix),
            name: name, url: url, updatedAt: Date(timeIntervalSince1970: 1_000))
    }

    @Test func savedSitesShowFirstAndTheOthersFollow() async throws {
        let cloud = SlowCloud()
        try await cloud.hold(DeviceState(sites: [derived("docs")]))
        let (model, load) = try await opening(cloud, sites: [derived("blog")])
        #expect(model.loaded && model.isSyncing)
        #expect(model.sites.map(\.name) == ["blog"])
        await cloud.answer()
        await load.value
        #expect(model.sites.map(\.name) == ["blog", "docs"])
        #expect(!model.isSyncing)
    }

    @Test func withNoSavedSitesTheLoaderWaits() async throws {
        let cloud = SlowCloud()
        try await cloud.hold(DeviceState(sites: [derived("docs")]))
        let (model, load) = try await opening(cloud, sites: [])
        #expect(!model.loaded)
        await cloud.answer()
        await load.value
        #expect(model.loaded && model.sites.map(\.name) == ["docs"])
    }

    @Test func aSiteThatMovesToANewIDIsNotShownUnderItsOldOne() async throws {
        let cloud = SlowCloud()
        var old = derived("blog")
        old = SyncedSite(id: UUID(), name: old.name, url: old.url, updatedAt: old.updatedAt)
        let (model, load) = try await opening(cloud, sites: [old])
        #expect(!model.loaded)
        await cloud.answer()
        await load.value
        #expect(model.loaded && model.sites.map(\.id) == [derived("blog").id])
    }
}

@MainActor
struct Device {
    let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
    var store: any CredentialStore = MemoryCredentialStore()
    var cloud: any StateBacking = MemoryStateBacking()
    var deployHosts: (any DeployHostReader)?
    var services: (any ServiceReader)?
    var repositories: (any RepositoryKeeper)?
    var saved: (any SavedItemKeeper)?
    var notes: (any NoteKeeper)?
    var maps: any MapKeeper = FakeMaps()
    var reader: any ReaderKeeper = FakeReader()
    var conversations: (any ConversationKeeper)?
    var myPosts: (any MyPostsKeeper)?
    var notifier: (any Notifier)?
    var inbox: ShareInbox?
    var isOnline = true
    var spotlight: (any SpotlightIndex)?
    var widgets: (any WidgetCentre)?
    var widgetStore: WidgetStore?
    var readMarks: (any SharedRecords)?

    /// Writes the state file an installed app has, which also means the device syncs (ADR 0110).
    func seed(_ state: DeviceState, syncs: Bool = true) throws {
        let shell = dir.appendingPathComponent("shell", isDirectory: true)
        try FileManager.default.createDirectory(at: shell, withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: shell.appendingPathComponent("device-state.json"))
        try DeviceSettingsStore(file: shell.appendingPathComponent("device-settings.json")).save(
            DeviceSettings(iCloudSync: syncs))
    }

    /// The app, launched.
    func launch() async -> AppModel {
        let isOnline = isOnline
        let model = AppModel(
            dataDir: dir, credentials: store, signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: cloud, namespace: "test", deployHosts: deployHosts, services: services,
            repositories: repositories, saved: saved, notes: notes, maps: maps, reader: reader,
            conversations: conversations, myPosts: myPosts, readMarks: readMarks, notifier: notifier,
            shareInbox: inbox, spotlight: spotlight, widgets: widgets, widgetStore: widgetStore,
            isOnline: { isOnline })
        await model.load()
        return model
    }

    func token(_ username: String, host: String = "github.com") async throws -> String? {
        try await store.load(key: GitCredential.key(account: account(username, host: host).id))?.token
    }
}

@Suite("Old sign-ins move to their account")
@MainActor
struct SignInMoveTests {
    @Test func anOldSignInMovesAndTheOldItemStays() async throws {
        let device = Device()
        try device.seed(DeviceState(accounts: [account("alice")], sites: [site("blog")]))
        try await device.store.save(credential("Alice", token: "old"), key: "github.com")
        let model = await device.launch()
        #expect(try await device.token("alice") == "old")
        #expect(try await device.store.load(key: "github.com")?.token == "old")
        #expect(model.sites.first?.accountID == account("alice").id)
        #expect(await model.hasSignIn(account("alice")))
    }

    @Test func aMovedSignInIsNotReplacedByTheOldOne() async throws {
        let device = Device()
        try device.seed(DeviceState(accounts: [account("alice")]))
        try await device.store.save(credential("alice", token: "old"), key: "github.com")
        try await device.store.save(
            credential("alice", token: "newer"), key: GitCredential.key(account: account("alice").id))
        _ = await device.launch()
        #expect(try await device.token("alice") == "newer")
    }

    @Test func anOldSignInForSomeoneElseIsNotUsed() async throws {
        let device = Device()
        try device.seed(DeviceState(accounts: [account("alice")]))
        try await device.store.save(credential("bob"), key: "github.com")
        let model = await device.launch()
        #expect(try await device.token("alice") == nil)
        #expect(await model.hasSignIn(account("alice")) == false)
    }

    @Test func aFailedCopyLeavesTheSitesAndIsTriedAgain() async throws {
        let store = FaultyStore(["github.com": credential("alice", token: "old")])
        let device = Device(store: store)
        try device.seed(DeviceState(accounts: [account("alice")], sites: [site("blog")]))
        await store.refuse(saves: true)
        let model = await device.launch()
        #expect(model.sites.map(\.name) == ["blog"])
        #expect(model.problem == nil)
        #expect(try await device.token("alice") == nil)

        await store.refuse()
        _ = await device.launch()
        #expect(try await device.token("alice") == "old")
    }

    @Test func anAccountThatArrivesFromICloudIsMovedToo() async throws {
        let device = Device()
        try device.seed(DeviceState())
        try await device.store.save(credential("alice", token: "old"), key: "github.com")
        _ = try await device.cloud.replace(
            DeviceState(accounts: [account("alice")]), key: "omasiv.device-state.test.v2", ifVersion: nil)
        _ = await device.launch()
        #expect(try await device.token("alice") == "old")
    }
}

@Suite("The old shared list")
@MainActor
struct OldSharedListTests {
    private let v1 = "omasiv.device-state.test.v1"

    @Test func itIsMergedOnce() async throws {
        let device = Device()
        try device.seed(DeviceState())
        _ = try await device.cloud.replace(DeviceState(sites: [site("blog")]), key: v1, ifVersion: nil)
        #expect(await device.launch().sites.map(\.name) == ["blog"])

        // A device that was not updated keeps saving the old list. It is not read again.
        let version = try await device.cloud.fetch(key: v1).version
        _ = try await device.cloud.replace(
            DeviceState(sites: [site("blog"), site("later")]), key: v1, ifVersion: version)
        #expect(await device.launch().sites.map(\.name) == ["blog"])
    }

    @Test func whenICloudCannotBeReachedItIsMergedLater() async throws {
        let cloud = FlakyCloud()
        let device = Device(cloud: cloud)
        try device.seed(DeviceState())
        _ = try await cloud.replace(DeviceState(sites: [site("blog")]), key: v1, ifVersion: nil)
        await cloud.setReachable(false)
        let model = await device.launch()
        #expect(model.sites.isEmpty)
        await cloud.setReachable(true)
        await model.refresh()
        #expect(model.sites.map(\.name) == ["blog"])
    }

    @Test func itIsMergedWhenSyncIsTurnedOnLater() async throws {
        let device = Device()
        try device.seed(DeviceState(), syncs: false)
        _ = try await device.cloud.replace(DeviceState(sites: [site("blog")]), key: v1, ifVersion: nil)
        let model = await device.launch()
        #expect(model.sites.isEmpty)
        try await model.setICloudSync(true)
        #expect(model.sites.map(\.name) == ["blog"])
    }
}

@Suite("Merging lists keeps each site's account")
@MainActor
struct SiteAccountMergeTests {
    private let v1 = "omasiv.device-state.test.v1"
    private let v2 = "omasiv.device-state.test.v2"

    @Test func turningSyncOnWithAnotherAccountInICloud() async throws {
        let device = Device()
        try device.seed(DeviceState(accounts: [account("alice")], sites: [site("blog")]), syncs: false)
        _ = try await device.cloud.replace(
            DeviceState(accounts: [account("bob")], sites: [site("notes")]), key: v2, ifVersion: nil)
        let model = await device.launch()
        try await model.setICloudSync(true)
        let used = Dictionary(uniqueKeysWithValues: model.sites.map { ($0.name, $0.accountID) })
        #expect(used == ["blog": account("alice").id, "notes": account("bob").id])
    }

    @Test func anOldListWithAnotherAccountArrivesLater() async throws {
        let device = Device()
        try device.seed(DeviceState(sites: [site("blog"), site("later")]))
        _ = try await device.cloud.replace(
            DeviceState(accounts: [account("alice")], sites: [site("blog")]), key: v2, ifVersion: nil)
        _ = try await device.cloud.replace(
            DeviceState(accounts: [account("bob")], sites: [site("blog"), site("notes")]), key: v1, ifVersion: nil)
        let model = await device.launch()
        let used = Dictionary(uniqueKeysWithValues: model.sites.map { ($0.name, $0.accountID) })
        #expect(used == ["blog": account("alice").id, "later": account("alice").id, "notes": account("bob").id])
    }

    @Test func aNewerEditFromAnOldBuildKeepsTheChosenAccount() async throws {
        let device = Device()
        var chosen = site("blog")
        chosen.accountID = account("bob").id
        try device.seed(DeviceState(accounts: [account("alice"), account("bob")], sites: [chosen]))
        var edited = site("blog")
        edited.deployHost = "netlify"
        edited.updatedAt = Date(timeIntervalSince1970: 9_000)
        _ = try await device.cloud.replace(
            DeviceState(accounts: [account("alice")], sites: [edited]), key: v1, ifVersion: nil)
        let blog = try #require(await device.launch().sites.first)
        #expect(blog.deployHost == "netlify")
        #expect(blog.accountID == account("bob").id)
    }
}

@Suite("Signing in and out")
@MainActor
struct GitAccountActionTests {
    /// A device where alice is signed in and has one site that names no account.
    private func aliceWithASite(store: any CredentialStore = MemoryCredentialStore()) async throws -> (Device, AppModel)
    {
        let device = Device(store: store)
        try device.seed(DeviceState(sites: [site("blog"), site("docs", host: "gitlab.com")]))
        let model = await device.launch()
        try await model.saveCredential(credential("alice"), host: "github.com")
        return (device, model)
    }

    private func accountOf(_ name: String, in model: AppModel) -> UUID? {
        model.sites.first { $0.name == name }?.accountID
    }

    @Test func aSecondAccountDoesNotReplaceTheFirstOrTakeItsSites() async throws {
        let (device, model) = try await aliceWithASite()
        let bob = try await model.saveCredential(credential("bob", token: "b"), host: "GitHub.com")
        #expect(model.accounts.map(\.username) == ["alice", "bob"])
        #expect(try await device.token("alice") == "t")
        #expect(try await device.token("bob") == "b")
        #expect(accountOf("blog", in: model) == account("alice").id)
        #expect(accountOf("docs", in: model) == nil)
        #expect(bob.host == "github.com")
    }

    @Test func signingInAgainKeepsTheLabelAndAuthor() async throws {
        let (device, model) = try await aliceWithASite()
        try await model.updateIdentity(
            model.accounts[0], label: " Work ", authorName: "Alice", authorEmail: "alice@example.com")
        try await model.saveCredential(credential("alice", token: "again"), host: "github.com")
        #expect(model.accounts.map(\.label) == ["Work"])
        #expect(model.accounts[0].authorName == "Alice")
        #expect(model.accounts[0].authorEmail == "alice@example.com")
        #expect(try await device.token("alice") == "again")
    }

    @Test func signingOutRemovesBothCopiesAndKeepsTheSites() async throws {
        let (device, model) = try await aliceWithASite()
        try await device.store.save(credential("alice", token: "old"), key: "github.com")
        try await model.signOut(model.accounts[0])
        #expect(model.accounts.isEmpty)
        #expect(model.sites.map(\.name) == ["blog", "docs"])
        #expect(try await device.token("alice") == nil)
        #expect(try await device.store.load(key: "github.com") == nil)
        _ = await device.launch()
        #expect(try await device.token("alice") == nil)
    }

    @Test func aSignInSharedBeforeSyncWasTurnedOffIsStillShared() async throws {
        let (_, model) = try await aliceWithASite()
        try await model.setICloudSync(false)
        let bob = try await model.saveCredential(credential("bob"), host: "github.com")
        #expect(await model.isSignInShared(account("alice")))
        #expect(await model.isSignInShared(bob) == false)
    }

    @Test func anOldSharedCopyCountsOnlyForItsOwnAccount() async throws {
        let device = Device()
        try device.seed(DeviceState(accounts: [account("alice"), account("bob")]), syncs: false)
        try await device.store.setSynchronizable(true)
        try await device.store.save(credential("alice", token: "old"), key: "github.com")
        let model = await device.launch()
        #expect(await model.isSignInShared(account("alice")))
        #expect(await model.isSignInShared(account("bob")) == false)
    }

    @Test func signingOutLeavesSomeoneElsesOldSignIn() async throws {
        let (device, model) = try await aliceWithASite()
        try await device.store.save(credential("bob", token: "old"), key: "github.com")
        try await model.signOut(model.accounts[0])
        #expect(try await device.store.load(key: "github.com")?.username == "bob")
    }

    @Test func aSiteDoesNotMoveToTheNextPersonWhoSignsIn() async throws {
        let (_, model) = try await aliceWithASite()
        try await model.signOut(model.accounts[0])
        try await model.saveCredential(credential("bob"), host: "github.com")
        #expect(accountOf("blog", in: model) == account("alice").id)
        try await model.saveCredential(credential("alice"), host: "github.com")
        #expect(accountOf("blog", in: model) == account("alice").id)
        #expect(await model.hasSignIn(account("alice")))
    }

    @Test func whenTheTokenCannotBeRemovedTheAccountStays() async throws {
        let store = FaultyStore([:])
        let (_, model) = try await aliceWithASite(store: store)
        await store.refuse(removals: true)
        await #expect(throws: OmasivError.self) { try await model.signOut(model.accounts[0]) }
        #expect(model.accounts.map(\.username) == ["alice"])
    }

    @Test func aReplacedTokenKeepsTheAccount() async throws {
        let (device, model) = try await aliceWithASite()
        let before = model.accounts
        try await model.replaceToken("  new \n", for: before[0])
        #expect(try await device.token("alice") == "new")
        #expect(model.accounts == before)
        await #expect(throws: OmasivError.self) { try await model.replaceToken(" ", for: before[0]) }
        #expect(try await device.token("alice") == "new")
    }

    @Test func theLabelIsRequiredAndTheEmailIsChecked() async throws {
        let (_, model) = try await aliceWithASite()
        let alice = model.accounts[0]
        for (label, email) in [("  ", ""), ("Work", "alice"), ("Work", "alice @example.com")] {
            await #expect(throws: OmasivError.self) {
                try await model.updateIdentity(alice, label: label, authorName: "", authorEmail: email)
            }
        }
        #expect(model.accounts == [alice])
        try await model.updateIdentity(alice, label: "Work", authorName: "", authorEmail: "")
        #expect(model.accounts[0].label == "Work")
    }

    @Test func aSitesAccountCanBeChosenOnlyOnItsHost() async throws {
        let (_, model) = try await aliceWithASite()
        let bob = try await model.saveCredential(credential("bob"), host: "github.com")
        let other = try await model.saveCredential(credential("carol"), host: "git.example.com")
        let blog = try #require(model.sites.first { $0.name == "blog" })
        try await model.setAccount(bob.id, for: blog)
        #expect(accountOf("blog", in: model) == bob.id)
        await #expect(throws: OmasivError.self) { try await model.setAccount(other.id, for: blog) }
        #expect(accountOf("blog", in: model) == bob.id)
    }

    @Test func changingTheDeployHostKeepsTheAccount() async throws {
        let (_, model) = try await aliceWithASite()
        let bob = try await model.saveCredential(credential("bob"), host: "github.com")
        let blog = try #require(model.sites.first { $0.name == "blog" })
        try await model.setAccount(bob.id, for: blog)
        try await model.setDeploy(for: blog, host: nil, token: nil, project: "", projectName: "")
        #expect(accountOf("blog", in: model) == bob.id)
    }

    @Test func repositoriesNeedASignIn() async throws {
        let (_, model) = try await aliceWithASite()
        await #expect(throws: OmasivError.self) { _ = try await model.repositories(for: account("nobody")) }
    }
}
