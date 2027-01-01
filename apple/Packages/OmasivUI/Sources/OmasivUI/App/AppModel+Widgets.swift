import Foundation
import OmasivInbox
import OmasivKit
import SwiftUI

/// What the widgets and the controls ask of the app (ADR 0285).
extension AppModel {
    /// Goes where a widget or a control leads.
    public func open(_ link: WidgetLink) {
        switch link {
        case .scratchpad: go(to: .scratchpad)
        case .newNote: go(to: .newNote)
        case .item(let id): open(systemItem: id)
        case .list(let list):
            if let place = ReaderPlace(widgetList: list) { go(to: .reader(place, post: nil)) }
        case .post(let id, let feed, let list):
            go(to: .reader(ReaderPlace(widgetList: list) ?? .feed(feed), post: PostID(id: id, feed: feed)))
        }
    }

    /// The same for a link that the system handed over. On the Mac it can come to the window and to the app, and counts once.
    public func open(link url: URL, now: Date = Date()) {
        guard let link = WidgetLink(url) else { return }
        defer { lastLink = (url, now) }
        if let lastLink, lastLink.url == url, now.timeIntervalSince(lastLink.at) < 1 { return }
        open(link)
    }

    // MARK: What they show

    private static let mostWriting = 8
    private static let mostPosts = 6
    /// The posts of everything that are read, from which a list that no widget shows yet has its first ones.
    private static let mostOfAll: Int64 = 60

    /// What could not be read stays as it was.
    func widgetSummary(_ placed: Set<String>, old: WidgetSummary?) async -> WidgetSummary? {
        guard let found = await systemItems() else { return nil }
        let kept = (old?.writing ?? []).filter { item in found.unread.contains { item.id.hasPrefix($0) } }
        let writing = (found.items.compactMap(Self.writing) + kept)
            .sorted { ($0.changed ?? .distantPast, $0.id) > ($1.changed ?? .distantPast, $1.id) }
        let lists = (try? await widgetLists(placed)) ?? old?.lists ?? []
        return WidgetSummary(look: widgetLook, writing: Array(writing.prefix(Self.mostWriting)), lists: lists)
    }

    /// A draft or a note, without the note's text.
    private static func writing(_ item: SystemItem) -> WidgetSummary.Item? {
        let isNote = item.id.hasPrefix("note/")
        guard isNote || item.isDraft else { return nil }
        return WidgetSummary.Item(id: item.id, title: item.title, detail: isNote ? "Note" : item.detail, changed: item.changed)
    }

    var widgetLook: WidgetSummary.Look {
        func shade(_ swatch: ThemeSwatch) -> WidgetSummary.Shade {
            switch appearance.theme {
            case .system: .init(light: swatch.light, dark: swatch.dark)
            case .light: .init(light: swatch.light, dark: swatch.light)
            case .dark: .init(light: swatch.dark, dark: swatch.dark)
            }
        }
        let now = appearance.swatches
        return .init(page: shade(now.panel), text: shade(now.text), muted: shade(now.muted), accent: shade(now.accent))
    }

    /// Everything, the folders and the feeds, to choose from and with their newest unread posts.
    private func widgetLists(_ placed: Set<String>) async throws -> [WidgetSummary.List] {
        await readRepository(.reader)
        guard let status = repositories[.reader] else { throw OmasivError(code: "unknown", message: "") }
        guard status.isSet else { return [] }
        let keeper = reader.keeper
        let feeds = try await keeper.feeds()
        guard !feeds.isEmpty else { return [] }
        let byID = Dictionary(feeds.map { ($0.id, $0) }) { first, _ in first }
        let web = feeds.filter { !$0.isFollowing }
        let all = try await keeper.posts(
            ReaderPostQuery(sourceId: "", folder: "", unread: true, words: "", limit: Self.mostOfAll)
        ).posts

        func list(_ place: ReaderPlace, _ title: String, _ members: [ReaderSource], _ query: ReaderPostQuery) async throws -> WidgetSummary.List {
            let id = place.widgetList ?? ""
            let (isPlaced, isFollowing) = (placed.contains(id), members.contains(where: \.isFollowing))
            let posts: [ReaderItem]
            if isPlaced, place != .everything {
                posts = try await keeper.posts(query).posts
            } else {
                let ids = Set(members.map(\.id))
                posts = all.filter { ids.contains($0.sourceId) }
            }
            return WidgetSummary.List(
                id: id, title: title, unread: isFollowing ? nil : Int(members.reduce(0) { $0 + $1.unread }),
                posts: posts.prefix(Self.mostPosts).map { widgetPost($0, of: byID[$0.sourceId], hasPicture: isPlaced) })
        }
        func query(feed: String = "", folder: String = "", unread: Bool = true) -> ReaderPostQuery {
            ReaderPostQuery(sourceId: feed, folder: folder, unread: unread, words: "", limit: Int64(Self.mostPosts))
        }
        var lists = [try await list(.everything, "Everything", web, query())]
        for folder in Self.sorted(Set(web.map(\.folder)).filter { !$0.isEmpty }, by: { $0 }) {
            lists.append(try await list(.folder(folder), folder, web.filter { $0.folder == folder }, query(folder: folder)))
        }
        for feed in Self.sorted(feeds, by: ReaderModel.name) {
            lists.append(
                try await list(.feed(feed.id), ReaderModel.name(feed), [feed], query(feed: feed.id, unread: !feed.isFollowing)))
        }
        return lists
    }

    private static func sorted<T>(_ all: some Sequence<T>, by name: (T) -> String) -> [T] {
        all.sorted { name($0).localizedStandardCompare(name($1)) == .orderedAscending }
    }

    private func widgetPost(_ item: ReaderItem, of feed: ReaderSource?, hasPicture: Bool) -> WidgetSummary.Post {
        let name = feed.map(ReaderModel.name) ?? ""
        return WidgetSummary.Post(
            id: item.id, feed: item.sourceId, title: String(PostRow.title(item, feed: name).prefix(200)),
            source: feed?.isFollowing == true && !item.author.isEmpty ? item.author : name,
            published: try? Date(item.published, strategy: .iso8601),
            picture: hasPicture ? SavedRow.webURL(item.image)?.absoluteString : nil)
    }

    // MARK: Their feeds

    func refreshWidgetFeeds(_ placed: Set<String>, signsIn: Bool) async -> Bool {
        await untilLoaded()
        await readRepository(.reader)
        guard repositories[.reader]?.isSet == true, await canReach() else { return false }
        await reader.refreshQuietly(Set(placed.compactMap(ReaderPlace.init(widgetList:))), signsIn: signsIn)
        return true
    }

    /// When the phone should next start the app in the background. Nil when there is nothing to look for.
    func nextTurn(now: Date = Date()) -> Date? {
        [notifications.nextTurn(now: now), widgets.nextTurn(now: now)].compactMap { $0 }.min()
    }

    nonisolated static func widgetPicture(_ url: URL) async -> Data? {
        guard let image = try? await CopyPictures.shared.thumbnail(url) else { return nil }
        return ReplyPictures.encoded(image, .jpeg, quality: 0.8)
    }
}

extension ReaderPlace {
    /// Its id in `WidgetSummary`. Nil for the user's own posts, which no widget shows.
    var widgetList: String? {
        switch self {
        case .myPosts: nil
        case .everything: WidgetSummary.List.everything
        case .folder(let name): "folder/\(name)"
        case .feed(let id): "feed/\(id)"
        }
    }

    init?(widgetList id: String) {
        if id == WidgetSummary.List.everything {
            self = .everything
        } else if id.hasPrefix("folder/") {
            self = .folder(String(id.dropFirst("folder/".count)))
        } else if id.hasPrefix("feed/") {
            self = .feed(String(id.dropFirst("feed/".count)))
        } else {
            return nil
        }
    }
}
