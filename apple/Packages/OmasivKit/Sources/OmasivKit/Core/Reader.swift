import Foundation
import OmasivCore

/// Keeps the Reader's feeds and posts on this device (ADR 0066, 0147). The feeds are in the Reader's repository. The posts and
/// what was read are only on this device.
public protocol ReaderKeeper: Sendable {
    /// The feeds, with how many unread posts each has.
    func feeds() async throws -> [ReaderSource]
    /// The posts of a list, newest first, without their text.
    func posts(_ query: ReaderPostQuery) async throws -> ReaderPostList
    /// A post with its text. "notFound" when it is no longer on this device.
    func post(_ id: String, feed: String) async throws -> ReaderItem
    func setRead(_ ids: [String], feed: String, read: Bool) async throws
    /// Marks every post of a list's feeds read.
    func markRead(_ query: ReaderPostQuery) async throws
    /// Merges the read marks that the user's other devices shared into this one's, and says what to send them (ADR 0286).
    func mergeMarks(_ known: [ReaderMarks]) async throws -> ReaderMarksMerged
    /// Asks the feeds for new posts.
    /// - Parameter ids: the feeds to ask. None asks every feed that is due.
    func refreshFeeds(_ ids: [String]) async throws
    /// Asks a feed that is read with the user's own account for new posts (ADR 0157).
    /// - Parameters:
    ///   - account: a Bluesky session's metadata, or a fediverse server's address.
    ///   - secret: the session's credentials, or the token.
    func refreshFollowing(_ id: String, account: String, secret: String) async throws -> ReaderFollowing
    /// The text of a web page, for a post that has only a summary.
    func article(_ url: String) async throws -> ReaderArticle
    /// An episode's chapters, from the chapters file that its feed names (ADR 0161). Nothing is stored.
    func chapters(_ url: String) async throws -> [ReaderChapter]
    /// The Hacker News discussion at an address.
    func discussion(_ url: String) async throws -> HNThread
    /// The feeds at what the user typed: a site, a feed or a handle.
    func findFeeds(_ text: String) async throws -> [ReaderCandidate]
    func addFeed(_ found: ReaderCandidate) async throws -> ReaderSource
    /// The curated lists of feeds (ADR 0091). Nothing is fetched.
    func feedLists() async throws -> [ExploreSource]
    /// A curated list's feeds, from the network or a copy of the last day.
    func feedList(_ id: String) async throws -> ExploreList
    /// One page of the Standard.site directory (ADR 0159). cursor "" is the first; the page's cursor is "" at the end.
    func directoryPage(_ cursor: String) async throws -> ExplorePage
    /// Follows several feeds, each in its folder. Those that are followed already stay as they are.
    func followFeeds(_ feeds: [ExploreFeed]) async throws
    /// Follows the feeds in the text of an OPML file. Those that are followed already stay as they are.
    func importFeeds(_ opml: String) async throws -> ReaderImport
    /// The text of the file of feeds, an OPML file.
    func exportFeeds() async throws -> String
    /// Makes one change to several feeds. "notFound" when one of them is gone, and then nothing is changed.
    func changeFeeds(_ ids: [String], _ change: ReaderSourceChange) async throws
    /// Gives feeds the address that their sites moved them to. The posts and read marks stay.
    /// - Returns: the ids of those whose new address can't be read. They stay as they were.
    func followMoves(_ ids: [String]) async throws -> [String]
    /// Leaves feeds, and deletes their posts from this device.
    func removeFeeds(_ ids: [String]) async throws
}

extension ReaderSource {
    public static let blueskyFollowing = "bluesky-following"
    public static let fediverseFollowing = "fediverse-following"

    /// The posts of everyone an account of the user follows. They are only in their own list, and are not counted as unread.
    public var isFollowing: Bool { [Self.blueskyFollowing, Self.fediverseFollowing].contains(kind) }
}

extension ReaderSourceChange {
    /// A change to the fields that are given.
    public init(
        title: String? = nil, folder: String? = nil, paused: Bool? = nil, readable: Bool? = nil,
        everyMinutes: Int64? = nil
    ) {
        let given = [
            ("title", title != nil), ("folder", folder != nil), ("paused", paused != nil),
            ("readable", readable != nil), ("everyMinutes", everyMinutes != nil),
        ]
        self.init(
            fields: given.filter(\.1).map(\.0), title: title ?? "", folder: folder ?? "", paused: paused ?? false,
            readable: readable ?? false, everyMinutes: everyMinutes ?? 0)
    }
}

extension SiteClient: ReaderKeeper {
    public nonisolated func feeds() async throws -> [ReaderSource] {
        let dir = repositoriesDir
        return try await Self.readerCall { try CoreReply.value([ReaderSource].self, from: BridgeReaderSources(dir)) }
    }

    public nonisolated func posts(_ query: ReaderPostQuery) async throws -> ReaderPostList {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(query))
        return try await Self.readerCall {
            try CoreReply.value(ReaderPostList.self, from: BridgeReaderPosts(dir, json))
        }
    }

    public nonisolated func post(_ id: String, feed: String) async throws -> ReaderItem {
        let dir = repositoriesDir
        return try await Self.readerCall { try CoreReply.value(ReaderItem.self, from: BridgeReaderPost(dir, feed, id)) }
    }

    public nonisolated func setRead(_ ids: [String], feed: String, read: Bool) async throws {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(ids))
        try await Self.readerCall { try CoreReply.empty(BridgeReaderSetRead(dir, feed, json, read)) }
    }

    public nonisolated func markRead(_ query: ReaderPostQuery) async throws {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(query))
        try await Self.readerCall { try CoreReply.empty(BridgeReaderMarkPostsRead(dir, json)) }
    }

    public nonisolated func mergeMarks(_ known: [ReaderMarks]) async throws -> ReaderMarksMerged {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(known))
        return try await Self.readerCall { try CoreReply.value(ReaderMarksMerged.self, from: BridgeReaderMergeMarks(dir, json)) }
    }

    public nonisolated func refreshFeeds(_ ids: [String]) async throws {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(ids))
        // What went wrong with a feed is kept with it.
        _ = try await Self.readerCall {
            try CoreReply.value([ReaderOutcome].self, from: BridgeReaderRefresh(dir, json))
        }
    }

    public nonisolated func refreshFollowing(
        _ id: String, account: String, secret: String
    ) async throws -> ReaderFollowing {
        let dir = repositoriesDir
        return try await Self.readerCall {
            try CoreReply.value(ReaderFollowing.self, from: BridgeReaderRefreshFollowing(dir, id, account, secret))
        }
    }

    public nonisolated func chapters(_ url: String) async throws -> [ReaderChapter] {
        try await Self.readerCall { try CoreReply.value([ReaderChapter].self, from: BridgeReaderChapters(url)) }
    }

    public nonisolated func article(_ url: String) async throws -> ReaderArticle {
        try await Self.readerCall { try CoreReply.value(ReaderArticle.self, from: BridgeReaderReadArticle(url)) }
    }

    public nonisolated func discussion(_ url: String) async throws -> HNThread {
        try await Self.readerCall { try CoreReply.value(HNThread.self, from: BridgeReaderHNThread(url)) }
    }

    public nonisolated func findFeeds(_ text: String) async throws -> [ReaderCandidate] {
        try await Self.readerCall { try CoreReply.value([ReaderCandidate].self, from: BridgeReaderDiscover(text)) }
    }

    public nonisolated func addFeed(_ found: ReaderCandidate) async throws -> ReaderSource {
        let dir = repositoriesDir
        return try await Self.readerCall {
            try CoreReply.value(
                ReaderSource.self, from: BridgeReaderAddSource(dir, found.kind, found.url, found.title, ""))
        }
    }

    public nonisolated func feedLists() async throws -> [ExploreSource] { try await Explore.sources() }

    public nonisolated func feedList(_ id: String) async throws -> ExploreList {
        try await Explore.list(dataDir: URL(fileURLWithPath: repositoriesDir), sourceID: id, refresh: false)
    }

    public nonisolated func directoryPage(_ cursor: String) async throws -> ExplorePage {
        try await Task.detached { try CoreReply.value(ExplorePage.self, from: BridgeExploreDirectory(cursor)) }.value
    }

    public nonisolated func followFeeds(_ feeds: [ExploreFeed]) async throws {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(feeds))
        _ = try await Self.readerCall {
            try CoreReply.value(ExploreFollowed.self, from: BridgeExploreFollow(dir, json, ""))
        }
    }

    public nonisolated func importFeeds(_ opml: String) async throws -> ReaderImport {
        let dir = repositoriesDir
        return try await Self.readerCall {
            try CoreReply.value(ReaderImport.self, from: BridgeReaderImportOPML(dir, opml))
        }
    }

    public nonisolated func exportFeeds() async throws -> String {
        let dir = repositoriesDir
        return try await Self.readerCall { try CoreReply.value(String.self, from: BridgeReaderExportOPML(dir)) }
    }

    public nonisolated func changeFeeds(_ ids: [String], _ change: ReaderSourceChange) async throws {
        let (dir, ids, json) = (repositoriesDir, try Self.readerJSON(ids), try Self.readerJSON(change))
        try await Self.readerCall { try CoreReply.empty(BridgeReaderChangeSources(dir, ids, json)) }
    }

    public nonisolated func followMoves(_ ids: [String]) async throws -> [String] {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(ids))
        return try await Self.readerCall {
            try CoreReply.value(ReaderMoves.self, from: BridgeReaderFollowMoves(dir, json)).failed
        }
    }

    public nonisolated func removeFeeds(_ ids: [String]) async throws {
        let (dir, json) = (repositoriesDir, try Self.readerJSON(ids))
        try await Self.readerCall { try CoreReply.empty(BridgeReaderRemoveSources(dir, json)) }
    }

    private nonisolated static func readerJSON(_ value: some Encodable) throws -> String {
        String(decoding: try JSONEncoder().encode(value), as: UTF8.self)
    }

    private nonisolated static func readerCall<T: Sendable>(
        _ call: @escaping @Sendable () throws -> T
    ) async throws -> T {
        try await Task.detached { try call() }.value
    }
}
