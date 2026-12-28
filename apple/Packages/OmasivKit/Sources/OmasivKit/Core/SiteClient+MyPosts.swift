import Foundation
import OmasivCore

/// Reads what the user's own accounts posted (ADR 0255): the core, or a stand-in for tests.
public protocol MyPostsKeeper: Sendable {
    /// One page of an account's posts. network is "bluesky" or "fediverse". Only the fediverse needs `server` and `token`.
    /// - Parameter from: the `next` of the page before; "" for the first.
    func myPosts(_ network: String, account: String, server: String, token: String, from: String) async throws
        -> MyPostsPage
    /// The posts that a site's published entries link to. It fetches the entries this device does not have.
    func myPostsLinks(_ site: Site) async throws -> [MyPostsLink]
    /// The rows of the pages. They also come with an error, when how many replies were seen could not be kept.
    func myPostsList(_ query: MyPostsQuery) async -> PostOutcome<MyPostsList>
    func seeMyPosts(_ seen: [MyPostsSeen]) async throws
    /// `myPostsLinks` from what is on this device, without the network (ADR 0259).
    func myPostsLinksHere(_ site: Site) async throws -> [MyPostsLink]
    /// The rows with replies that were neither seen nor told of. The query's filter is not used.
    func untoldMyPosts(_ query: MyPostsQuery) async throws -> [MyPostsUntold]
    func tellMyPosts(_ told: [MyPostsTold]) async throws
    /// How many of the `fresh` newest replies to a post are the account's own. `id` is what the network calls the post.
    func ownReplies(
        _ network: String, account: String, server: String, token: String, id: String, fresh: Int
    ) async throws -> Int
    /// Drops what is kept of an account that was removed.
    func forgetMyPosts(_ network: String, account: String) async throws
}

extension SiteClient: MyPostsKeeper {
    private nonisolated var myPostsFile: String {
        dataDir.appendingPathComponent(Self.shellFolder, isDirectory: true).appendingPathComponent("my-posts.json").path
    }

    public nonisolated func myPosts(
        _ network: String, account: String, server: String, token: String, from: String
    ) async throws -> MyPostsPage {
        try await Task.detached {
            try CoreReply.value(MyPostsPage.self, from: BridgeMyPostsPage(network, account, server, token, from))
        }.value
    }

    public func myPostsLinks(_ site: Site) async throws -> [MyPostsLink] {
        try await onSite(site) { dir, user, token in
            try CoreReply.value(
                [MyPostsLink].self, from: BridgeMyPostsLinks(dir, site.branch, site.prefix, user, token))
        }
    }

    public nonisolated func myPostsList(_ query: MyPostsQuery) async -> PostOutcome<MyPostsList> {
        let file = myPostsFile
        return await Task.detached {
            let json = (try? JSONEncoder().encode(query)).map { String(decoding: $0, as: UTF8.self) } ?? ""
            return CoreReply.outcome(MyPostsList.self, from: BridgeMyPostsList(file, json))
        }.value
    }

    public nonisolated func seeMyPosts(_ seen: [MyPostsSeen]) async throws {
        let (file, json) = (myPostsFile, String(decoding: try JSONEncoder().encode(seen), as: UTF8.self))
        try await Task.detached { _ = try CoreReply.check(BridgeMyPostsSee(file, json)) }.value
    }

    public func myPostsLinksHere(_ site: Site) async throws -> [MyPostsLink] {
        let dir = folder(for: site).path
        return try await Task.detached {
            try CoreReply.value([MyPostsLink].self, from: BridgeMyPostsLinksHere(dir, site.branch, site.prefix))
        }.value
    }

    public nonisolated func untoldMyPosts(_ query: MyPostsQuery) async throws -> [MyPostsUntold] {
        let (file, json) = (myPostsFile, String(decoding: try JSONEncoder().encode(query), as: UTF8.self))
        return try await Task.detached {
            try CoreReply.value([MyPostsUntold].self, from: BridgeMyPostsUntold(file, json))
        }.value
    }

    public nonisolated func tellMyPosts(_ told: [MyPostsTold]) async throws {
        let (file, json) = (myPostsFile, String(decoding: try JSONEncoder().encode(told), as: UTF8.self))
        try await Task.detached { _ = try CoreReply.check(BridgeMyPostsTell(file, json)) }.value
    }

    public nonisolated func ownReplies(
        _ network: String, account: String, server: String, token: String, id: String, fresh: Int
    ) async throws -> Int {
        try await Task.detached {
            try CoreReply.value(
                Int.self, from: BridgeMyPostsOwnReplies(network, account, server, token, id, fresh))
        }.value
    }

    public nonisolated func forgetMyPosts(_ network: String, account: String) async throws {
        let file = myPostsFile
        try await Task.detached { _ = try CoreReply.check(BridgeMyPostsForget(file, network, account)) }.value
    }
}
