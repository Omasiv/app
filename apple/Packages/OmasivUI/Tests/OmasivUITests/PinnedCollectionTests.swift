import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("Pinned collections")
@MainActor
struct PinnedCollectionTests {
    private let device = Device()
    private let site = UUID()

    private func syncing(_ cloud: MemoryStateBacking, _ state: DeviceState = DeviceState()) async throws -> AppModel {
        let device = Device(cloud: cloud)
        try device.seed(state)
        return await device.launch()
    }

    private func pin(_ name: String, label: String = "", site other: UUID? = nil) -> CollectionPin {
        CollectionPin(siteID: other ?? site, collection: name, label: label.isEmpty ? name : label, icon: "")
    }

    private func collection(_ name: String, label: String) -> OmasivKit.Collection {
        OmasivKit.Collection(name: name, label: label, path: "", format: "", url: "", icon: "",
            view: ListView(fields: [], sort: [], search: [], defaultSort: "", defaultOrder: ""))
    }

    @Test func aPinIsKeptOnTheDeviceAndTakenAway() async {
        let model = await device.launch()
        model.togglePin(pin("posts"))
        model.togglePin(pin("notes"))
        #expect(await device.launch().collectionPins.map(\.collection) == ["posts", "notes"])
        // The same collection under a new label is still the pinned one.
        #expect(model.isPinned(pin("posts", label: "Writing")))
        #expect(!model.isPinned(pin("posts", site: UUID())))
        model.togglePin(pin("posts", label: "Writing"))
        #expect(await device.launch().collectionPins.map(\.collection) == ["notes"])
    }

    @Test func pinnedCollectionsComeFirstInTheOrderTheyWerePinned() async {
        let model = await device.launch()
        let all = ["a", "b", "c", "d"].map { collection($0, label: $0) }
        #expect(model.pinnedFirst(all, of: site).map(\.name) == ["a", "b", "c", "d"])
        for pin in [pin("d"), pin("b"), pin("gone"), pin("a", site: UUID())] { model.togglePin(pin) }
        #expect(model.pinnedFirst(all, of: site).map(\.name) == ["d", "b", "a", "c"])
    }

    @Test func aPinAndItsRemovalReachTheOtherDevice() async throws {
        let cloud = MemoryStateBacking()
        let (mac, phone) = (try await syncing(cloud), try await syncing(cloud))
        mac.togglePin(pin("posts"))
        await mac.refresh()
        await phone.refresh()
        #expect(phone.isPinned(pin("posts")))
        phone.togglePin(pin("posts"))
        await phone.refresh()
        await mac.refresh()
        #expect(mac.collectionPins.isEmpty)
    }

    @Test func aDeviceThatDoesNotSyncKeepsItsPinsToItself() async throws {
        let cloud = MemoryStateBacking()
        let alone = Device(cloud: cloud)
        try alone.seed(DeviceState(), syncs: false)
        let model = await alone.launch()
        model.togglePin(pin("posts"))
        await model.refresh()
        #expect(model.collectionPins.count == 1)
        #expect(try await syncing(cloud).collectionPins.isEmpty)
    }

    @Test func pinsFromTheSettingsMoveOnce() async throws {
        try device.seed(DeviceState())
        let settings = DeviceSettingsStore(
            file: device.dir.appendingPathComponent("shell", isDirectory: true)
                .appendingPathComponent("device-settings.json"))
        try settings.change { $0.collectionPins = [pin("posts"), pin("notes")] }
        let model = await device.launch()
        #expect(model.collectionPins.map(\.collection) == ["posts", "notes"])
        #expect(try settings.load().collectionPins == nil)
        #expect(try settings.load().iCloudSync == true)
        model.togglePin(pin("posts"))
        #expect(await device.launch().collectionPins.map(\.collection) == ["notes"])
    }

    @Test func removingASiteTakesItsPinsFromEveryDevice() async throws {
        let cloud = MemoryStateBacking()
        let url = "https://github.com/alice/blog"
        let id = SiteIdentity.id(url: url, branch: "main", prefix: "omasiv")
        let blog = SyncedSite(id: id, name: "blog", url: url, updatedAt: Date(timeIntervalSince1970: 1))
        let mac = try await syncing(cloud, DeviceState(sites: [blog]))
        let phone = try await syncing(cloud)
        mac.togglePin(pin("posts", site: id))
        await mac.refresh()
        await phone.refresh()
        #expect(phone.pinnedCollections.map(\.site.name) == ["blog"])
        await mac.removeSite(try #require(mac.sites.first))
        await phone.refresh()
        #expect(mac.collectionPins.isEmpty && phone.collectionPins.isEmpty)
    }

    @Test func aPinOfASiteThatIsNotHereIsKeptButNotShown() async {
        let model = await device.launch()
        model.togglePin(pin("posts"))
        #expect(model.pinnedCollections.isEmpty && model.collectionPins.count == 1)
    }

    @Test func readingASiteBringsLabelsUpToDateAndKeepsAPinItDoesNotKnow() async {
        let model = await device.launch()
        let elsewhere = pin("posts", site: UUID())
        for pin in [pin("posts"), pin("new"), elsewhere] { model.togglePin(pin) }
        model.updatePins(of: site, with: [collection("posts", label: "Writing")])
        #expect(model.collectionPins == [pin("posts", label: "Writing"), pin("new"), elsewhere])
    }
}
