import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let past = Date(timeIntervalSince1970: 1_000)
private let micropubURL = "https://blog.example/micropub"

@MainActor
private func message(_ body: @MainActor () async throws -> Void) async -> String? {
    do {
        try await body()
        return nil
    } catch {
        return AppModel.describe(error)
    }
}

private func record(
    _ service: Service, _ identity: String, label: String? = nil, at date: Date = past, removed: Bool = false
) -> SyncedServiceAccount {
    SyncedServiceAccount(
        id: SyncedServiceAccount.id(service: service.rawValue, identity: identity), service: service.rawValue,
        identity: identity, label: label ?? identity, updatedAt: date, removed: removed)
}

@Suite("Service accounts in the app")
@MainActor
struct ServiceModelTests {
    private let keys = ["k1": "sid", "k2": "sid", "k3": "other"]

    private func secret(_ device: Device, _ account: SyncedServiceAccount) async throws -> GitCredential? {
        let service = try #require(Service(rawValue: account.service))
        return try await device.store.load(key: service.secretKey(account.id))
    }

    @Test func aRefusedKeyIsNotSaved() async throws {
        // The store refuses saves too, so a save before the check would give another message.
        let store = FaultyStore([:])
        await store.refuse(saves: true)
        var device = Device()
        device.store = store
        device.services = FakeServices()
        let model = await device.launch()
        #expect(await message { _ = try await model.addDevto(key: "bad", label: "") } == "dev.to refused the key.")
        #expect(
            await message { _ = try await model.addMicropub(endpoint: micropubURL, token: "bad") }
                == "Micropub refused the token.")
        #expect(await message { _ = try await model.addDevto(key: " ", label: "") } == "Enter the dev.to key.")
        #expect(
            await message { _ = try await model.addMicropub(endpoint: "http://blog.example", token: "t") }
                == "The endpoint must start with https://.")
        #expect(model.services.isEmpty)
    }

    @Test func aFailedSaveListsNothing() async throws {
        let store = FaultyStore([:])
        await store.refuse(saves: true)
        var device = Device()
        device.store = store
        device.services = FakeServices(devto: keys)
        let model = await device.launch()
        #expect(await message { _ = try await model.addDevto(key: "k1", label: "") } == "locked")
        #expect(model.services.isEmpty)
    }

    @Test func accountsAreNamedAfterTheService() async throws {
        var device = Device()
        device.services = FakeServices(devto: keys, micropub: ["t"])
        let model = await device.launch()
        let devto = try await model.addDevto(key: " k1 ", label: "")
        let micropub = try await model.addMicropub(endpoint: " \(micropubURL) ", token: "t")
        #expect(devto.label == "sid" && devto.identity == "sid")
        #expect(micropub.label == "blog.example" && micropub.address == micropubURL)
        #expect(try await secret(device, devto)?.token == "k1")
        #expect(try await secret(device, micropub)?.token == "t")
        #expect(await model.hasSecret(for: devto))
    }

    @Test func anAccountIsAddedOnce() async throws {
        var device = Device()
        device.services = FakeServices(devto: keys)
        let model = await device.launch()
        let first = try await model.addDevto(key: "k1", label: "Work")
        let again = try await model.addDevto(key: "k2", label: "")
        #expect(model.services.map(\.id) == [first.id])
        #expect(again.label == "Work")
        #expect(try await secret(device, first)?.token == "k2")
        #expect(try await model.addDevto(key: "k2", label: "Home").label == "Home")
    }

    @Test func aReplacementMustBeTheSameAccount() async throws {
        var device = Device()
        device.services = FakeServices(devto: keys)
        let model = await device.launch()
        let account = try await model.addDevto(key: "k1", label: "Work")
        #expect(
            await message { try await model.replaceSecret("k3", for: account) } == "That is a different account.")
        #expect(try await secret(device, account)?.token == "k1")
        try await model.replaceSecret("k2", for: account)
        #expect(try await secret(device, account)?.token == "k2")
        #expect(model.services.map(\.label) == ["Work"])
    }

    @Test func anAccountRemovedDuringItsReplacementStaysRemoved() async throws {
        let services = FakeServices(devto: keys)
        var device = Device()
        device.services = services
        let model = await device.launch()
        let account = try await model.addDevto(key: "k1", label: "")
        await services.gate.arm()
        let replacing = Task { await message { try await model.replaceSecret("k2", for: account) } }
        await services.gate.untilHeld()
        try await model.removeService(account)
        await services.gate.open()
        #expect(await replacing.value == "This account was removed. Add it again instead.")
        #expect(model.services.isEmpty)
        #expect(try await secret(device, account) == nil)
    }

    @Test func removingDeletesTheSecretFirst() async throws {
        let store = FaultyStore([:])
        var device = Device()
        device.store = store
        device.services = FakeServices(devto: keys)
        let model = await device.launch()
        let account = try await model.addDevto(key: "k1", label: "")
        await store.refuse(removals: true)
        #expect(await message { try await model.removeService(account) } == "locked")
        #expect(model.services.map(\.id) == [account.id])
        await store.refuse()
        try await model.removeService(account)
        #expect(model.services.isEmpty)
        #expect(try await secret(device, account) == nil)
    }

    @Test func aRemovalFromAnotherDeviceDeletesTheSessionHere() async throws {
        let cloud = MemoryStateBacking()
        var (phone, mac) = (Device(), Device())
        phone.cloud = cloud
        mac.cloud = cloud
        let account = record(.bluesky, "did:plc:a")
        try phone.seed(DeviceState(services: [account]))
        try mac.seed(DeviceState(services: [account]))
        let session = GitCredential(provider: "bluesky", username: "m", token: "c")
        try await mac.store.save(session, key: GitCredential.key(session: account.id))
        let macModel = await mac.launch()
        #expect(macModel.services.count == 1)
        try await (await phone.launch()).removeService(account)
        await macModel.refresh()
        #expect(macModel.services.isEmpty)
        #expect(try await secret(mac, account) == nil)
    }

    /// The removing device already deleted a shared secret. One that is here now may be a newer sign-in of its own.
    @Test func anArrivingRemovalLeavesASharedSecretAlone() async throws {
        let account = record(.devto, "sid", removed: true)
        let device = Device()
        try device.seed(DeviceState(services: [account]))
        try await device.store.setSynchronizable(true)
        let credential = GitCredential(provider: "devto", username: "sid", token: "newer")
        try await device.store.save(credential, key: GitCredential.key(service: account.id))
        _ = await device.launch()
        #expect(try await secret(device, account)?.token == "newer")
    }

    /// The key was only on this device, so nobody else has deleted it. Moving it to iCloud first would keep it for ever.
    @Test func turningSyncOnDoesNotShareARemovedAccountsKey() async throws {
        let cloud = GatedCloud()
        var device = Device()
        device.cloud = cloud
        device.services = FakeServices(devto: ["k1": "sid", "k3": "other"])
        try device.seed(DeviceState(), syncs: false)
        let model = await device.launch()
        let account = try await model.addDevto(key: "k1", label: "")
        let kept = try await model.addDevto(key: "k3", label: "")
        var removal = account
        removal.removed = true
        removal.updatedAt = Date().addingTimeInterval(60)
        try await cloud.inner.inner(DeviceState(services: [removal]))
        // Without iCloud the removal is not known yet, so nothing may move.
        await cloud.setCut(true)
        await #expect(throws: OmasivError.self) { try await model.setICloudSync(true) }
        #expect(try await !device.store.isShared(key: GitCredential.key(service: account.id)))
        await cloud.setCut(false)
        await model.refresh()
        #expect(model.services.map(\.id) == [kept.id])
        #expect(try await secret(device, account) == nil)
        #expect(try await device.store.isShared(key: GitCredential.key(service: kept.id)))
    }

    /// The endpoint is synced and shown, so a secret in it would be too.
    @Test func anEndpointWithASecretInItIsRefused() async throws {
        var device = Device()
        device.services = FakeServices(micropub: ["t"])
        let model = await device.launch()
        let refusal = "Leave names, passwords and tokens out of the endpoint."
        for endpoint in ["https://me:pw@blog.example/mp", "https://blog.example/mp?access_token=x"] {
            #expect(
                await message { _ = try await model.addMicropub(endpoint: endpoint, token: "t") } == refusal)
        }
        for endpoint in ["https://key:secret@s3.example.com", "https://s3.example.com?X-Amz-Signature=x"] {
            let text = await message {
                _ = try await model.addStorage(
                    label: "A", endpoint: endpoint, region: "", accessKey: "k", secret: "s")
            }
            #expect(text == refusal)
        }
        #expect(model.services.isEmpty)
        // WordPress without pretty addresses has its endpoint in the query.
        try await model.addMicropub(endpoint: "https://blog.example/?micropub=endpoint", token: "t")
        #expect(model.services.count == 1)
    }

    @Test func anAccountAddedAgainKeepsItsNewSecret() async throws {
        let cloud = MemoryStateBacking()
        var device = Device()
        device.cloud = cloud
        device.services = FakeServices(devto: keys)
        // Another device's older removal is in iCloud, and the account is added again here.
        let account = record(.devto, "sid", removed: true)
        try await cloud.inner(DeviceState(services: [account]))
        try device.seed(DeviceState())
        let model = await device.launch()
        #expect(model.services.isEmpty)
        let added = try await model.addDevto(key: "k1", label: "")
        await model.refresh()
        #expect(model.services.map(\.id) == [added.id])
        #expect(try await secret(device, added)?.token == "k1")
    }

    @Test func aChangeDuringASyncIsKept() async throws {
        let cloud = GatedCloud()
        var device = Device()
        device.cloud = cloud
        device.services = FakeServices(devto: keys)
        try device.seed(DeviceState())
        let model = await device.launch()
        await cloud.gate.arm()
        let sync = Task { await model.refresh() }
        await cloud.gate.untilHeld()
        let added = try await model.addDevto(key: "k1", label: "")
        await cloud.gate.open()
        await sync.value
        #expect(model.services.map(\.id) == [added.id])
        #expect(try await secret(device, added)?.token == "k1")
    }
}

extension MemoryStateBacking {
    /// Puts a list in iCloud, as another device would.
    fileprivate func inner(_ state: DeviceState) async throws {
        _ = try await replace(state, key: "omasiv.device-state.test.v2", ifVersion: nil)
    }
}

@Suite("Object storage in the app")
@MainActor
struct StorageModelTests {
    private let endpoint = "https://abc.r2.cloudflarestorage.com"

    private func added(_ device: Device, _ model: AppModel) async throws -> SyncedServiceAccount {
        try await model.addStorage(
            label: "My R2", endpoint: endpoint, region: "", accessKey: " AK ", secret: " SK ")
    }

    @Test func aStorageNeedsAnHttpsEndpointAndBothKeys() async throws {
        var device = Device()
        device.services = FakeServices()
        let model = await device.launch()
        func add(_ label: String, _ endpoint: String, _ key: String, _ secret: String) async -> String? {
            await message {
                _ = try await model.addStorage(
                    label: label, endpoint: endpoint, region: "", accessKey: key, secret: secret)
            }
        }
        #expect(await add("A", "http://s3.example.com", "k", "s") == "The endpoint must start with https://.")
        #expect(
            await add("A", "https://<account>.r2.cloudflarestorage.com", "k", "s")
                == "Replace <account> in the endpoint with your own.")
        #expect(await add(" ", endpoint, "k", "s") == "Enter a name for the storage.")
        #expect(await add("A", endpoint, "", "s") == "Enter both keys.")
        #expect(await add("A", endpoint, "k", " ") == "Enter both keys.")
        #expect(model.services.isEmpty)
    }

    @Test func aSitesBucketGetsTheKeysOfTheStorageWithItsEndpoint() async throws {
        var device = Device()
        device.services = FakeServices()
        let model = await device.launch()
        _ = try await added(device, model)
        func bucket(_ name: String, _ endpoint: String) -> SchemaMedia {
            SchemaMedia(name: name, storage: "s3", s3: SchemaS3(endpoint: endpoint, bucket: "b"))
        }
        let found = await model.storageIdentities(for: [
            bucket("cdn", " https://ABC.r2.cloudflarestorage.com/ "), bucket("other", "https://s3.example.com"),
            bucket("none", ""), SchemaMedia(name: "images", input: "public/images"),
        ])
        #expect(
            found == [
                MediaS3Identity(target: "cdn", endpoint: endpoint, region: "auto", accessKey: "AK", secret: "SK")
            ], "the keys go to the storage they were entered for, and to no other bucket")
    }

    @Test func aStorageKeepsItsKeysInTheKeychain() async throws {
        var device = Device()
        device.services = FakeServices()
        let model = await device.launch()
        let storage = try await added(device, model)
        #expect(storage.label == "My R2" && storage.address == endpoint)
        #expect(storage.region == "auto", "R2 has one region, so an empty one is filled in")
        let saved = try await device.store.load(key: GitCredential.key(service: storage.id))
        #expect(saved?.username == "AK" && saved?.token == "SK")
        let two = try await added(device, model)
        #expect(two.id != storage.id && model.services.count == 2)
    }

    @Test func editingWithEmptyKeysKeepsTheSavedOnes() async throws {
        var device = Device()
        device.services = FakeServices()
        let model = await device.launch()
        let storage = try await added(device, model)
        func edit(_ key: String, _ secret: String) async throws {
            try await model.updateStorage(
                storage, label: "Photos", endpoint: endpoint, region: "eu", accessKey: key, secret: secret)
        }
        try await edit("", "")
        #expect(model.services.map(\.label) == ["Photos"] && model.services[0].region == "eu")
        let key = GitCredential.key(service: storage.id)
        #expect(try await device.store.load(key: key)?.token == "SK")
        #expect(await message { try await edit("AK2", "") } == "Enter both keys, or leave both empty.")
        try await edit("AK2", "SK2")
        #expect(try await device.store.load(key: key)?.username == "AK2")
    }

    /// Keys are only for the server they were entered for.
    @Test func aNewServerNeedsItsKeysAgain() async throws {
        var device = Device()
        device.services = FakeServices()
        let model = await device.launch()
        let storage = try await added(device, model)
        let text = await message {
            try await model.updateStorage(
                storage, label: "My R2", endpoint: "https://s3.other.example", region: "", accessKey: "", secret: "")
        }
        #expect(text == "Enter both keys for the new endpoint.")
        #expect(model.services[0].address == endpoint)
    }

    @Test func theTestUsesTheSavedKeysAndTheGivenBucket() async throws {
        let services = FakeServices()
        var device = Device()
        device.services = services
        let model = await device.launch()
        let storage = try await added(device, model)
        try await model.testStorage(storage, bucket: " photos ")
        #expect(await services.asked == ["storage \(endpoint) auto AK SK photos"])
        #expect(await message { try await model.testStorage(storage, bucket: " ") } == "Enter a bucket.")
        try await device.store.remove(key: GitCredential.key(service: storage.id))
        #expect(
            await message { try await model.testStorage(storage, bucket: "photos") }
                == "This device has no keys for My R2.")
    }
}

@Suite("Which sites use an account")
@MainActor
struct ServiceUsesTests {
    /// One site is fine, and the other is not on this device or its settings cannot be read.
    @Test func aSiteThatCannotBeReadNamesNoAccount() async throws {
        func site(_ name: String) -> SyncedSite {
            let url = "https://github.com/a/\(name).git"
            return SyncedSite(
                id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: name, url: url, updatedAt: past)
        }
        let account = record(.devto, "sid")
        var device = Device()
        device.services = FakeServices(sites: [
            site("blog").id: SiteServices(bluesky: [], fediverse: "", micropub: "", devto: "sid")
        ])
        try device.seed(DeviceState(sites: [site("blog"), site("gone")], services: [account]))
        let model = await device.launch()
        #expect(await model.serviceUses() == [account.id: ["blog"]])
    }
}

@Suite("An open service page")
@MainActor
struct OpenServicePageTests {
    private func badge(_ status: ServiceStatus, _ model: AppModel, _ service: Service) -> String? {
        status.accounts(model, service: service).rows.first?.badge
    }

    /// iCloud Keychain says nothing when a key arrives, so the page looks for the one it misses.
    @Test(.timeLimit(.minutes(1))) func aKeyThatArrivesLaterIsFound() async throws {
        let account = record(.devto, "sid")
        let device = Device()
        try device.seed(DeviceState(services: [account]))
        let model = await device.launch()
        let status = ServiceStatus()
        let open = Task { await status.follow(model, every: .milliseconds(10)) }
        while badge(status, model, .devto) == nil { await Task.yield() }
        try await device.store.save(
            GitCredential(provider: "devto", username: "sid", token: "k"), key: GitCredential.key(service: account.id))
        // It ends by itself once nothing is missing.
        await open.value
        #expect(badge(status, model, .devto) == nil)
    }

    /// A key cannot arrive with sync off, and a Bluesky sign-in never leaves its device.
    @Test(.timeLimit(.minutes(1)), arguments: [(Service.devto, false), (.bluesky, true)])
    func aKeyThatCannotArriveIsNotWaitedFor(service: Service, syncs: Bool) async throws {
        let device = Device()
        try device.seed(DeviceState(services: [record(service, "sid")]), syncs: syncs)
        let model = await device.launch()
        let status = ServiceStatus()
        await status.follow(model, every: .milliseconds(10))
        #expect(badge(status, model, service) != nil)
    }

    @Test func theSitesAreReadAgainWhenTheyChange() async throws {
        let url = "https://github.com/a/blog.git"
        let site = SyncedSite(
            id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: "blog", url: url, updatedAt: past)
        let device = Device()
        try device.seed(DeviceState(sites: [site], services: [record(.devto, "sid")]))
        let model = await device.launch()
        let before = ServiceStatus.Inputs(model)
        #expect(ServiceStatus.Inputs(model) == before)
        try await model.removeSite(#require(model.sites.first))
        #expect(ServiceStatus.Inputs(model) != before)
    }
}
