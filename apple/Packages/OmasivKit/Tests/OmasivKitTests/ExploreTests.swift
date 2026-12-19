import Foundation
import Testing

@testable import OmasivKit

@Suite("Explore through the core")
struct ExploreTests {
    @Test func listsTheCuratedSources() async throws {
        let sources = try await Explore.sources()
        #expect(sources.count == 43)
        #expect(sources.contains { $0.id == "hacker-news" && $0.builtIn })
    }

    @Test func openingABuiltInListNeedsNoNetwork() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let list = try await Explore.list(dataDir: dir, sourceID: "hacker-news", refresh: false)
        #expect(list.feeds.count == 6)
        #expect(!list.stale)
    }

    @Test func anUnknownListIsANotFoundError() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        do {
            _ = try await Explore.list(dataDir: dir, sourceID: "no-such-list", refresh: false)
            Issue.record("an unknown list was accepted")
        } catch let e as OmasivError {
            #expect(e.code == "notFound")
        }
    }
}
