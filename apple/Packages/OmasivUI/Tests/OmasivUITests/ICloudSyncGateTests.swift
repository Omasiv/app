import Foundation
import Testing
@testable import OmasivKit
@testable import OmasivSync
@testable import OmasivUI

@Suite("iCloud sync is a device setting")
@MainActor
struct ICloudSyncGateTests {
    private let namespace = "test"
    private var key: String { "omasiv.device-state.\(namespace).v1" }

    private func storedState(_ cloud: MemoryStateBacking) async throws -> DeviceState? {
        try await cloud.fetch(key: key).state
    }

    private func makeModel(dir: URL, cloud: MemoryStateBacking, credentials: MemoryCredentialStore = MemoryCredentialStore()) -> AppModel {
        AppModel(dataDir: dir, credentials: credentials,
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
        try SiteStore(file: dir.appendingPathComponent("shell/sites.json")).save([Site(name: "blog", url: "https://github.com/a/blog.git")])
        let model = makeModel(dir: dir, cloud: cloud)
        await model.load()
        let site = try #require(model.sites.first)
        try await model.setICloudSync(true)
        let whileOn = try await storedState(cloud)
        #expect(whileOn != nil)

        try await model.setICloudSync(false)
        let stored = try await storedState(cloud)
        #expect(model.iCloudSync == false)

        // A change made while sync is off stays on this device.
        try await model.setDeploy(for: site, host: .netlify, project: "site-1", token: "t")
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
            SyncedSite(id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 1_000), removed: true),
            SyncedSite(id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 2_000)),
            SyncedSite(id: UUID(), name: "webxsid", url: url, updatedAt: Date(timeIntervalSince1970: 3_000)),
        ])
        let file = dir.appendingPathComponent("shell/device-state.json")
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(state).write(to: file)
        let model = AppModel(dataDir: dir, credentials: MemoryCredentialStore(),
                             signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                             cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        #expect(model.sites.count == 1)
    }
}

@Suite("Last synced time")
@MainActor
struct LastSyncedTests {
    @Test func noTimeIsShownWhileSyncIsOff() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(dataDir: dir, credentials: MemoryCredentialStore(),
                             signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                             cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        #expect(model.lastSynced == nil)
    }

    @Test func turningSyncOnRecordsATime() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(dataDir: dir, credentials: MemoryCredentialStore(),
                             signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                             cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        try await model.setICloudSync(true)
        #expect(model.lastSynced != nil)
    }
}
