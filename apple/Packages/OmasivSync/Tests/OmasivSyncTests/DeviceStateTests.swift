import Foundation
import Security
import Testing

@testable import OmasivSync

private let t0 = Date(timeIntervalSince1970: 1_000)
private let t1 = Date(timeIntervalSince1970: 2_000)
private let t2 = Date(timeIntervalSince1970: 3_000)

private func site(_ id: UUID, _ name: String, at time: Date, removed: Bool = false, live: String? = nil) -> SyncedSite {
    SyncedSite(
        id: id, name: name, url: "https://github.com/alice/\(name).git", liveURL: live, updatedAt: time,
        removed: removed)
}

private func account(_ host: String, _ user: String, at time: Date, removed: Bool = false) -> SyncedAccount {
    SyncedAccount(host: host, provider: "github", username: user, updatedAt: time, removed: removed)
}

@Suite("Device state merge")
struct DeviceStateMergeTests {
    private let a = UUID(uuidString: "00000000-0000-0000-0000-00000000000A")!
    private let b = UUID(uuidString: "00000000-0000-0000-0000-00000000000B")!

    @Test func changesOnTwoDevicesBothSurvive() {
        let mac = DeviceState(sites: [site(a, "blog", at: t1)])
        let phone = DeviceState(sites: [site(b, "notes", at: t2)])
        let merged = DeviceState.merged(mac, phone)
        #expect(merged.activeSites.map(\.name) == ["blog", "notes"])
    }

    @Test func theLaterUpdateOfTheSameRecordWins() {
        let older = DeviceState(sites: [site(a, "old name", at: t0)])
        let newer = DeviceState(sites: [site(a, "new name", at: t1)])
        #expect(DeviceState.merged(older, newer).activeSites.first?.name == "new name")
        #expect(DeviceState.merged(newer, older).activeSites.first?.name == "new name")
    }

    @Test func aRemovalReachesTheOtherDevice() {
        let before = DeviceState(sites: [site(a, "blog", at: t0)])
        let removedOnPhone = DeviceState(sites: [site(a, "blog", at: t1, removed: true)])
        let merged = DeviceState.merged(before, removedOnPhone)
        #expect(merged.activeSites.isEmpty)
        #expect(merged.sites.count == 1, "the tombstone is kept so the removal keeps spreading")
    }

    @Test func mergeIsCommutativeAndAssociative() {
        let x = DeviceState(accounts: [account("github.com", "alice", at: t0)], sites: [site(a, "one", at: t0)])
        let y = DeviceState(accounts: [account("github.com", "bob", at: t1)], sites: [site(a, "two", at: t2)])
        let z = DeviceState(sites: [site(b, "three", at: t1, removed: true)])
        #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
        #expect(DeviceState.merged(DeviceState.merged(x, y), z) == DeviceState.merged(x, DeviceState.merged(y, z)))
    }

    @Test func mergeIsIdempotent() {
        let x = DeviceState(sites: [site(a, "one", at: t0)])
        #expect(DeviceState.merged(x, x) == x)
    }

    @Test func equalTimesStillPickTheSameWinnerEverywhere() {
        let x = DeviceState(sites: [site(a, "same", at: t1, live: "https://one.example")])
        let y = DeviceState(sites: [site(a, "same", at: t1, live: "https://two.example")])
        #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
    }

    @Test func upsertReplacesTheRecordForTheSameKey() {
        var state = DeviceState()
        state.upsert(site(a, "first", at: t0))
        state.upsert(site(a, "renamed", at: t1))
        #expect(state.sites.count == 1)
        #expect(state.activeSites.first?.name == "renamed")
    }

    @Test func accountsAreSortedByHostThenUsername() {
        var state = DeviceState()
        state.upsert(account("gitlab.com", "alice", at: t0))
        state.upsert(account("github.com", "bob", at: t1))
        state.upsert(account("github.com", "Alice", at: t0))
        #expect(state.activeAccounts.map(\.label) == ["Alice@github.com", "bob@github.com", "alice@gitlab.com"])
    }

    @Test func activeSitesAreSortedByName() {
        let state = DeviceState(sites: [site(a, "zeta", at: t0), site(b, "Alpha", at: t0)])
        #expect(state.activeSites.map(\.name) == ["Alpha", "zeta"])
    }
}

@Suite("Device state store")
struct DeviceStateStoreTests {
    @Test func aFreshStoreIsEmpty() async throws {
        let store = DeviceStateStore(backing: KeyValueStateBacking(MemoryKeyValueBacking()), namespace: "")
        let got = try await store.stored()
        #expect(got == DeviceState())
    }

    @Test func syncWritesTheMergedStateBack() async throws {
        let backing = MemoryKeyValueBacking()
        let store = DeviceStateStore(backing: KeyValueStateBacking(backing), namespace: "")
        let id = UUID()
        let local = DeviceState(sites: [
            SyncedSite(id: id, name: "blog", url: "https://x.example/b.git", updatedAt: Date())
        ])
        let merged = try await store.sync(local: local)
        let got = try await store.stored()
        #expect(got == merged)
    }

    @Test func aChangeFromAnotherDeviceIsMergedIn() async throws {
        let backing = MemoryKeyValueBacking()
        let store = DeviceStateStore(backing: KeyValueStateBacking(backing), namespace: "")
        let phone = DeviceState(accounts: [
            SyncedAccount(host: "gitlab.com", provider: "gitlab", username: "alice", updatedAt: Date())
        ])
        backing.simulateRemoteWrite(try JSONEncoder().encode(phone), forKey: "omasiv.device-state.v2")

        let mac = DeviceState(sites: [
            SyncedSite(id: UUID(), name: "blog", url: "https://x.example/b.git", updatedAt: Date())
        ])
        let merged = try await store.sync(local: mac)
        #expect(merged.activeAccounts.map(\.host) == ["gitlab.com"])
        #expect(merged.activeSites.map(\.name) == ["blog"])
    }

    @Test func aSaveThatLosesARaceIsMergedAndRetried() async throws {
        let backing = MemoryStateBacking()
        let store = DeviceStateStore(backing: backing, namespace: "")
        let phone = DeviceState(accounts: [
            SyncedAccount(host: "gitlab.com", provider: "gitlab", username: "alice", updatedAt: Date())
        ])
        try await backing.replace(phone, key: "omasiv.device-state.v2", ifVersion: nil)
        await backing.simulateConflicts(2)

        let mac = DeviceState(sites: [
            SyncedSite(id: UUID(), name: "blog", url: "https://x.example/b.git", updatedAt: Date())
        ])
        let merged = try await store.sync(local: mac)

        #expect(merged.activeAccounts.map(\.host) == ["gitlab.com"])
        #expect(merged.activeSites.map(\.name) == ["blog"])
        let stored = try await store.stored()
        #expect(stored == merged)
    }

    @Test func aSaveThatKeepsLosingFailsLoudly() async {
        let backing = MemoryStateBacking()
        let store = DeviceStateStore(backing: backing, namespace: "")
        await backing.simulateConflicts(100)
        await #expect(throws: DeviceStateError.conflict) {
            _ = try await store.sync(local: DeviceState())
        }
    }

    @Test func theLegacyKeyValueStateIsReadForMigration() throws {
        let backing = MemoryKeyValueBacking()
        let state = DeviceState(sites: [
            SyncedSite(id: UUID(), name: "old", url: "https://x.example/o.git", updatedAt: Date())
        ])
        backing.simulateRemoteWrite(try JSONEncoder().encode(state), forKey: "omasiv.device-state.v1")
        let legacy = try DeviceStateStore.legacyKeyValueState(in: backing, namespace: "")
        #expect(legacy?.activeSites.map(\.name) == ["old"])
        #expect(try DeviceStateStore.legacyKeyValueState(in: backing, namespace: "dev") == nil)
    }

    @Test func savesGoToTheV2RecordAndLeaveV1Alone() async throws {
        let backing = MemoryStateBacking()
        let old = DeviceState(accounts: [account("github.com", "alice", at: t0)])
        try await backing.replace(old, key: "omasiv.device-state.dev.v1", ifVersion: nil)
        let store = DeviceStateStore(backing: backing, namespace: "dev")
        #expect(try await store.stored() == DeviceState())
        #expect(try await store.previous() == old)

        let new = DeviceState(accounts: [account("github.com", "bob", at: t1)])
        try await store.sync(local: new)
        #expect(try await backing.fetch(key: "omasiv.device-state.dev.v2").state == new)
        #expect(try await store.previous() == old)
    }

    @Test func withNoV1RecordThereIsNothingPrevious() async throws {
        #expect(try await DeviceStateStore(backing: MemoryStateBacking(), namespace: "").previous() == nil)
    }

    @Test func releaseAndDevelopmentKeepSeparateState() async throws {
        let backing = MemoryKeyValueBacking()
        let release = DeviceStateStore(backing: KeyValueStateBacking(backing), namespace: "")
        let dev = DeviceStateStore(backing: KeyValueStateBacking(backing), namespace: "dev")
        try await dev.sync(
            local: DeviceState(sites: [
                SyncedSite(id: UUID(), name: "test", url: "https://x.example/t.git", updatedAt: Date())
            ]))
        let releaseState = try await release.stored()
        #expect(releaseState == DeviceState())
        let devSites = try await dev.stored().activeSites.count
        #expect(devSites == 1)
    }
}

@Suite("Live address")
struct LiveAddressTests {
    @Test func httpAndHttpsWithAHostAreValid() {
        #expect(LiveAddress.isValid("https://blog.example.com"))
        #expect(LiveAddress.isValid("  http://localhost:8080/  "))
    }

    @Test func otherSchemesAndEmptyHostsAreRefused() {
        #expect(!LiveAddress.isValid("ftp://blog.example.com"))
        #expect(!LiveAddress.isValid("blog.example.com"))
        #expect(!LiveAddress.isValid("https://"))
        #expect(!LiveAddress.isValid(""))
    }
}

@Suite("Synchronizable secrets")
struct SynchronizableSecretsTests {
    /// Synchronizable keychain items need a signed host with the keychain entitlement. An unsigned test run gets
    /// errSecMissingEntitlement (-34018), so this test runs only when OMASIV_KEYCHAIN_TESTS=1 in a signed host.
    @Test(.enabled(if: ProcessInfo.processInfo.environment["OMASIV_KEYCHAIN_TESTS"] == "1"))
    func aSecretRoundTripsAndCanBeRemoved() throws {
        let service = "app.omasiv.sync.test.\(UUID().uuidString)"
        let secrets = SynchronizableSecrets(service: service)
        defer { try? secrets.remove(account: "github.com") }
        #expect(try secrets.load(account: "github.com") == nil)
        try secrets.save(Data("one".utf8), account: "github.com")
        #expect(try secrets.load(account: "github.com") == Data("one".utf8))
        try secrets.save(Data("two".utf8), account: "github.com")
        #expect(try secrets.load(account: "github.com") == Data("two".utf8))
        try secrets.remove(account: "github.com")
        #expect(try secrets.load(account: "github.com") == nil)
    }
}

@Suite("Local secrets move to iCloud Keychain")
struct SecretMigrationTests {
    /// Same signed-host condition as the round-trip test above (ADR 0110).
    @Test(.enabled(if: ProcessInfo.processInfo.environment["OMASIV_KEYCHAIN_TESTS"] == "1"))
    func aLocalSecretBecomesSynchronizableAndIsStillFound() throws {
        let service = "app.omasiv.sync.test.\(UUID().uuidString)"
        let secrets = SynchronizableSecrets(service: service)
        defer { try? secrets.remove(account: "github.com") }
        try secrets.save(Data("local".utf8), account: "github.com", synchronizable: false)
        try secrets.synchronizeLocalItems()
        #expect(try secrets.load(account: "github.com") == Data("local".utf8))
        // A second pass has nothing local left to move, and changes nothing.
        try secrets.synchronizeLocalItems()
        #expect(try secrets.load(account: "github.com") == Data("local".utf8))
    }
}

@Suite("The Mac's newer keychain")
struct DataProtectionKeychainTests {
    /// The login keychain asks for a password when a build with another signature reads an item, and refuses to give all
    /// items with their secrets (-50), so nothing is asked of it (ADR 0270).
    @Test func everyQueryAsksTheDataProtectionKeychain() {
        let secrets = SynchronizableSecrets(service: "app.omasiv.test")
        let key = kSecUseDataProtectionKeychain as String
        #expect(secrets.itemQuery(account: "a")[key] as? Bool == true)
        #expect(secrets.localItemsQuery()[key] as? Bool == true)
        #expect(secrets.localItemQuery(account: "a")[key] as? Bool == true)
    }
}

@Suite("Synced site decoding")
struct SyncedSiteDecodingTests {
    @Test func aRecordFromBeforeTheBranchWasKeptDecodesWithTheDefaults() throws {
        let json =
            #"{"id":"00000000-0000-0000-0000-00000000000A","name":"blog","url":"https://github.com/a/b.git","updatedAt":0,"removed":false}"#
        let site = try JSONDecoder().decode(SyncedSite.self, from: Data(json.utf8))
        #expect(site.branch == "main")
        #expect(site.prefix == "omasiv")
    }
}
