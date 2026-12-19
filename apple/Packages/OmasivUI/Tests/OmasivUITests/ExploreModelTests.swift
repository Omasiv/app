import Foundation
import Testing

@testable import OmasivUI

@Suite("Explore screen model")
@MainActor
struct ExploreModelTests {
    @Test func groupsKeepTheOrderTheSourcesGive() async throws {
        let model = ExploreModel(
            dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString))
        await model.load()
        #expect(model.problem == nil)
        #expect(model.groups.first?.name == "Small web")
        #expect(model.groups.contains { $0.name == "Hacker News" })
    }

    @Test func openingAListShowsItsFeeds() async throws {
        let model = ExploreModel(
            dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString))
        await model.load()
        let hn = try #require(model.sources.first { $0.id == "hacker-news" })
        await model.open(hn)
        #expect(model.opened?.feeds.count == 6)
        #expect(model.problem == nil)
    }
}
