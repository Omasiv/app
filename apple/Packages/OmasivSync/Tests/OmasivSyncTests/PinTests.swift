import Foundation
import Testing

@testable import OmasivSync

private let site = UUID()

private func pin(
    _ name: String, label: String = "", pinned: TimeInterval = 1, at seconds: TimeInterval, removed: Bool = false
) -> SyncedPin {
    SyncedPin(
        pin: CollectionPin(siteID: site, collection: name, label: label, icon: ""),
        pinnedAt: Date(timeIntervalSince1970: pinned), updatedAt: Date(timeIntervalSince1970: seconds), removed: removed
    )
}

@Suite("Pinned collections in the synced list")
struct PinTests {
    @Test func pinsFromTwoDevicesAreBothKeptInTheOrderTheyWerePinned() {
        let x = DeviceState(pins: [pin("notes", pinned: 2, at: 2)])
        let y = DeviceState(pins: [pin("posts", pinned: 1, at: 1)])
        #expect(DeviceState.merged(x, y).activePins.map(\.pin.collection) == ["posts", "notes"])
        #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
    }

    @Test func theLaterChangeWinsInAnyOrder() {
        let pinned = DeviceState(pins: [pin("posts", at: 1)])
        let unpinned = DeviceState(pins: [pin("posts", at: 2, removed: true)])
        let again = DeviceState(pins: [pin("posts", pinned: 3, at: 3)])
        #expect(DeviceState.merged(unpinned, pinned).activePins.isEmpty)
        #expect(DeviceState.merged(again, DeviceState.merged(pinned, unpinned)).activePins.count == 1)
        // Changed at the same time on two devices.
        let a = DeviceState(pins: [pin("posts", label: "A", at: 1)])
        let b = DeviceState(pins: [pin("posts", label: "B", at: 1)])
        #expect(DeviceState.merged(a, b) == DeviceState.merged(b, a))
    }

    @Test func pinsAreSavedAndAnOlderListHasNone() throws {
        let state = DeviceState(pins: [pin("posts", at: 1)])
        #expect(try JSONDecoder().decode(DeviceState.self, from: JSONEncoder().encode(state)) == state)
        let old = Data(#"{"accounts": [], "sites": []}"#.utf8)
        #expect(try JSONDecoder().decode(DeviceState.self, from: old).pins.isEmpty)
    }
}
