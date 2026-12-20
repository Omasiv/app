import Foundation
import Testing

@testable import OmasivSync

private func library(_ url: String, at seconds: TimeInterval) -> SyncedRepository {
    SyncedRepository(id: "library", url: url, branch: "main", updatedAt: Date(timeIntervalSince1970: seconds))
}

@Suite("Where the Library and the Reader are kept")
struct RepositoryTests {
    @Test func theLaterChoiceWinsInAnyOrder() {
        let x = DeviceState(repositories: [library("https://a.example/one.git", at: 1)])
        let y = DeviceState(repositories: [library("https://a.example/two.git", at: 2)])
        // Chosen at the same time as y's.
        let z = DeviceState(repositories: [library("https://a.example/six.git", at: 2)])
        #expect(DeviceState.merged(x, y).repositories.map(\.url) == ["https://a.example/two.git"])
        #expect(DeviceState.merged(y, z) == DeviceState.merged(z, y))
        #expect(DeviceState.merged(DeviceState.merged(x, y), z) == DeviceState.merged(x, DeviceState.merged(y, z)))
    }

    @Test func anOlderListHasNone() throws {
        let old = Data(#"{"accounts": [], "sites": []}"#.utf8)
        #expect(try JSONDecoder().decode(DeviceState.self, from: old).repositories.isEmpty)
    }

    @Test func aChoiceIsKeptInTheList() throws {
        var state = DeviceState()
        state.upsert(library("https://a.example/one.git", at: 1))
        let back = try JSONDecoder().decode(DeviceState.self, from: JSONEncoder().encode(state))
        #expect(back == state)
    }
}
