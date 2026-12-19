import Foundation
import Testing

@testable import OmasivKit
@testable import OmasivSync
@testable import OmasivUI

@Suite("iCloud sync is a device setting")
@MainActor
struct ICloudSyncGateTests {
    private let namespace = "test"
    private var key: String { "omasiv.device-state.\(namespace).v2" }

    private func storedState(_ cloud: MemoryStateBacking) async throws -> DeviceState? {
        try await cloud.fetch(key: key).state
    }

    private func makeModel(
        dir: URL, cloud: MemoryStateBacking, credentials: MemoryCredentialStore = MemoryCredentialStore()
    ) -> AppModel {
        AppModel(
            dataDir: dir, credentials: credentials,
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: cloud, namespace: namespace)
    }

    private func tempDir() -> URL {
        FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
    }

    @Test func aNewDeviceDoesNotTouchICloud() async throws {
        let cloud = MemoryStateBacking()
        let model = makeModel(dir: tempDir(), cloud: cloud)
        await model.load()
        #expect(model.iCloudSync == false)
        #expect(try await storedState(cloud) == nil)
    }

    @Test func restoringTurnsSyncOnAndReportsWhetherICloudHadSites() async throws {
        let cloud = MemoryStateBacking()
        let model = makeModel(dir: tempDir(), cloud: cloud)
        await model.load()
        let found = try await model.restoreFromICloud()
        #expect(found == false)
        #expect(model.iCloudSync)
        #expect(try await storedState(cloud) != nil)
    }

    @Test func aDeviceWithAStateFileKeepsSyncing() async throws {
        let dir = tempDir()
        let first = makeModel(dir: dir, cloud: MemoryStateBacking())
        await first.load()
        try await first.setICloudSync(true)

        let second = makeModel(dir: dir, cloud: MemoryStateBacking())
        await second.load()
        #expect(second.iCloudSync)
    }

    @Test func turningSyncOffStopsWritesToICloud() async throws {
        let cloud = MemoryStateBacking()
        let dir = tempDir()
        try SiteStore(file: dir.appendingPathComponent("shell/sites.json")).save([
            Site(name: "blog", url: "https://github.com/a/blog.git")
        ])
        let model = makeModel(dir: dir, cloud: cloud)
        try await saveNetlifyToken(in: model)
        await model.load()
        let site = try #require(model.sites.first)
        try await model.setICloudSync(true)
        let whileOn = try await storedState(cloud)
        #expect(whileOn != nil)

        try await model.setICloudSync(false)
        let stored = try await storedState(cloud)
        #expect(model.iCloudSync == false)

        // A change made while sync is off stays on this device.
        try await model.setDeploy(
            for: site, host: .netlify, token: model.deployTokens.first?.id, project: "site-1", projectName: "")
        #expect(try await storedState(cloud) == stored)
        #expect(model.sites.first?.deployProject == "site-1")
    }

    @Test func aNewDeviceKeepsSignInsLocal() async throws {
        let creds = MemoryCredentialStore()
        let model = makeModel(dir: tempDir(), cloud: MemoryStateBacking(), credentials: creds)
        await model.load()
        #expect(await creds.synchronizable == false)
    }

    @Test func restoringSyncsSignInsToo() async throws {
        let creds = MemoryCredentialStore()
        let model = makeModel(dir: tempDir(), cloud: MemoryStateBacking(), credentials: creds)
        await model.load()
        _ = try await model.restoreFromICloud()
        #expect(await creds.synchronizable == true)
    }

    @Test func turningSyncOffStopsNewSignInsSyncing() async throws {
        let creds = MemoryCredentialStore()
        let model = makeModel(dir: tempDir(), cloud: MemoryStateBacking(), credentials: creds)
        await model.load()
        try await model.setICloudSync(true)
        try await model.setICloudSync(false)
        #expect(await creds.synchronizable == false)
    }

    @Test func anExistingDeviceSyncsSignIns() async throws {
        let dir = tempDir()
        let first = makeModel(dir: dir, cloud: MemoryStateBacking())
        await first.load()
        try await first.setICloudSync(true)

        let creds = MemoryCredentialStore()
        let second = makeModel(dir: dir, cloud: MemoryStateBacking(), credentials: creds)
        await second.load()
        #expect(await creds.synchronizable == true)
    }
}

@Suite("Existing synced sites migrate on load")
@MainActor
struct SyncedSiteMigrationLoadTests {
    @Test func twoRandomIdCopiesOfOneRepositoryBecomeOneSite() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let url = "https://github.com/webxsid/webxsid.git"
        let state = DeviceState(sites: [
            SyncedSite(
                id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 1_000), removed: true),
            SyncedSite(id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 2_000)),
            SyncedSite(id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 3_000)),
        ])
        let file = dir.appendingPathComponent("shell/device-state.json")
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: file)
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        #expect(model.sites.count == 1)
    }

    @Test func activityLoggedUnderARetiredIdBelongsToTheSite() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let old = SyncedSite(
            id: UUID(), name: "blog", url: "https://github.com/a/blog.git",
            updatedAt: Date(timeIntervalSince1970: 1_000))
        let shell = dir.appendingPathComponent("shell", isDirectory: true)
        try FileManager.default.createDirectory(at: shell, withIntermediateDirectories: true)
        try JSONEncoder().encode(DeviceState(sites: [old])).write(to: shell.appendingPathComponent("device-state.json"))
        try ActivityLog(file: shell.appendingPathComponent("activity.json")).append(
            ActivityEvent(kind: .sync, siteID: old.id, siteName: "blog", ok: true, message: "Added blog"))

        // The first launch migrates the id. The second finds it already migrated, as on a device updated earlier.
        for _ in 0..<2 {
            let model = AppModel(
                dataDir: dir, credentials: MemoryCredentialStore(),
                signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                cloud: MemoryStateBacking(), namespace: "test")
            await model.load()
            let site = try #require(model.sites.first)
            #expect(site.id != old.id)
            #expect(ActivityGroups.events(model.activity, for: site.id).map(\.message) == ["Added blog"])
        }
    }
}

@Suite("Last synced time")
@MainActor
struct LastSyncedTests {
    @Test func noTimeIsShownWhileSyncIsOff() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        #expect(model.lastSynced == nil)
    }

    @Test func turningSyncOnRecordsATime() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        try await model.setICloudSync(true)
        #expect(model.lastSynced != nil)
    }
}

/// iCloud as a device without an account, or without a network, sees it: every call fails.
private struct UnreachableStateBacking: StateBacking {
    struct Unreachable: LocalizedError {
        var errorDescription: String? { "This request requires an authenticated account" }
    }

    func fetch(key: String) async throws -> StoredState { throw Unreachable() }
    func replace(_ state: DeviceState, key: String, ifVersion: String?) async throws -> Bool { throw Unreachable() }
}

@Suite("The device's own sites work without iCloud")
@MainActor
struct UnreachableICloudTests {
    /// A device that syncs, as an existing state file makes it (ADR 0110), with iCloud out of reach.
    private func makeModel(sites: [SyncedSite]) throws -> (AppModel, URL) {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let file = dir.appendingPathComponent("shell/device-state.json")
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(DeviceState(sites: sites)).write(to: file)
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: UnreachableStateBacking(), namespace: "test")
        return (model, file)
    }

    private func site(_ name: String) -> SyncedSite {
        let url = "https://github.com/a/\(name).git"
        return SyncedSite(
            id: SiteIdentity.id(url: url, branch: SyncedSite.defaultBranch, prefix: SyncedSite.defaultPrefix),
            name: name, url: url, updatedAt: Date(timeIntervalSince1970: 1_000))
    }

    @Test func theSavedSitesShowAndTheProblemIsKept() async throws {
        let (model, _) = try makeModel(sites: [site("blog")])
        await model.load()
        #expect(model.iCloudSync)
        #expect(model.sites.map(\.name) == ["blog"])
        #expect(model.problem != nil)
        #expect(model.stateUnreadable == false)
    }

    @Test func noSavedSitesIsNotAnUnreadableList() async throws {
        let (model, _) = try makeModel(sites: [])
        await model.load()
        #expect(model.sites.isEmpty)
        #expect(model.stateUnreadable == false)
    }

    @Test func aDamagedStateFileIsAnUnreadableList() async throws {
        let (model, file) = try makeModel(sites: [])
        try Data("not json".utf8).write(to: file)
        await model.load()
        #expect(model.stateUnreadable)
    }

    @Test func aChangeIsSavedOnTheDevice() async throws {
        let (model, file) = try makeModel(sites: [site("blog")])
        try await saveNetlifyToken(in: model)
        await model.load()
        let blog = try #require(model.sites.first)
        try await model.setDeploy(
            for: blog, host: .netlify, token: model.deployTokens.first?.id, project: "site-1", projectName: "")
        #expect(model.sites.first?.deployProject == "site-1")
        #expect(model.problem != nil)
        let saved = try JSONDecoder().decode(DeviceState.self, from: Data(contentsOf: file))
        #expect(saved.sites.first?.deployProject == "site-1")
    }

    @Test func aRefreshNeverReplacesAListThatWasNotRead() async throws {
        let (early, earlyFile) = try makeModel(sites: [site("blog")])
        let before = try Data(contentsOf: earlyFile)
        await early.refresh()
        #expect(try Data(contentsOf: earlyFile) == before)

        let (damaged, damagedFile) = try makeModel(sites: [])
        try Data("not json".utf8).write(to: damagedFile)
        await damaged.load()
        await damaged.refresh()
        #expect(damaged.stateUnreadable)
        #expect(try Data(contentsOf: damagedFile) == Data("not json".utf8))
    }

    @Test func turningSyncOnStillReportsTheFailure() async throws {
        let (model, _) = try makeModel(sites: [site("blog")])
        await model.load()
        await #expect(throws: (any Error).self) { try await model.setICloudSync(true) }
    }
}

/// Saves a token as a build without token records does. The model gives it a record when it loads (ADR 0126).
@MainActor
private func saveNetlifyToken(in model: AppModel) async throws {
    try await model.credentials.save(
        GitCredential(provider: "deploy", username: "", token: "t"), key: DeployHost.netlify.legacyCredentialKey)
}
