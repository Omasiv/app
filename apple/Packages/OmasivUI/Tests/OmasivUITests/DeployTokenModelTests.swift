import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let past = Date(timeIntervalSince1970: 1_000)

/// Holds one caller until it is opened, so that a test can do something in the meantime.
actor Gate {
    private var armed = false
    private var caller: CheckedContinuation<Void, Never>?
    private var watcher: CheckedContinuation<Void, Never>?

    func arm() { armed = true }

    /// Waits here if the gate is armed. Says whether it did.
    func pass() async -> Bool {
        guard armed else { return false }
        armed = false
        await withCheckedContinuation {
            caller = $0
            watcher?.resume()
            watcher = nil
        }
        return true
    }

    func untilHeld() async {
        if caller == nil { await withCheckedContinuation { watcher = $0 } }
    }

    func open() {
        caller?.resume()
        caller = nil
    }
}

/// iCloud whose save can be held. Other devices' calls fail once `cut` is set.
actor GatedCloud: StateBacking {
    let inner = MemoryStateBacking()
    let gate = Gate()
    private var cut = false

    func setCut(_ on: Bool) { cut = on }
    func fetch(key: String) async throws -> StoredState {
        if cut { throw OmasivError(code: "network", message: "offline") }
        return try await inner.fetch(key: key)
    }
    func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool {
        _ = await gate.pass()
        return try await inner.replace(state, key: key, ifVersion: ifVersion)
    }
}

/// Deploy hosts that know some tokens. A token it does not know is refused.
private actor FakeHosts: DeployHostReader {
    private var accounts: [String: [DeployAccount]]
    private var offline = false
    let gate = Gate()
    private(set) var asked: [String] = []

    init(_ accounts: [String: [(String, String)]]) {
        self.accounts = accounts.mapValues { $0.map { DeployAccount(id: $0.0, name: $0.1) } }
    }

    func goOffline() { offline = true }

    func deployAccounts(_ host: DeployHost, token: String, accountID: String) async throws -> [DeployAccount] {
        asked.append("\(host.rawValue) \(token) \(accountID)")
        _ = await gate.pass()
        if offline { throw OmasivError(code: "network", message: "offline") }
        guard let found = accounts[token] else { throw OmasivError(code: "auth", message: "refused") }
        return found
    }

    func deployProjects(_ host: DeployHost, token: String, accountID: String) async throws -> [DeployProject] {
        _ = try await deployAccounts(host, token: token, accountID: accountID)
        return [DeployProject(id: "p-\(token)", name: "blog", account: "", kind: "")]
    }
}

private func site(
    _ name: String, host: String? = "netlify", token: UUID? = nil, at date: Date = past
) -> SyncedSite {
    let url = "https://github.com/a/\(name).git"
    var site = SyncedSite(
        id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: name, url: url, deployHost: host,
        deployProject: host == nil ? nil : "p", updatedAt: date)
    site.deployTokenID = token
    return site
}

private func secret(_ token: String) -> GitCredential { GitCredential(provider: "deploy", username: "", token: token) }
private let legacyID = SyncedDeployToken.legacyID(host: "netlify")

@MainActor
extension Device {
    fileprivate func saved(_ id: UUID) async throws -> String? {
        try await store.load(key: GitCredential.key(deployToken: id))?.token
    }
}

@MainActor
private func used(_ name: String, _ model: AppModel) -> UUID? {
    model.sites.first { $0.name == name }?.deployTokenID
}

@Suite("Old deploy tokens get a record")
@MainActor
struct DeployTokenMoveTests {
    @Test func anOldTokenBecomesARecordAndItsSitesUseIt() async throws {
        let device = Device()
        try device.seed(DeviceState(sites: [site("blog"), site("docs", host: "vercel")]))
        try await device.store.save(secret("old"), key: "deploy:netlify")
        let model = await device.launch()
        #expect(model.deployTokens.map(\.id) == [legacyID])
        #expect(model.deployTokens.map(\.label) == ["Netlify"])
        #expect(try await device.saved(legacyID) == "old")
        #expect(try await device.store.load(key: "deploy:netlify")?.token == "old")
        #expect(used("blog", model) == legacyID)
        #expect(used("docs", model) == nil)
        #expect(await model.hasDeployToken(model.deployTokens[0]))
    }

    @Test func twoDevicesMakeTheSameRecord() async throws {
        let cloud = MemoryStateBacking()
        for _ in 0..<2 {
            let device = Device(cloud: cloud)
            try device.seed(DeviceState())
            try await device.store.save(secret("old"), key: "deploy:netlify")
            #expect(await device.launch().deployTokens.count == 1)
        }
    }

    @Test func aFailedCopyIsTriedAgain() async throws {
        let store = FaultyStore(["deploy:netlify": secret("old")])
        let device = Device(store: store)
        try device.seed(DeviceState(sites: [site("blog")]))
        await store.refuse(saves: true)
        let model = await device.launch()
        #expect(model.sites.map(\.name) == ["blog"])
        #expect(model.problem == nil)
        #expect(model.deployTokens.isEmpty)
        await store.refuse()
        #expect(await device.launch().deployTokens.count == 1)
        #expect(try await device.saved(legacyID) == "old")
    }

    @Test func aNewerTokenIsNotReplacedByTheOldOne() async throws {
        let device = Device()
        try device.seed(DeviceState())
        try await device.store.save(secret("old"), key: "deploy:netlify")
        try await device.store.save(secret("newer"), key: GitCredential.key(deployToken: legacyID))
        _ = await device.launch()
        #expect(try await device.saved(legacyID) == "newer")
    }

    @Test func aRemovedTokenIsNotMadeAgain() async throws {
        let gone = SyncedDeployToken(id: legacyID, host: "netlify", label: "Netlify", updatedAt: past, removed: true)
        let here = Device()
        try here.seed(DeviceState(deployTokens: [gone]))
        try await here.store.save(secret("old"), key: "deploy:netlify")
        #expect(await here.launch().deployTokens.isEmpty)
        #expect(try await here.saved(legacyID) == nil)

        // The removal was made on another device, while this one was offline.
        let cloud = MemoryStateBacking()
        _ = try await cloud.replace(
            DeviceState(deployTokens: [gone]), key: "omasiv.device-state.test.v2", ifVersion: nil)
        let away = Device(cloud: cloud)
        try away.seed(DeviceState(sites: [site("blog")]))
        try await away.store.save(secret("old"), key: "deploy:netlify")
        #expect(await away.launch().deployTokens.isEmpty)
        #expect(await away.launch().deployTokens.isEmpty)
    }

    @Test func anOldTokenThatArrivesLaterDoesNotChangeWhatSitesUse() async throws {
        let new = SyncedDeployToken(host: "netlify", label: "Work", updatedAt: past)
        let device = Device()
        try device.seed(DeviceState(sites: [site("blog")], deployTokens: [new]))
        try await device.store.save(secret("old"), key: "deploy:netlify")
        let model = await device.launch()
        #expect(model.deployTokens.count == 2)
        #expect(used("blog", model) == new.id)
    }
}

@Suite("Adding, replacing and removing deploy tokens")
@MainActor
struct DeployTokenActionTests {
    private let hosts = FakeHosts([
        "alice": [("u1", "Alice")], "alice2": [("u1", "Alice")], "bob": [("u2", "Bob")],
        "both": [("a", "Acme"), ("h", "Home")], "both2": [("h", "Home"), ("a", "Acme")],
    ])

    private func launch(
        _ state: DeviceState = DeviceState(sites: [site("blog")]), store: any CredentialStore = MemoryCredentialStore()
    ) async throws -> (Device, AppModel) {
        let device = Device(store: store, deployHosts: hosts)
        try device.seed(state)
        return (device, await device.launch())
    }

    private func add(_ token: String, to model: AppModel, label: String = "") async throws -> SyncedDeployToken {
        try await model.addDeployToken(.netlify, token: token, accountID: "", label: label)
    }

    @Test func aTokenTheHostRefusesIsNotSaved() async throws {
        let store = FaultyStore([:])
        // A save would throw "keychain" in place of the host's answer.
        await store.refuse(saves: true)
        let (_, model) = try await launch(store: store)
        let refused = await #expect(throws: OmasivError.self) { _ = try await add("wrong", to: model) }
        #expect(refused?.code == "auth")
        await hosts.goOffline()
        let offline = await #expect(throws: OmasivError.self) { _ = try await add("alice", to: model) }
        #expect(offline?.code == "network")
        let empty = await #expect(throws: OmasivError.self) { _ = try await add("  ", to: model) }
        #expect(empty?.message == "Enter the Netlify token.")
        #expect(model.deployTokens.isEmpty)
    }

    @Test func aTokenIsNamedAfterItsAccountsUnlessItHasAName() async throws {
        let (device, model) = try await launch()
        let alice = try await add(" alice\n", to: model)
        #expect(alice.label == "Alice")
        #expect(alice.accounts == [DeployAccountRef(id: "u1", name: "Alice")])
        #expect(try await device.saved(alice.id) == "alice")
        #expect(try await add("both", to: model).label == "Acme, Home")
        #expect(try await add("bob", to: model, label: " Work ").label == "Work")
        #expect(model.deployTokens.map(\.label) == ["Acme, Home", "Alice", "Work"])
    }

    @Test func theTypedAccountIsSentAndKept() async throws {
        let (_, model) = try await launch()
        let token = try await model.addDeployToken(.cloudflarePages, token: "alice", accountID: " acc ", label: "")
        #expect(token.accountID == "acc")
        _ = try await model.deployProjects(for: token)
        #expect(await hosts.asked == ["cloudflare-pages alice acc", "cloudflare-pages alice acc"])
    }

    @Test func aTokenForTheSameAccountsReplacesTheSavedOne() async throws {
        let (device, model) = try await launch()
        let first = try await add("both", to: model, label: "Work")
        let again = try await add("both2", to: model)
        #expect(again.id == first.id)
        #expect(again.label == "Work")
        #expect(model.deployTokens.count == 1)
        #expect(try await device.saved(first.id) == "both2")
        #expect(try await add("both", to: model, label: "New").label == "New")
        // The same account on another host is another token.
        _ = try await model.addDeployToken(.vercel, token: "both", accountID: "", label: "")
        #expect(model.deployTokens.count == 2)
    }

    @Test func aSecondTokenLeavesSitesOnTheFirst() async throws {
        let (_, model) = try await launch()
        let first = try await add("alice", to: model)
        #expect(used("blog", model) == first.id)
        _ = try await add("bob", to: model)
        #expect(used("blog", model) == first.id)
    }

    @Test func aMovedTokenIsNotAddedTwice() async throws {
        let store = MemoryCredentialStore()
        try await store.save(secret("alice"), key: "deploy:netlify")
        let (device, model) = try await launch(store: store)
        let again = try await add("alice2", to: model)
        #expect(again.id == legacyID)
        #expect(model.deployTokens.count == 1)
        #expect(try await device.saved(legacyID) == "alice2")
    }

    @Test func aReplacementMustBeForTheSameAccount() async throws {
        let (device, model) = try await launch()
        let alice = try await add("alice", to: model)
        let problem = await #expect(throws: OmasivError.self) {
            try await model.replaceDeployToken("bob", for: alice)
        }
        #expect(problem?.message == "This token is for another account. Add it as a new token instead.")
        #expect(try await device.saved(alice.id) == "alice")
        try await model.replaceDeployToken(" alice2 ", for: alice)
        #expect(try await device.saved(alice.id) == "alice2")
        #expect(model.deployTokens.map(\.label) == ["Alice"])
    }

    @Test func aMovedTokenLearnsItsAccounts() async throws {
        let store = MemoryCredentialStore()
        try await store.save(secret("alice"), key: "deploy:netlify")
        let (_, model) = try await launch(store: store)
        #expect(try await model.deployProjects(for: model.deployTokens[0]).map(\.id) == ["p-alice"])
        #expect(model.deployTokens[0].accounts.map(\.name) == ["Alice"])

        let (_, other) = try await launch(
            DeviceState(deployTokens: [
                SyncedDeployToken(id: legacyID, host: "netlify", label: "Netlify", updatedAt: past)
            ]))
        try await other.replaceDeployToken("bob", for: other.deployTokens[0])
        #expect(other.deployTokens[0].accounts.map(\.name) == ["Bob"])
    }

    @Test func aMovedTokenIsReplacedOnlyByOneForItsAccount() async throws {
        let store = MemoryCredentialStore()
        try await store.save(secret("alice"), key: "deploy:netlify")
        let (device, model) = try await launch(store: store)
        await #expect(throws: OmasivError.self) {
            try await model.replaceDeployToken("bob", for: model.deployTokens[0])
        }
        #expect(try await device.saved(legacyID) == "alice")
    }

    @Test func learningTheAccountsDoesNotUndoARemoval() async throws {
        let cloud = MemoryStateBacking()
        var device = Device(deployHosts: hosts)
        device.cloud = cloud
        try device.seed(DeviceState(sites: [site("blog")]))
        try await device.store.save(secret("alice"), key: "deploy:netlify")
        let model = await device.launch()
        let moved = try #require(model.deployTokens.first)
        var gone = moved
        gone.removed = true
        gone.updatedAt = past
        _ = try await DeviceStateStore(backing: cloud, namespace: "test").sync(local: DeviceState(deployTokens: [gone]))
        _ = try await model.deployProjects(for: moved)
        #expect(model.deployTokens.isEmpty)
    }

    @Test func aTokenRemovedWhileItsReplacementIsCheckedStaysRemoved() async throws {
        let (device, model) = try await launch()
        let alice = try await add("alice", to: model)
        await hosts.gate.arm()
        let replacing = Task { try await model.replaceDeployToken("alice2", for: alice) }
        await hosts.gate.untilHeld()
        try await model.removeDeployToken(alice)
        await hosts.gate.open()
        await #expect(throws: OmasivError.self) { try await replacing.value }
        #expect(model.deployTokens.isEmpty)
        #expect(try await device.saved(alice.id) == nil)
    }

    @Test func aChangeMadeDuringASyncIsKept() async throws {
        let cloud = GatedCloud()
        var device = Device(deployHosts: hosts)
        device.cloud = cloud
        try device.seed(DeviceState(sites: [site("blog")]))
        let model = await device.launch()
        let alice = try await add("alice", to: model)
        await cloud.gate.arm()
        let syncing = Task { await model.refresh() }
        await cloud.gate.untilHeld()
        await cloud.setCut(true)
        try await model.setDeploy(
            for: model.sites[0], host: .netlify, token: alice.id, project: "new", projectName: "New")
        await cloud.gate.open()
        await syncing.value
        #expect(model.sites[0].deployProject == "new")
    }

    @Test func projectsNeedTheTokenOnThisDevice() async throws {
        let token = SyncedDeployToken(host: "netlify", label: "Work", updatedAt: past)
        let (_, model) = try await launch(DeviceState(deployTokens: [token]))
        #expect(await model.hasDeployToken(token) == false)
        let problem = await #expect(throws: OmasivError.self) { _ = try await model.deployProjects(for: token) }
        #expect(problem?.message == "This device has no token for Netlify.")
    }

    @Test func removingATokenRemovesBothCopiesAndLeavesItsSites() async throws {
        let store = MemoryCredentialStore()
        try await store.save(secret("alice"), key: "deploy:netlify")
        let (device, model) = try await launch(store: store)
        try await model.removeDeployToken(model.deployTokens[0])
        #expect(model.deployTokens.isEmpty)
        #expect(try await device.saved(legacyID) == nil)
        #expect(try await store.load(key: "deploy:netlify") == nil)
        #expect(model.sites[0].deployHost == "netlify")
        #expect(model.sites[0].deployProject == "p")
        // The next token does not take over the site.
        _ = try await add("bob", to: model)
        #expect(used("blog", model) == legacyID)
    }

    @Test func removingAnotherTokenLeavesTheOldItem() async throws {
        let store = MemoryCredentialStore()
        try await store.save(secret("alice"), key: "deploy:netlify")
        let (_, model) = try await launch(store: store)
        let bob = try await add("bob", to: model)
        try await model.removeDeployToken(bob)
        #expect(try await store.load(key: "deploy:netlify")?.token == "alice")
    }

    @Test func whenTheKeychainFailsTheTokenStays() async throws {
        let store = FaultyStore([:])
        let (_, model) = try await launch(store: store)
        let alice = try await add("alice", to: model)
        await store.refuse(saves: true, removals: true)
        await #expect(throws: OmasivError.self) { try await model.removeDeployToken(alice) }
        await #expect(throws: OmasivError.self) { _ = try await add("bob", to: model) }
        #expect(model.deployTokens.map(\.id) == [alice.id])
    }

    @Test func aSharedTokenIsKnownToBeShared() async throws {
        let store = MemoryCredentialStore()
        let (_, model) = try await launch(store: store)
        let alice = try await add("alice", to: model)
        try await model.setICloudSync(false)
        let bob = try await add("bob", to: model)
        #expect(await model.isDeployTokenShared(alice))
        #expect(await model.isDeployTokenShared(bob) == false)
    }

    @Test func aSitesNameAndLiveAddressAreCheckedThenSaved() async throws {
        let (_, model) = try await launch(DeviceState(sites: [site("blog", host: nil)]))
        let blog = model.sites[0]
        for (name, live) in [("  ", ""), ("Blog", "ftp://blog.example")] {
            await #expect(throws: OmasivError.self) { try await model.setDetails(name: name, liveURL: live, for: blog) }
        }
        #expect(model.sites[0] == blog)
        try await model.setDetails(name: " My blog ", liveURL: " https://blog.example ", for: blog)
        #expect(model.sites[0].name == "My blog")
        #expect(model.sites[0].liveURL == "https://blog.example")
        try await model.setDetails(name: "My blog", liveURL: "", for: model.sites[0])
        #expect(model.sites[0].liveURL == nil)
    }

    @Test func aSitesDeployIsCheckedBeforeItIsSaved() async throws {
        let (_, model) = try await launch(DeviceState(sites: [site("blog", host: nil)]))
        let blog = model.sites[0]
        let alice = try await add("alice", to: model)
        let vercel = try await model.addDeployToken(.vercel, token: "alice", accountID: "", label: "")
        for (token, project) in [(alice.id, " "), (vercel.id, "p"), (UUID(), "p")] {
            await #expect(throws: OmasivError.self) {
                try await model.setDeploy(for: blog, host: .netlify, token: token, project: project, projectName: "")
            }
        }
        await #expect(throws: OmasivError.self) {
            try await model.setDeploy(for: blog, host: .netlify, token: nil, project: "p", projectName: "")
        }
        #expect(model.sites[0] == blog)

        try await model.setDeploy(for: blog, host: .netlify, token: alice.id, project: "p1", projectName: "Blog")
        #expect(model.sites[0].deployTokenID == alice.id)
        #expect(model.sites[0].deployProject == "p1")
        #expect(model.sites[0].deployProjectName == "Blog")
        try await model.setDeploy(for: blog, host: nil, token: alice.id, project: "p1", projectName: "Blog")
        #expect(model.sites[0] == blog)
    }

    @Test func aPlainCloudflareNameIsNotSaved() async throws {
        let (_, model) = try await launch()
        let token = try await model.addDeployToken(.cloudflarePages, token: "alice", accountID: "", label: "")
        await #expect(throws: OmasivError.self) {
            try await model.setDeploy(
                for: model.sites[0], host: .cloudflarePages, token: token.id, project: "blog", projectName: "blog")
        }
    }

    @Test func aTokenChangeForgetsTheDeployStatus() async throws {
        // A plain Cloudflare name stops the check before the network, and still gives the site a status.
        var blog = site("blog", host: "cloudflare-pages")
        blog.deployProject = "blog"
        let (_, model) = try await launch(DeviceState(sites: [blog]))
        func hasStatusAfterRefresh() async -> Bool {
            await model.refreshHealth(includeDeploy: true)
            return model.deploy[blog.id] != nil
        }
        #expect(await hasStatusAfterRefresh())
        let token = try await model.addDeployToken(.cloudflarePages, token: "alice", accountID: "", label: "")
        #expect(model.deploy[blog.id] == nil)
        #expect(await hasStatusAfterRefresh())
        try await model.replaceDeployToken("alice2", for: token)
        #expect(model.deploy[blog.id] == nil)
        #expect(await hasStatusAfterRefresh())
        try await model.removeDeployToken(token)
        #expect(model.deploy[blog.id] == nil)
    }
}
