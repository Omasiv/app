import Foundation
import ImageIO
import OmasivKit
import SwiftUI
import Testing
import UniformTypeIdentifiers

@testable import OmasivUI

func feed(
    _ id: String, _ title: String = "", folder: String = "", unread: Int64 = 0, error: String = "",
    supported: Bool = true, paused: Bool = false, readable: Bool = false,
    every: Int64 = 0, icon: String = "", movedTo: String = "",
    kind: String = "feed", url: String? = nil
) -> ReaderSource {
    ReaderSource(
        id: id, kind: kind, url: url ?? "https://\(id).example/feed", title: title, siteUrl: "", folder: folder,
        paused: paused,
        readable: readable, everyMinutes: every, supported: supported, unread: unread, lastFetch: "", lastError: error,
        errorStatus: 0,
        movedTo: movedTo, icon: icon)
}

/// What a post that is from no network has.
let unsaid = said(shown: false)

func said(shown: Bool = true, like: String = "", likes: Int64 = 0, replies: Int64 = 0, mine: Bool = false) -> ReaderSocial {
    ReaderSocial(
        shown: shown, handle: "ana.example", mention: "", visibility: "", warning: "", like: like, likes: likes,
        replies: replies, boosts: 0, mine: mine, closed: false)
}

func post(
    _ id: String, _ feed: String = "a", title: String = "Title", at published: String = "2026-12-20T08:00:00Z",
    url: String = "https://a.example/post", summary: String = "", content: String = "", comments: String = "",
    image: String = "", read: Bool = false, boostedBy: String = "",
    enclosure: ReaderEnclosure = ReaderEnclosure(url: "", type: "", seconds: 0, image: "", chapters: ""),
    ref: String = "", social: ReaderSocial = unsaid
) -> ReaderItem {
    ReaderItem(
        id: id, sourceId: feed, title: title, url: url, author: "", boostedBy: boostedBy, published: published,
        summary: summary,
        content: content, comments: comments, tags: [], image: image, read: read, ref: ref,
        imageShape: 0, social: social, enclosure: enclosure)
}

actor FakeReader: ReaderKeeper {
    var sources: [ReaderSource] = []
    var kept: [ReaderItem] = []
    /// What the next refresh brings.
    var arriving: [ReaderItem] = []
    var found: [ReaderCandidate] = []
    var lists = ["Small Web", "Photography"].map {
        ExploreSource(id: $0, title: $0, description: "", group: "", url: "", license: "", builtIn: false)
    }
    var listed: [ExploreFeed] = []
    var chapterList: [ReaderChapter] = []
    /// The directory's pages by cursor; each says the cursor of the next.
    var directory: [String: ExplorePage] = [:]
    var refusal: OmasivError?
    /// The one feed whose posts can't be marked.
    var refusing = ""
    var thread: HNThread?
    let gate = Gate()
    /// Holds a list that was read already, as a slow device does.
    let listGate = Gate()
    private(set) var asked: [String] = []

    func set(_ change: @Sendable (isolated FakeReader) -> Void) { change(self) }
    private func ask(_ what: String) throws {
        asked.append(what)
        if let refusal { throw refusal }
    }

    func feeds() async throws -> [ReaderSource] {
        sources.map { source in
            let unread = kept.filter { $0.sourceId == source.id && !$0.read }.count
            return feed(
                source.id, source.title, folder: source.folder, unread: Int64(unread), error: source.lastError,
                supported: source.supported, paused: source.paused, readable: source.readable,
                every: source.everyMinutes, icon: source.icon, movedTo: source.movedTo,
                kind: source.kind, url: source.url)
        }
    }
    func posts(_ query: ReaderPostQuery) async throws -> ReaderPostList {
        if let refusal { throw refusal }
        let chosen = sources.filter {
            query.sourceId.isEmpty ? query.folder.isEmpty || $0.folder == query.folder : $0.id == query.sourceId
        }.map(\.id)
        let list = kept.filter { chosen.contains($0.sourceId) && !(query.unread && $0.read) }
            .filter { query.words.isEmpty || $0.title.contains(query.words) }
            .sorted { $0.published > $1.published }
        _ = await listGate.pass()
        return ReaderPostList(posts: list, total: Int64(list.count))
    }
    func post(_ id: String, feed: String) async throws -> ReaderItem {
        guard let item = kept.first(where: { $0.id == id }) else {
            throw OmasivError(code: "notFound", message: "gone")
        }
        return item
    }
    func setRead(_ ids: [String], feed: String, read: Bool) async throws {
        try ask("\(read ? "read" : "unread") \(ids.joined(separator: " "))")
        if feed == refusing { throw OmasivError(code: "unknown", message: "The disk is full") }
        kept = kept.map { ids.contains($0.id) ? $0.marked(read) : $0 }
    }
    func markRead(_ query: ReaderPostQuery) async throws {
        try ask("all read \(query.folder)\(query.sourceId)")
        kept = kept.map { $0.marked(true) }
    }
    /// Merges as the core does, for one mark of each post: the newest wins. `kept` follows.
    var marks: [String: ReaderMarks] = [:]
    func mergeMarks(_ known: [ReaderMarks]) async throws -> ReaderMarksMerged {
        var changed = false
        for their in known where (their.marks.first?.at ?? 0) > (marks[their.sourceId]?.marks.first?.at ?? 0) {
            (marks[their.sourceId], changed) = (their, true)
            for mark in their.marks { kept = kept.map { $0.id == mark.id ? $0.marked(mark.read) : $0 } }
        }
        let send = marks.values.filter { mine in !known.contains(mine) }.sorted { $0.sourceId < $1.sourceId }
        return ReaderMarksMerged(changed: changed, send: send)
    }
    func refreshFeeds(_ ids: [String]) async throws {
        try ask("refresh \(ids.joined(separator: " "))")
        _ = await gate.pass()
        kept += arriving
        arriving = []
    }
    /// The session that the service renewed, if it did.
    var renewed: (account: String, secret: String)?
    var signIn = false
    func refreshFollowing(_ id: String, account: String, secret: String) async throws -> ReaderFollowing {
        try ask("following \(id) \(account) \(secret)")
        _ = await gate.pass()
        if !signIn { kept += arriving.filter { $0.sourceId == id } }
        return ReaderFollowing(
            outcome: ReaderOutcome(sourceId: id, added: 0, notModified: false, title: "", siteUrl: "", error: ""),
            signIn: signIn, account: renewed?.account ?? "", secret: renewed?.secret ?? "")
    }
    func chapters(_ url: String) async throws -> [ReaderChapter] {
        try ask("chapters \(url)")
        return chapterList
    }
    func article(_ url: String) async throws -> ReaderArticle {
        try ask("article")
        return ReaderArticle(url: url, title: "", byline: "", site: "", markdown: "The whole page")
    }
    func discussion(_ url: String) async throws -> HNThread {
        guard let thread else { throw OmasivError(code: "network", message: "offline") }
        return thread
    }
    func findFeeds(_ text: String) async throws -> [ReaderCandidate] {
        try ask("find \(text)")
        return found
    }
    func addFeed(_ found: ReaderCandidate) async throws -> ReaderSource {
        try ask("add \(found.url)")
        let added = feed("new", found.title, kind: found.kind, url: found.url)
        sources.append(added)
        return added
    }
    func feedLists() async throws -> [ExploreSource] { lists }
    func feedList(_ id: String) async throws -> ExploreList {
        guard let list = lists.first(where: { $0.id == id }) else {
            throw OmasivError(code: "notFound", message: "gone")
        }
        return ExploreList(source: list, feeds: listed, fetchedAt: "", stale: false)
    }
    func directoryPage(_ cursor: String) async throws -> ExplorePage {
        try ask("directory \(cursor)")
        return directory[cursor] ?? ExplorePage(publications: [], cursor: "")
    }
    func followFeeds(_ feeds: [ExploreFeed]) async throws {
        try ask("follow \(feeds.map { "\($0.url) \($0.folder) \($0.kind)" }.joined(separator: ", "))")
        sources += feeds.map { feed($0.title, $0.title, folder: $0.folder) }
    }
    func importFeeds(_ opml: String) async throws -> ReaderImport {
        try ask("import \(opml)")
        sources.append(feed("i", "Imported"))
        return ReaderImport(added: 1, skipped: 2)
    }
    func exportFeeds() async throws -> String {
        try ask("export")
        return "<opml/>"
    }
    func changeFeeds(_ ids: [String], _ change: ReaderSourceChange) async throws {
        try ask("change \(ids.joined(separator: " ")): \(change.fields.joined(separator: " "))")
        func new<T>(_ field: String, _ value: T, _ old: T) -> T { change.fields.contains(field) ? value : old }
        sources = sources.map {
            guard ids.contains($0.id) else { return $0 }
            return feed(
                $0.id, new("title", change.title, $0.title), folder: new("folder", change.folder, $0.folder),
                paused: new("paused", change.paused, $0.paused),
                readable: new("readable", change.readable, $0.readable),
                every: new("everyMinutes", change.everyMinutes, $0.everyMinutes))
        }
    }
    func followMoves(_ ids: [String]) async throws -> [String] {
        try ask("move \(ids.joined(separator: " "))")
        return ids.filter { $0 == "bad" }
    }
    func removeFeeds(_ ids: [String]) async throws {
        try ask("remove \(ids.joined(separator: " "))")
        sources.removeAll { ids.contains($0.id) }
        kept.removeAll { ids.contains($0.sourceId) }
    }
}

@Suite("The Reader")
@MainActor
struct ReaderTests {
    private let fake = FakeReader()

    private func reader(_ feeds: [ReaderSource], _ posts: [ReaderItem]) async -> ReaderModel {
        await fake.set { ($0.sources, $0.kept) = (feeds, posts) }
        let reader = ReaderModel(keeper: fake)
        await reader.show(.everything)
        return reader
    }
    private func ids(_ reader: ReaderModel) -> [String] { (reader.posts ?? []).map(\.id) }

    @Test func itOpensOnUnreadPostsOfEveryFeed() async {
        let reader = await reader(
            [feed("a", "A"), feed("b", "B", folder: "Code"), feed("c", folder: "Code")],
            [
                post("1", at: "2026-12-19T08:00:00Z"), post("2", "b", at: "2026-12-20T08:00:00Z"),
                post("3", "b", read: true),
            ])
        #expect(ids(reader) == ["2", "1"] && reader.title == "Unread" && reader.unread(.everything) == 2)
        #expect(reader.folders == ["Code"] && reader.feeds(in: "Code").map(\.id) == ["b", "c"])
        #expect(ReaderModel.name(feed("c")) == "c.example", "a feed without a title has its address")

        await reader.show(.folder("Code"))
        #expect(ids(reader) == ["2"] && reader.title == "Code" && reader.unread(.folder("Code")) == 1)
        await reader.show(.feed("b"), showsRead: true)
        #expect(Set(ids(reader)) == ["2", "3"] && reader.title == "B")
        await reader.show(.everything)
        #expect(reader.title == "All posts" && ids(reader).count == 3)
    }

    @Test func severalFeedsAreChangedAndLeftAtOnce() async throws {
        let reader = await reader([feed("a", "A"), feed("b", "B"), feed("c", "C")], [post("1"), post("2", "b")])
        try await reader.change(["a", "b"], ReaderSourceChange(folder: "Code"))
        #expect(reader.feeds(in: "Code").map(\.id) == ["a", "b"] && reader.feeds(in: "").map(\.id) == ["c"])
        // Read while the list is open, its post goes with the feed all the same.
        await reader.setRead(PostID(post("1")), true)
        try await reader.unfollow(["a", "c"])
        #expect(reader.feeds?.map(\.id) == ["b"] && ids(reader) == ["2"])
        #expect(await fake.asked == ["change a b: folder", "read 1", "remove a c"])

        await fake.set { $0.refusal = OmasivError(code: "notFound", message: "gone") }
        await #expect(throws: OmasivError.self) { try await reader.unfollow(["b"]) }
        #expect(reader.feeds?.map(\.id) == ["b"])
    }

    @Test func aFileOfFeedsIsImported() async throws {
        let reader = await reader([feed("a")], [])
        let file = FileManager.default.temporaryDirectory.appendingPathComponent("\(UUID().uuidString).opml")
        defer { try? FileManager.default.removeItem(at: file) }
        #expect(await reader.importFeeds(from: file) == "The file can't be read. Nothing was added.")
        try Data("feeds".utf8).write(to: file)
        #expect(await reader.importFeeds(from: file) == "1 feed was added. You follow 2 of them already.")
        #expect(reader.feeds?.count == 2)
        #expect(await fake.asked.first == "import feeds")

        await fake.set { $0.refusal = OmasivError(code: "invalid", message: "reader: not an OPML file") }
        #expect(await reader.importFeeds(from: file) == "It isn't an OPML file. Nothing was added.")
        await fake.set { $0.refusal = OmasivError(code: "invalid", message: "", ref: "ftp://x") }
        #expect(await reader.importFeeds(from: file).contains("\u{201C}ftp://x\u{201D}"))
        #expect(ReaderModel.describe(ReaderImport(added: 0, skipped: 3)) == "You follow all of its feeds already.")
        #expect(ReaderModel.describe(ReaderImport(added: 0, skipped: 0)) == "It has no feeds.")
        #expect(ReaderModel.describe(ReaderImport(added: 4, skipped: 0)) == "4 feeds were added.")
    }

    @Test func theFeedsAreExportedAsAFile() async throws {
        let reader = await reader([feed("a")], [])
        let file = try await reader.exportFeeds()
        #expect(file.name == "omasiv-feeds.opml" && file.type.preferredFilenameExtension == "opml")
        #expect(file.data == Data("<opml/>".utf8))
    }

    @Test func feedsAreFoundAndFollowedFromAList() async throws {
        let many = (0..<300).map {
            ExploreFeed(url: "https://s\($0).example/feed", title: "Site \($0)", folder: "x", kind: "feed")
        }
        let odd = [
            many[0], ExploreFeed(url: "nope", title: "Bad", folder: "", kind: "feed"),
            ExploreFeed(url: "https://b.example/f", title: " ", folder: "", kind: "feed"),
        ]
        var pick = FeedPick(many + odd)
        #expect(pick.rows.count == 301 && pick.shown.count == FeedPick.limit && pick.count == 301)
        #expect(pick.rows.last?.name == "b.example", "a feed without a title has its address")
        pick.find(" SITE 29 ")
        #expect(pick.shown.map(\.name) == ["Site 29"] + (290..<300).map { "Site \($0)" })
        pick.toggle(pick.shown[0])
        pick.toggle(pick.shown[1])
        pick.toggle(pick.shown[1])
        pick.find("nothing")
        #expect(pick.shown.isEmpty && pick.feeds.map(\.title) == ["Site 29"], "a search keeps what is selected")

        let reader = await reader([feed("a")], [])
        try await reader.follow(pick.feeds, folder: "Photos")
        #expect(reader.folders == ["Photos"])
        #expect(await fake.asked.first == "follow https://s29.example/feed Photos feed")
    }

    @Test func theDirectoryIsReadPageByPageAndFollowedAsPublications() async throws {
        func pub(_ n: Int) -> ExplorePublication {
            ExplorePublication(
                name: "Pub \(n)", description: "About \(n)", siteURL: "https://p\(n).example",
                address: "at://did:plc:p\(n)/site.standard.publication/self")
        }
        // An empty page, as many relay accounts list nothing, then enough to stop, then the last page.
        let pages = [
            "": ExplorePage(publications: [], cursor: "a"),
            "a": ExplorePage(publications: (0..<25).map(pub), cursor: "b"),
            "b": ExplorePage(publications: [pub(0), pub(25)], cursor: ""),
        ]
        await fake.set { $0.directory = pages }
        let reader = await reader([feed("a")], [])
        var pick = FeedPick([])
        var cursor = try await FeedListForm.pages(reader.keeper, from: "", into: &pick)
        #expect(cursor == "b" && pick.rows.count == 25)
        #expect(pick.rows[0].address == "p0.example", "a row shows the publication's site")
        pick.find("about 7")
        #expect(pick.shown.map(\.name) == ["Pub 7"], "the description is searched")
        pick.toggle(pick.shown[0])
        cursor = try await FeedListForm.pages(reader.keeper, from: cursor, into: &pick)
        #expect(cursor.isEmpty && pick.rows.count == 26, "a publication seen before is not added twice")
        #expect(pick.shown.map(\.name) == ["Pub 7"], "a new page keeps the search")

        try await reader.follow(pick.feeds, folder: FeedListChoice.directory.title)
        #expect(
            await fake.asked.last
                == "follow at://did:plc:p7/site.standard.publication/self Standard.site publications standard-site")
        #expect(FeedListChoice.isDirectory(FeedListChoice.directory))
    }

    @Test func aFieldTakesAnAddressOrATopic() async throws {
        let lists = try await fake.feedLists()
        #expect(AddFeedForm.lists(lists, about: " ").count == 2)
        #expect(AddFeedForm.lists(lists, about: "photo").map(\.title) == ["Photography"])
        #expect(["jane.example", " https://x.example/feed ", "localhost:80"].allSatisfy(AddFeedForm.isAddress))
        #expect(!["", "photography", "Dr. No", "science fiction"].contains(where: AddFeedForm.isAddress))
    }

    @Test func aSearchFindsReadPostsAndEndsWithItsWords() async {
        let reader = await reader(
            [feed("a"), feed("b", folder: "Code")],
            [post("1", title: "Bread"), post("2", title: "Bread two", read: true), post("3", "b", title: "Rain")])
        await reader.search(" Bread ")
        #expect(Set(ids(reader)) == ["1", "2"] && reader.words == "Bread" && reader.title == "Unread")
        // New posts and read marks keep what was found, and nothing else comes in.
        await reader.setRead(PostID(post("1")), true)
        await fake.set { $0.arriving = [post("4", title: "Bread four"), post("5", title: "Sun")] }
        await reader.refreshIfOld()
        #expect(Set(ids(reader)) == ["1", "2", "4"])
        await reader.search("nothing")
        #expect(reader.posts?.isEmpty == true)
        await reader.show(.folder("Code"))
        await reader.search("")
        #expect(ids(reader) == ["3"])
    }

    @Test func anIconIsAskedForOnce() async throws {
        let calls = Calls()
        let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: folder) }
        let icons = FeedIcons(
            pictures: CopyPictures(folder: folder) { _ in
                await calls.add()
                throw CopyPictures.Failure.refused
            })
        let url = try #require(URL(string: "https://a.example/favicon.ico"))
        await icons.load(url)
        await icons.load(url)
        #expect(icons[url]?.image == nil)
        #expect(await calls.count == 1)
    }

    @Test func anIconHasATileOnlyWhereItWouldBeLost() throws {
        func tone(_ color: Double, inset: CGFloat) throws -> IconTone {
            let canvas = try #require(
                CGContext(
                    data: nil, width: 64, height: 64, bitsPerComponent: 8, bytesPerRow: 0,
                    space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue))
            canvas.setFillColor(red: color, green: color, blue: color, alpha: 1)
            canvas.fill(CGRect(x: 0, y: 0, width: 64, height: 64).insetBy(dx: inset, dy: inset))
            return IconTone(try #require(canvas.makeImage()))
        }
        #expect(try tone(1, inset: 20) == .light && tone(0, inset: 20) == .dark && tone(0.5, inset: 20) == .any)
        #expect(try tone(0, inset: 0) == .any && tone(1, inset: 0) == .any, "a full square has its own ground")
        #expect(IconTone.light.tile(in: .dark) == .clear && IconTone.dark.tile(in: .light) == .clear)
        #expect(IconTone.dark.tile(in: .dark) == .white && IconTone.light.tile(in: .light) != .clear)
    }

    @Test func anIconFileGivesItsLargestPicture() async throws {
        let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: folder) }
        let ico = folder.appendingPathComponent("favicon.ico")
        let file = try #require(
            CGImageDestinationCreateWithURL(ico as CFURL, UTType.ico.identifier as CFString, 2, nil))
        for side in [16, 64] {
            let canvas = CGContext(
                data: nil, width: side, height: side, bitsPerComponent: 8, bytesPerRow: 0,
                space: CGColorSpaceCreateDeviceRGB(), bitmapInfo: CGImageAlphaInfo.premultipliedLast.rawValue)
            CGImageDestinationAddImage(file, try #require(canvas?.makeImage()), nil)
        }
        #expect(CGImageDestinationFinalize(file))
        let pictures = CopyPictures(folder: folder.appendingPathComponent("cache")) { request in
            let copy = folder.appendingPathComponent(UUID().uuidString)
            try FileManager.default.copyItem(at: ico, to: copy)
            return (
                copy, URLResponse(url: request.url!, mimeType: nil, expectedContentLength: 0, textEncodingName: nil)
            )
        }
        let icon = try await pictures.thumbnail(#require(URL(string: "https://a.example/favicon.ico")))
        #expect(icon.width == 64)
    }

    private actor Calls {
        private(set) var count = 0
        func add() { count += 1 }
    }

    @Test func feedsGoToTheirNewAddresses() async throws {
        let new = "https://new.example/feed/"
        let reader = await reader([feed("a", "A", movedTo: new), feed("bad", "B", movedTo: new), feed("c")], [])
        #expect(reader.moved.map(\.id) == ["a", "bad"] && FeedText.short(new) == "new.example/feed/")
        #expect(try await reader.followMoves(["a", "bad"]) == ["B"])
        #expect(await fake.asked == ["move a bad"])
    }

    @Test func aFeedsSettingsSaveOnlyWhatChanged() {
        let old = FeedDraft(feed("a", every: 30))
        #expect(old.title == "a.example" && old.change(from: old).fields.isEmpty)
        var draft = old
        (draft.title, draft.folder, draft.paused) = (" Jane ", " Code ", true)
        let change = draft.change(from: old)
        #expect(change.fields == ["title", "folder", "paused"] && change.title == "Jane" && change.folder == "Code")
        #expect(FeedText.intervals(with: 30) == [0, 30, 60, 1440, 10080] && FeedText.intervals(with: 60).count == 4)
        #expect(FeedText.address(feed("a")) == "a.example/feed")
        #expect(FeedText.state(feed("a", error: "404"))?.isProblem == true && FeedText.state(feed("a")) == nil)
        #expect(FeedText.state(feed("a", error: "404", paused: true))?.text == "Paused")
    }

    @Test func aMarkMadeWhileTheListIsReadStays() async {
        let reader = await reader([feed("a")], [post("1"), post("2")])
        await fake.listGate.arm()
        let slow = Task { await reader.read(keepingRead: true) }
        await fake.listGate.untilHeld()
        await reader.setRead(PostID(post("1")), true)
        await fake.listGate.open()
        await slow.value
        #expect(reader.posts?.first { $0.id == "1" }?.read == true && reader.unread(.everything) == 1)

        await reader.setRead(PostID(post("1")), false)
        await reader.read(keepingRead: true)
        #expect(reader.posts?.first { $0.id == "1" }?.read == false && reader.unread(.everything) == 2)
    }

    @Test func aPostHasThoseBesideItInTheList() async {
        let reader = await reader(
            [feed("a"), feed("b")],
            [post("1"), post("2", "b", at: "2026-12-19T08:00:00Z"), post("3", at: "2026-12-18T08:00:00Z")])
        let (first, second) = (PostID(post("1")), PostID(post("2", "b")))
        // What was read stays a step, so that the user can go back to it.
        await reader.setRead(first, true)
        #expect(reader.neighbour(of: first, 1)?.id == "2" && reader.neighbour(of: first, -1) == nil)
        #expect(reader.neighbour(of: second, 1)?.id == "3" && reader.neighbour(of: second, -1)?.id == "1")
        let last = PostID(post("3"))
        #expect(reader.neighbour(of: last, 1) == nil && reader.isListed(last))
        let gone = PostID(post("9"))
        #expect(reader.neighbour(of: gone, 1) == nil && !reader.isListed(gone), "one that left the list is not its last")
    }

    @Test func aSwipeGoesToTheNextPostOnlyWhenItIsMeant() {
        #expect(PostSwipe.step(-120, speed: -300) == 1 && PostSwipe.step(120, speed: 300) == -1)
        #expect(PostSwipe.step(-40, speed: -900) == 0, "too short")
        #expect(PostSwipe.step(-120, speed: 300) == 0, "turned back")
    }

    @Test func aPostThatWasReadStaysUntilTheListIsShownAgain() async {
        let reader = await reader([feed("a")], [post("1"), post("2", at: "2026-12-19T08:00:00Z")])
        await reader.setRead(PostID(post("2")), true)
        #expect(ids(reader) == ["1", "2"] && reader.posts?[1].read == true && reader.unread(.everything) == 1)

        // New posts come while the user reads, and nothing leaves.
        await fake.set { $0.arriving = [post("3", at: "2026-12-20T09:00:00Z")] }
        await reader.refreshIfOld()
        #expect(ids(reader) == ["3", "1", "2"])
        // Again at once: the feeds are not asked.
        await reader.refreshIfOld()
        #expect(await fake.asked.filter { $0.hasPrefix("refresh") }.count == 1)
        // The user's own refresh asks, and takes what was read away.
        await reader.refresh()
        #expect(ids(reader) == ["3", "1"])
        #expect(await fake.asked.filter { $0.hasPrefix("refresh") }.count == 2)
    }

    @Test func aMarkThatIsRefusedGoesBack() async {
        let reader = await reader([feed("a")], [post("1")])
        await fake.set { $0.refusal = OmasivError(code: "unknown", message: "The disk is full") }
        await reader.setRead(PostID(post("1")), true)
        #expect(reader.posts?.first?.read == false && reader.problem == "The disk is full")
    }

    @Test func severalPostsAreMarkedAFeedAtATime() async {
        let reader = await reader([feed("a"), feed("b")], [post("1"), post("2"), post("3", "b"), post("4", "b")])
        await reader.setRead(["1", "2"].map { PostID(post($0)) } + [PostID(post("3", "b"))], true)
        #expect(await Set(fake.asked) == ["read 1 2", "read 3"])
        #expect(ids(reader).count == 4 && reader.unread(.everything) == 1, "they stay in the list")

        // One that is unread already is not asked for again.
        await reader.setRead([PostID(post("3", "b")), PostID(post("4", "b"))], false)
        #expect(await fake.asked.last == "unread 3" && reader.unread(.everything) == 2)
    }

    @Test func aFeedThatRefusesPutsBackOnlyItsOwnPosts() async {
        let reader = await reader([feed("a"), feed("b")], [post("1"), post("2", "b")])
        await fake.set { $0.refusing = "b" }
        await reader.setRead([PostID(post("1")), PostID(post("2", "b"))], true)
        #expect(reader.posts?.first { $0.id == "1" }?.read == true && reader.posts?.first { $0.id == "2" }?.read == false)
        #expect(reader.problem == "The disk is full" && reader.unread(.everything) == 1)
    }

    @Test func aRefreshOfAFolderAsksItsFeedsOnly() async {
        let feeds = [
            feed("a"), feed("b", folder: "Code"), feed("c", folder: "Code", paused: true),
            feed("d", folder: "Quiet", paused: true),
        ]
        let reader = await reader(feeds, [])
        await reader.show(.folder("Code"))
        await reader.refresh()
        await reader.show(.feed("c"))
        await reader.refresh()
        // Every feed is asked when none is named, so this must not ask.
        await reader.show(.folder("Quiet"))
        await reader.refresh()
        #expect(await fake.asked == ["refresh b", "refresh c"])
    }

    @Test func everythingInTheListIsMarkedRead() async {
        let reader = await reader([feed("a")], [post("1"), post("2")])
        await reader.markAllRead()
        #expect(ids(reader).isEmpty && reader.unread(.everything) == 0)
    }

    @Test func aFeedThatFailsIsNamedAndOneThatCannotBeReadIsNot() async {
        let reader = await reader([feed("a", error: "404"), feed("b", error: "later", supported: false)], [])
        #expect(reader.failing.map(\.id) == ["a"])
    }

    @Test func aNewFeedShowsItsPosts() async throws {
        let reader = await reader([], [])
        await fake.set { $0.arriving = [post("1", "new")] }
        try await reader.follow(ReaderCandidate(kind: "feed", url: "https://new.example/feed", title: "New"))
        #expect(ids(reader) == ["1"] && reader.feeds?.map(\.title) == ["New"])
        #expect(await fake.asked == ["add https://new.example/feed", "refresh new"])
        #expect(AddFeedForm.describe(OmasivError(code: "notFound", message: "x")).hasPrefix("No feed"))
    }

    @Test func aSyncReadsTheReaderAgain() async throws {
        let keeper = FakeKeeper()
        await keeper.set { $0.kept[.reader] = RepositoryStatus(isSet: true, url: "https://github.com/u/r.git") }
        let model = await Device(repositories: keeper, reader: fake).launch()
        await model.readRepositories()
        await fake.set { ($0.sources, $0.kept) = ([feed("a")], [post("1")]) }
        try await model.syncRepository(.reader)
        #expect(ids(model.reader) == ["1"])
    }

    @Test func theRowsSayWhatAPostIs() throws {
        let now = try Date("2026-12-20T10:00:00Z", strategy: .iso8601)
        let utc = try #require(TimeZone(identifier: "UTC"))
        func row(_ item: ReaderItem) -> PostRow {
            PostRow(item, feed: "Blog", now: now, locale: Locale(identifier: "en_GB"), timeZone: utc)
        }
        let full = row(post("1", summary: "The start", image: "https://a.example/p.png"))
        #expect(full.title == "Title" && full.excerpt == "The start" && full.picture != nil)
        #expect(full.feed == "Blog")
        #expect(row(post("1", title: "", summary: "Short")).title == "Short")
        #expect(row(post("1", title: "", summary: "Short")).excerpt.isEmpty, "it is the title already")
        #expect(row(post("1", image: "file:///etc/passwd")).picture == nil)
        #expect(row(post("1", at: "2026-12-20T09:05:00Z")).date == "9:05")
        #expect(row(post("1", at: "2026-12-19T09:05:00Z")).date == "Yesterday")
        #expect(row(post("1", at: "2026-12-01T09:05:00Z")).date == "1 Dec")
        #expect(row(post("1", at: "2027-03-01T00:00:00Z")).date == "1 Mar 2027")
        #expect(row(post("1", at: "")).date.isEmpty)
    }

    @Test func theListsButtonsEndWhereTheListDoes() {
        typealias Header = PaneHeader<EmptyView, EmptyView, EmptyView>
        #expect(Header.width(start: 210, end: 600, listWidth: 400) == 398, "what comes next is after the line")
        #expect(Header.width(start: 330, end: 600, listWidth: 400) == 278, "after the sidebar's button")
        #expect(Header.width(start: nil, end: nil, listWidth: 400) == 390)
        #expect(Header.width(start: 590, end: 600, listWidth: 400) == 160)
        #expect(Header.leading(start: 184, textEdge: 212) == 28, "in line with the rows")
        #expect(Header.leading(start: 136, textEdge: 32) == 0 && Header.leading(start: nil, textEdge: nil) == 0)
    }

    @Test func aPostKnowsItsPageAndItsDiscussion() {
        let hn = "https://news.ycombinator.com/item?id=5"
        let link = post("1", content: "Article URL: https://a.example", comments: hn)
        #expect(PostText.body(link).isEmpty && PostText.page(link) != nil)
        #expect(PostText.discussion(link)?.absoluteString == hn)
        let ask = post("1", url: hn, content: "A question")
        #expect(PostText.page(post("3", url: "https://bsky.app/profile/a.example/post/1")) == nil)
        #expect(PostText.page(ask) == nil && PostText.discussion(ask) != nil && PostText.body(ask) == "A question")
        #expect(PostText.discussion(post("1", comments: "https://lobste.rs/s/1")) == nil)
        #expect(PostText.body(post("1", summary: "Only this")) == "Only this")
        #expect(PostText.minutes("word").isEmpty)
        #expect(PostText.minutes(String(repeating: "word ", count: 700)) == "3 min")
    }
}

@Suite("Picture posts")
struct PicturePostTests {
    @Test func aComicHasItsHoverText() throws {
        let segments = SavedCopy.segments(
            "![The joke is here](https://a.example/c.png \"The joke is here\")", page: nil)
        guard case .picture(let picture)? = segments.first else { return #expect(Bool(false)) }
        #expect(picture.caption == "The joke is here" && picture.name == "The joke is here" && segments.count == 1)
        #expect(PostText.isPicture(segments))
    }

    @Test func aFileNameIsNoCaption() {
        func caption(_ title: String) -> String? {
            guard
                case .picture(let picture)? = SavedCopy.segments("![](https://a.example/c.png \"\(title)\")", page: nil)
                    .first
            else { return nil }
            return picture.caption
        }
        #expect(caption("IMG_1234") == "" && caption("my-cat.png") == "")
        #expect(caption("Sunset") == "Sunset" && caption("Part 2") == "Part 2")
    }

    @Test func aPostWithTextIsNoPicturePost() {
        let words = Array(repeating: "word", count: 12).joined(separator: " ")
        #expect(!PostText.isPicture(SavedCopy.segments("![](https://a.example/c.png)\n\n\(words)", page: nil)))
        #expect(!PostText.isPicture(SavedCopy.segments("Only words", page: nil)))
    }

    @Test func aTallPictureKeepsItsWidth() {
        func side(_ width: Int, _ height: Int, _ limit: Int = 2048) -> Int {
            CopyPictures.side(width: width, height: height, limit: limit)
        }
        #expect(side(740, 12433) == 12433, "a long comic")
        #expect(side(4000, 1000) == 2048 && side(352, 335) == 2048 && side(0, 0) == 2048)
        #expect(side(740, 60000) == CopyPictures.longestSide)
        let long = side(3000, 40000)
        #expect(long * long * 3000 / 40000 <= CopyPictures.mostPixels)
        #expect(side(740, 12433, 240) == 4032, "and in a row's square")
    }
}
