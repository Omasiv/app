import Foundation
import Testing

@testable import OmasivKit

@Suite("The Reader in the core")
struct ReaderTests {
    @Test func aFeedIsFollowedAndItsListIsEmptyUntilItIsRead() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        defer { try? FileManager.default.removeItem(at: dir) }
        let client = SiteClient(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        try await client.create(.reader)
        #expect(try await client.feeds().isEmpty)

        let found = ReaderCandidate(kind: "feed", url: "https://blog.example/feed.xml", title: "Blog")
        let added = try await client.addFeed(found)
        #expect(added.title == "Blog" && added.supported && added.unread == 0)
        #expect(try await client.feeds().map(\.id) == [added.id])
        let all = ReaderPostQuery(sourceId: "", folder: "", unread: true, limit: 0)
        #expect(try await client.posts(all) == ReaderPostList(posts: [], total: 0))
        try await client.markRead(all)
        try await client.setRead(["x"], feed: added.id, read: true)
        await #expect { try await client.addFeed(found) } throws: { ($0 as? OmasivError)?.code == "alreadyExists" }
        await #expect { try await client.post("x", feed: added.id) } throws: {
            ($0 as? OmasivError)?.code == "notFound"
        }

        try await client.changeFeeds([added.id], ReaderSourceChange(title: "Mine", folder: "Code", everyMinutes: 60))
        let changed = try await client.feeds()[0]
        #expect(changed.title == "Mine" && changed.folder == "Code" && changed.everyMinutes == 60 && !changed.paused)
        try await client.changeFeeds([added.id], ReaderSourceChange(paused: true))
        let paused = try await client.feeds()[0]
        #expect(paused.paused && paused.title == "Mine" && paused.everyMinutes == 60)
        try await client.removeFeeds([added.id])
        #expect(try await client.feeds().isEmpty)
    }
}
