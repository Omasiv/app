import Foundation
import Testing

@testable import OmasivSync

private let early = Date(timeIntervalSince1970: 1_000)
private let late = Date(timeIntervalSince1970: 2_000)

private func account(
    _ identity: String, service: String = "devto", label: String? = nil, at date: Date = early, removed: Bool = false
) -> SyncedServiceAccount {
    SyncedServiceAccount(
        id: SyncedServiceAccount.id(service: service, identity: identity), service: service, identity: identity,
        label: label ?? identity, updatedAt: date, removed: removed)
}

@Suite("Service accounts")
struct ServiceAccountTests {
    @Test func anAccountHasOneIdOnEveryDevice() {
        // Pinned: another value would make every device's records new ones.
        #expect(
            SyncedServiceAccount.id(service: "devto", identity: "sid").uuidString
                == "B1D96195-F1CB-57FD-B064-9CD1F2F7361C")
        #expect(account("sid").id != account("sid", service: "fediverse").id)
        #expect(account("sid").id != account("sam").id)
    }

    @Test func servicesMergeInAnyOrder() {
        let x = DeviceState(services: [account("sid", label: "One")])
        let y = DeviceState(services: [account("sid", label: "Two"), account("sam", at: late)])
        let z = DeviceState(services: [account("sam", at: early, removed: true)])
        #expect(DeviceState.merged(x, y) == DeviceState.merged(y, x))
        #expect(DeviceState.merged(DeviceState.merged(x, y), z) == DeviceState.merged(x, DeviceState.merged(y, z)))
        #expect(DeviceState.merged(x, y).services.count == 2)
    }

    @Test func activeServicesAreSortedByServiceThenLabel() {
        let state = DeviceState(services: [
            account("zed"), account("Amy"), account("bob", service: "bluesky"), account("gone", removed: true),
        ])
        #expect(state.activeServices.map(\.label) == ["bob", "Amy", "zed"])
    }

    @Test func anOlderListHasNoServices() throws {
        let json = #"{"accounts":[],"sites":[],"deployTokens":[]}"#
        #expect(try JSONDecoder().decode(DeviceState.self, from: Data(json.utf8)).services.isEmpty)
    }

    /// An older build saves the list without the services. This device still has them, and its next sync puts them back.
    @Test func anOlderBuildsListDoesNotDropThem() {
        let here = DeviceState(services: [account("sid")])
        #expect(DeviceState.merged(here, DeviceState()).services == here.services)
        #expect(DeviceState.mergedKeepingChoices(DeviceState(), here).services == here.services)
    }

    @Test func aRemovalWinsOverAnOlderRecord() {
        let merged = DeviceState.merged(
            DeviceState(services: [account("sid")]), DeviceState(services: [account("sid", at: late, removed: true)]))
        #expect(merged.activeServices.isEmpty)
        #expect(merged.services.count == 1)
    }

    @Test func addingAgainWinsOverTheRemoval() {
        let merged = DeviceState.merged(
            DeviceState(services: [account("sid", at: early, removed: true)]),
            DeviceState(services: [account("sid", at: late)]))
        #expect(merged.activeServices.map(\.identity) == ["sid"])
    }

    @Test func aRecordRoundTrips() throws {
        let storage = SyncedServiceAccount(
            id: UUID(), service: "storage", identity: "", label: "My R2", address: "https://x.example", region: "auto",
            updatedAt: late)
        let state = DeviceState(services: [storage])
        #expect(try JSONDecoder().decode(DeviceState.self, from: JSONEncoder().encode(state)) == state)
    }
}
