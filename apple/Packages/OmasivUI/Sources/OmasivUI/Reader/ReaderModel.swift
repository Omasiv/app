import Foundation
import Observation
import OmasivKit

/// Whose posts the Reader shows.
enum ReaderPlace: Hashable {
    /// What the user's own accounts posted, which `MyPostsModel` has (ADR 0255).
    case myPosts
    case everything
    case folder(String)
    /// A feed, by its id.
    case feed(String)
}

/// A post that is open. The core finds a post in its feed.
struct PostID: Hashable {
    let id: String
    let feed: String

    init(_ post: ReaderItem) { (id, feed) = (post.id, post.sourceId) }
    init(id: String, feed: String) { (self.id, self.feed) = (id, feed) }
}

/// The Reader's feeds and the list of posts (ADR 0147, 0148).
@MainActor
@Observable
final class ReaderModel {
    /// Nil until they have been read.
    private(set) var feeds: [ReaderSource]?
    private(set) var posts: [ReaderItem]?
    /// How many posts the list has, with those that are too old to be in it.
    private(set) var total = 0
    private(set) var place = ReaderPlace.everything
    /// The list has the read posts too.
    private(set) var showsRead = false
    /// What the list is searched for. A search finds read posts too.
    private(set) var words = ""
    private(set) var isRefreshing = false
    var problem: String?
    /// The post that a widget leads to, and its list (ADR 0285). The list's page opens it and clears this.
    var postToOpen: (place: ReaderPlace, post: PostID)?

    /// The feeds of people the user follows whose account has to sign in first, by their ids.
    private(set) var needsSignIn: Set<String> = []
    /// Why such a feed could not be asked at all.
    private(set) var followingProblem: String?

    let keeper: any ReaderKeeper
    /// Asks a feed that needs an account. It returns false when the user has to sign in first.
    @ObservationIgnored var readFollowing: (ReaderSource) async throws -> Bool = { _ in true }
    /// Read marks were saved on this device.
    @ObservationIgnored var onMarks: () -> Void = {}
    /// The requests in progress. A Bluesky session renews only once, so two must not use it at the same time.
    @ObservationIgnored private var asking: [String: Task<Bool, any Error>] = [:]
    private var lastRefresh: Date?
    /// Goes up with each reading of the list, so that a slow one does not take the place of a newer one.
    private var reading = 0
    /// What the user marked, by post, until a reading of the list that began after it was saved. An older one does not have it.
    private var marks: [String: (read: Bool, savedDuring: Int?)] = [:]

    /// How old the posts may be when the Reader opens, before the feeds are asked again.
    static let freshFor: TimeInterval = 15 * 60

    init(keeper: any ReaderKeeper) { self.keeper = keeper }

    // MARK: Names

    /// The feeds that are in the lists of all posts and of the folders.
    private var webFeeds: [ReaderSource] { (feeds ?? []).filter { !$0.isFollowing } }

    /// The feeds of everyone an account follows.
    var following: [ReaderSource] {
        (feeds ?? []).filter(\.isFollowing)
            .sorted { Self.name($0).localizedStandardCompare(Self.name($1)) == .orderedAscending }
    }

    /// The feed of the list, when it is one of those.
    var shownFollowing: ReaderSource? { Self.following(place, in: feeds) }

    private static func following(_ place: ReaderPlace, in feeds: [ReaderSource]?) -> ReaderSource? {
        guard case .feed(let id) = place else { return nil }
        return feeds?.first { $0.id == id && $0.isFollowing }
    }

    var folders: [String] {
        Array(Set(webFeeds.map(\.folder))).filter { !$0.isEmpty }
            .sorted { $0.localizedStandardCompare($1) == .orderedAscending }
    }

    func feeds(in folder: String) -> [ReaderSource] {
        webFeeds.filter { $0.folder == folder }
            .sorted { Self.name($0).localizedStandardCompare(Self.name($1)) == .orderedAscending }
    }

    func feed(_ id: String) -> ReaderSource? { feeds?.first { $0.id == id } }

    nonisolated static func name(_ feed: ReaderSource) -> String {
        feed.title.isEmpty ? URL(string: feed.url)?.host() ?? feed.url : feed.title
    }

    var title: String {
        switch place {
        case .myPosts: "My Posts"
        case .everything: showsRead ? "All posts" : "Unread"
        case .folder(let name): name
        case .feed(let id): feed(id).map(Self.name) ?? "Reader"
        }
    }

    func unread(_ place: ReaderPlace) -> Int {
        Int(feeds(of: place).reduce(0) { $0 + $1.unread })
    }

    /// The feeds of the list that could not be read the last time. One that this build cannot read is not among them.
    var failing: [ReaderSource] {
        feeds(of: place).filter { $0.supported && !$0.lastError.isEmpty && !needsSignIn.contains($0.id) }
    }

    private func feeds(of place: ReaderPlace) -> [ReaderSource] {
        switch place {
        case .myPosts: []
        case .everything: webFeeds
        case .folder(let name): webFeeds.filter { $0.folder == name }
        case .feed(let id): (feeds ?? []).filter { $0.id == id }
        }
    }

    // MARK: The list

    /// Shows another list, or the same one read again. Posts that were read leave a list of unread ones.
    func show(_ place: ReaderPlace, showsRead: Bool? = nil) async {
        let showsRead = showsRead ?? self.showsRead
        if place != self.place || showsRead != self.showsRead { posts = nil }
        self.place = place
        self.showsRead = showsRead
        await read(keepingRead: false)
    }

    /// Searches the list. No words end the search.
    func search(_ text: String) async {
        guard text.trimmed != words else { return }
        words = text.trimmed
        await read(keepingRead: false)
    }

    /// - Parameter keepingRead: what was read since the list was shown stays in it, so that it does not jump under the user.
    func read(keepingRead: Bool) async {
        reading += 1
        let mine = reading
        var query = query
        if !words.isEmpty { query = query.searching(words) }
        // A search has the read posts that it found, and no others.
        let keepingRead = keepingRead && words.isEmpty
        do {
            async let found = keeper.posts(query)
            async let feeds = keeper.feeds()
            let (list, sources) = try await (found, feeds)
            guard mine == reading else { return }
            marks = marks.filter { ($0.value.savedDuring ?? mine) >= mine }
            let read = list.posts.map { post in marks[post.id].map { post.marked($0.read) } ?? post }
            self.feeds = sources
            let kept = keepingRead ? readPosts(missingFrom: list.posts, sources: sources) : []
            posts = kept.isEmpty ? read : (read + kept).sorted { $0.published > $1.published }
            total = Int(list.total) + kept.count
            problem = nil
            // The counts can be as old as the list.
            if !marks.isEmpty { self.feeds = try await keeper.feeds() }
        } catch {
            guard mine == reading else { return }
            problem = AppModel.describe(error)
        }
    }

    private func readPosts(missingFrom list: [ReaderItem], sources: [ReaderSource]) -> [ReaderItem] {
        let (here, followed) = (Set(list.map(\.id)), Set(sources.map(\.id)))
        return (posts ?? []).filter { $0.read && !here.contains($0.id) && followed.contains($0.sourceId) }
    }

    private var query: ReaderPostQuery {
        let (feed, folder) =
            switch place {
            case .everything, .myPosts: ("", "")
            case .folder(let name): ("", name)
            case .feed(let id): (id, "")
            }
        return ReaderPostQuery(
            sourceId: feed, folder: folder, unread: !showsRead && shownFollowing == nil, words: "", limit: 0)
    }

    private func index(of post: PostID) -> Int? { posts?.firstIndex { PostID($0) == post } }

    func isListed(_ post: PostID) -> Bool { index(of: post) != nil }

    /// The post some steps after another in the list, or before it. Nil at the list's ends, and for one that is not in it.
    func neighbour(of post: PostID, _ step: Int) -> ReaderItem? {
        guard let posts, let index = index(of: post), posts.indices.contains(index + step) else { return nil }
        return posts[index + step]
    }

    /// A post's first picture at its full size, with its link. Nil when the post or its picture is gone.
    func picture(of post: PostID) async -> CopyPicture? {
        guard let item = try? await keeper.post(post.id, feed: post.feed) else { return nil }
        return SavedCopy.reply(item.content).pictures.first
    }

    // MARK: Read marks

    /// Marks a post at once in the list, where it stays.
    func setRead(_ post: PostID, _ read: Bool) async { await setRead([post], read) }

    /// Marks several posts. The core takes one feed's at a time; a feed that refuses has its posts put back, and the
    /// others stay marked.
    func setRead(_ posts: [PostID], _ read: Bool) async {
        let changed = posts.filter { mark($0, read) != false }
        guard !changed.isEmpty else { return }
        for post in changed { marks[post.id] = (read, nil) }
        for (feed, posts) in Dictionary(grouping: changed, by: \.feed) {
            do {
                try await keeper.setRead(posts.map(\.id), feed: feed, read: read)
                onMarks()
                for post in posts where marks[post.id]?.read == read { marks[post.id]?.savedDuring = reading }
            } catch {
                // One that was marked the other way meanwhile is not this change's to put back.
                for post in posts where marks[post.id]?.read == read {
                    marks[post.id] = nil
                    _ = mark(post, !read)
                }
                problem = AppModel.describe(error)
            }
        }
        do { feeds = try await keeper.feeds() } catch { problem = AppModel.describe(error) }
    }

    /// - Returns: whether it changed, or nil when the post is not in the list.
    private func mark(_ post: PostID, _ read: Bool) -> Bool? {
        guard let index = posts?.firstIndex(where: { $0.id == post.id }), let old = posts?[index] else { return nil }
        guard old.read != read else { return false }
        posts?[index] = old.marked(read)
        return true
    }

    /// Marks everything in the list read, also what is too old to be shown.
    func markAllRead() async {
        do {
            try await keeper.markRead(query)
            onMarks()
            await read(keepingRead: false)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    // MARK: New posts

    /// Asks the feeds of the list for new posts.
    func refresh() async {
        let ids: [String]
        switch place {
        case .myPosts: return
        case .everything: ids = []
        // The core asks every feed when none is named.
        case .folder, .feed:
            ids = feeds(of: place).filter { !$0.paused || place == .feed($0.id) }.map(\.id)
            if ids.isEmpty { return await read(keepingRead: false) }
        }
        await refresh(ids, keepingRead: false)
    }

    /// Asks every feed that is due, unless that was done a short while ago.
    func refreshIfOld(now: Date = Date()) async {
        if let lastRefresh, now.timeIntervalSince(lastRefresh) < Self.freshFor { return }
        lastRefresh = now
        await refresh([], keepingRead: true)
    }

    /// Asks the feeds of some lists that are due, for a widget (ADR 0285). The Reader doesn't show it as work, and its open list
    /// has the new posts after it.
    /// - Parameter signsIn: also those of people followed, which use the user's account.
    func refreshQuietly(_ places: Set<ReaderPlace>, signsIn: Bool, now: Date = Date()) async {
        guard !isRefreshing, let sources = try? await keeper.feeds() else { return }
        if places.contains(.everything) {
            // The core asks every feed that is due when none is named.
            if lastRefresh.map({ now.timeIntervalSince($0) >= Self.freshFor }) ?? true {
                lastRefresh = now
                try? await keeper.refreshFeeds([])
            }
        } else {
            let due = sources.filter { feed in
                !feed.isFollowing && !feed.paused && feed.supported
                    && (places.contains(.feed(feed.id)) || places.contains(.folder(feed.folder))) && Self.isDue(feed, now: now)
            }
            if !due.isEmpty { try? await keeper.refreshFeeds(due.map(\.id)) }
        }
        if signsIn { await ask(sources.filter { $0.isFollowing && !$0.paused && places.contains(.feed($0.id)) }) }
        if feeds != nil { await read(keepingRead: true) }
    }

    /// A feed's own interval has passed (ADR 0068).
    private static func isDue(_ feed: ReaderSource, now: Date) -> Bool {
        guard feed.everyMinutes > 0, let last = try? Date(feed.lastFetch, strategy: .iso8601) else { return true }
        return now.timeIntervalSince(last) >= TimeInterval(feed.everyMinutes * 60)
    }

    private func refresh(_ ids: [String], keepingRead: Bool) async {
        guard !isRefreshing else { return }
        isRefreshing = true
        defer { isRefreshing = false }
        do {
            let asked = following.filter { ids.isEmpty ? !$0.paused : ids.contains($0.id) }
            let others = ids.filter { id in !asked.contains { $0.id == id } }
            async let people: Void = ask(asked)
            // The core asks every feed when none is named.
            if ids.isEmpty || !others.isEmpty { try await keeper.refreshFeeds(others) }
            await people
            if ids.isEmpty { lastRefresh = Date() }
            await read(keepingRead: keepingRead)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func ask(_ feeds: [ReaderSource]) async {
        for feed in feeds {
            let task = asking[feed.id] ?? Task { try await readFollowing(feed) }
            asking[feed.id] = task
            // What went wrong at the service is kept with the feed. This is the keychain or the like.
            do {
                if try await task.value { needsSignIn.remove(feed.id) } else { needsSignIn.insert(feed.id) }
                followingProblem = nil
            } catch {
                followingProblem = AppModel.describe(error)
            }
            asking[feed.id] = nil
        }
    }

    /// Follows a feed and gets its posts.
    /// - Returns: the feed's id.
    @discardableResult
    func follow(_ found: ReaderCandidate) async throws -> String {
        let added = try await keeper.addFeed(found)
        // A feed that does not answer is followed all the same, and says so in the list.
        if added.isFollowing {
            await ask([added])
        } else if added.supported {
            try? await keeper.refreshFeeds([added.id])
        }
        await read(keepingRead: true)
        return added.id
    }

    /// Follows feeds from a curated list or the directory, and gets their posts.
    func follow(_ feeds: [ExploreFeed], folder: String) async throws {
        try await keeper.followFeeds(
            feeds.map { ExploreFeed(url: $0.url, title: $0.title, folder: folder, kind: $0.kind) })
        await read(keepingRead: true)
        Task { await refresh([], keepingRead: true) }
    }

    /// Follows the feeds in an OPML file, and gets their posts.
    /// - Returns: what to tell the user.
    func importFeeds(from file: URL) async -> String {
        do {
            let text = try await Task.detached {
                let isScoped = file.startAccessingSecurityScopedResource()
                defer { if isScoped { file.stopAccessingSecurityScopedResource() } }
                return try String(contentsOf: file, encoding: .utf8)
            }.value
            let result = try await keeper.importFeeds(text)
            await read(keepingRead: true)
            if result.added > 0 { Task { await refresh([], keepingRead: true) } }
            return Self.describe(result)
        } catch let error as OmasivError where error.code == "invalid" {
            return error.ref.isEmpty
                ? "It isn't an OPML file. Nothing was added."
                : "\u{201C}\(error.ref)\u{201D} in it isn't a web address. Nothing was added."
        } catch let error as OmasivError {
            return AppModel.describe(error)
        } catch {
            return "The file can't be read. Nothing was added."
        }
    }

    /// The feeds as a file that other readers can import.
    func exportFeeds() async throws -> ExportFile {
        ExportFile(name: "omasiv-feeds.opml", type: .opml, data: Data(try await keeper.exportFeeds().utf8))
    }

    static func describe(_ result: ReaderImport) -> String {
        if result.added == 0 {
            return result.skipped == 0 ? "It has no feeds." : "You follow all of its feeds already."
        }
        let added = result.added == 1 ? "1 feed was added." : "\(result.added) feeds were added."
        return result.skipped == 0 ? added : "\(added) You follow \(result.skipped) of them already."
    }

    // MARK: Managing feeds

    /// Makes one change to several feeds.
    func change(_ ids: [String], _ change: ReaderSourceChange) async throws {
        guard !ids.isEmpty, !change.fields.isEmpty else { return }
        try await keeper.changeFeeds(ids, change)
        await read(keepingRead: true)
    }

    /// The feeds whose sites say that they have a new address.
    var moved: [ReaderSource] { (feeds ?? []).filter { !$0.movedTo.isEmpty } }

    /// - Returns: the names of the feeds whose new address can't be read.
    func followMoves(_ ids: [String]) async throws -> [String] {
        let names = ids.reduce(into: [:]) { $0[$1] = feed($1).map(Self.name) }
        let failed = try await keeper.followMoves(ids)
        await read(keepingRead: true)
        return failed.compactMap { names[$0] }
    }

    func unfollow(_ ids: [String]) async throws {
        guard !ids.isEmpty else { return }
        try await keeper.removeFeeds(ids)
        await read(keepingRead: true)
    }
}

extension ReaderPostQuery {
    func searching(_ words: String) -> ReaderPostQuery {
        ReaderPostQuery(sourceId: sourceId, folder: folder, unread: false, words: words, limit: limit)
    }
}

extension ReaderItem {
    func marked(_ read: Bool) -> ReaderItem {
        ReaderItem(
            id: id, sourceId: sourceId, title: title, url: url, author: author, boostedBy: boostedBy,
            published: published, summary: summary,
            content: content, comments: comments, tags: tags, image: image, read: read, ref: ref,
            imageShape: imageShape, social: social, enclosure: enclosure)
    }
}
