import Foundation
import OmasivInbox
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
private final class FakeCentre: WidgetCentre {
    var placed: Set<String>? = []
    private(set) var reloads = 0
    func placedLists() async -> Set<String>? { placed }
    func reload() { reloads += 1 }
}

@MainActor
private final class Feeds {
    var summary: WidgetSummary? = WidgetSummary()
    var asked: [String] = []
    var isOnline = true
}

private actor Asked {
    private(set) var all: [URL] = []
    func add(_ url: URL) { all.append(url) }
}

@MainActor
@Suite("Widgets")
struct WidgetTests {
    private let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    private let centre = FakeCentre()
    private let feeds = Feeds()
    private var store: WidgetStore { WidgetStore(folder: folder.appendingPathComponent("widgets")) }
    private let start = Date(timeIntervalSince1970: 1_000_000)

    private func desk() -> WidgetDesk {
        let desk = WidgetDesk(centre: centre, store: store, settings: folder.appendingPathComponent("device-settings.json"))
        desk.read = { [feeds] _, _ in feeds.summary }
        desk.refresh = { [feeds] placed, signsIn in
            guard feeds.isOnline else { return false }
            feeds.asked.append(placed.sorted().joined(separator: ",") + (signsIn ? " signed in" : ""))
            return true
        }
        return desk
    }

    private func write(_ desk: WidgetDesk) async {
        desk.changed(after: .seconds(60))
        await desk.finish()
    }

    private func item(_ id: String) -> WidgetSummary.Item { .init(id: id, title: id, detail: "Note", changed: nil) }

    // MARK: The desk

    @Test func onlyAChangeIsWrittenAndDrawn() async {
        let desk = desk()
        feeds.summary = WidgetSummary(writing: [item("note/a")])
        await write(desk)
        await write(desk)
        #expect(centre.reloads == 1 && store.read() == feeds.summary)
        feeds.summary = nil
        await write(desk)
        #expect(centre.reloads == 1 && store.read()?.writing.count == 1, "what can't be read stays")
    }

    @Test func turningThemOffEmptiesThemAndIsKept() async {
        let first = desk()
        feeds.summary = WidgetSummary(writing: [item("note/a")])
        await write(first)
        first.set(false)
        await first.finish()
        #expect(store.read() == WidgetSummary(isOn: false))
        let next = desk()
        #expect(!next.isOn)
        centre.placed = ["everything"]
        await next.look(signsIn: true, now: start)
        #expect(feeds.asked.isEmpty && next.nextTurn(now: start) == nil)
    }

    @Test func feedsAreAskedOnlyForAPlacedWidgetAndNotTooOften() async {
        let desk = desk()
        await desk.look(signsIn: false, now: start)
        #expect(feeds.asked.isEmpty && desk.nextTurn(now: start) == nil)
        centre.placed = ["feed/a"]
        feeds.isOnline = false
        await desk.look(signsIn: false, now: start)
        feeds.isOnline = true
        await desk.look(signsIn: false, now: start)
        await desk.look(signsIn: true, now: start.addingTimeInterval(20 * 60))
        #expect(feeds.asked == ["feed/a"], "a look without a network does not count")
        #expect(desk.nextTurn(now: start) == start.addingTimeInterval(WidgetDesk.feedsEvery))
        await desk.look(signsIn: true, now: start.addingTimeInterval(30 * 60))
        #expect(feeds.asked == ["feed/a", "feed/a signed in"])
    }

    @Test func picturesAreKeptAsFilesAndNotAskedAgain() async throws {
        let (desk, asked) = (desk(), Asked())
        desk.picture = { url in
            await asked.add(url)
            return url.lastPathComponent == "gone" ? nil : Data([1])
        }
        func post(_ id: String) -> WidgetSummary.Post {
            .init(id: id, feed: "a", title: id, source: "A", published: nil, picture: "https://a.example/\(id)")
        }
        feeds.summary = WidgetSummary(lists: [.init(id: "feed/a", title: "A", unread: 2, posts: [post("one"), post("gone")])])
        await write(desk)
        await write(desk)
        let posts = try #require(store.read()?.lists.first?.posts)
        #expect(posts.map { $0.picture != nil } == [true, false])
        #expect(await asked.all.count == 2)
        let name = try #require(posts.first?.picture)
        #expect(store.has(picture: name))
        feeds.summary = WidgetSummary()
        await write(desk)
        #expect(!store.has(picture: name))
    }

    // MARK: What the app gives them

    private func launch(_ reader: FakeReader = FakeReader(), notes: FakeNotes = FakeNotes()) async -> AppModel {
        let keeper = FakeKeeper()
        await keeper.set {
            $0.kept[.library] = RepositoryStatus(isSet: true)
            $0.kept[.reader] = RepositoryStatus(isSet: true)
        }
        return await Device(repositories: keeper, notes: notes, reader: reader, widgets: centre, widgetStore: store).launch()
    }

    private func reader() async -> FakeReader {
        let reader = FakeReader()
        await reader.set {
            $0.sources = [
                feed("a", "Alpha", folder: "News"), feed("b", "Beta"), feed("p", "People", kind: ReaderSource.blueskyFollowing),
            ]
            $0.kept = [
                post("1", "a", title: "One", at: "2026-12-20T08:00:00Z", image: "https://a.example/1.png"),
                post("2", "b", title: "Two", at: "2026-12-21T08:00:00Z", image: "https://b.example/2.png"),
                post("3", "a", title: "Read", at: "2026-12-22T08:00:00Z", read: true),
                post("4", "p", title: "Said", at: "2026-12-23T08:00:00Z", read: true),
            ]
        }
        return reader
    }

    @Test func aNotesTextStaysInTheApp() async throws {
        let notes = FakeNotes()
        await notes.set { $0.kept = [sample("n1", "r", title: "Packing list", body: "a secret")] }
        let summary = try #require(await launch(notes: notes).widgetSummary([], old: nil))
        #expect(summary.writing.map(\.title) == ["Packing list"] && summary.writing.map(\.detail) == ["Note"])
        #expect(!String(decoding: try JSONEncoder().encode(summary), as: UTF8.self).contains("secret"))
    }

    @Test func everyListHasItsUnreadPosts() async throws {
        let summary = try #require(await launch(await reader()).widgetSummary(["folder/News", "feed/p"], old: nil))
        #expect(summary.lists.map(\.id) == ["everything", "folder/News", "feed/a", "feed/b", "feed/p"])
        #expect(summary.lists.map(\.unread) == [2, 1, 1, 1, nil])
        #expect(summary.lists.map { $0.posts.map(\.id) }.prefix(4) == [["2", "1"], ["1"], ["1"], ["2"]])
        #expect(summary.lists.last?.posts.map(\.id) == ["4"], "people's posts show also when they are read")
        #expect(summary.lists.map { $0.posts.contains { $0.picture != nil } } == [false, true, false, false, false])
    }

    @Test func aListIsNamedTheSameWayBothWays() {
        for place in [ReaderPlace.everything, .folder("A/B"), .feed("x")] {
            #expect(place.widgetList.flatMap(ReaderPlace.init(widgetList:)) == place)
        }
        #expect(ReaderPlace.myPosts.widgetList == nil && ReaderPlace(widgetList: "other") == nil)
    }

    @Test func onlyTheFeedsOfAListAreAsked() async {
        let reader = await reader()
        await reader.set { $0.sources.append(feed("z", "Paused", folder: "News", paused: true)) }
        let model = ReaderModel(keeper: reader)
        var people: [String] = []
        model.readFollowing = { feed in
            people.append(feed.id)
            return true
        }
        await model.refreshQuietly([.folder("News"), .feed("p")], signsIn: false)
        #expect(await reader.asked == ["refresh a"] && people.isEmpty)
        await model.refreshQuietly([.feed("p")], signsIn: true)
        #expect(await reader.asked == ["refresh a"] && people == ["p"])
        await model.refreshQuietly([.everything], signsIn: false, now: start)
        await model.refreshQuietly([.everything], signsIn: false, now: start.addingTimeInterval(60))
        #expect(await reader.asked == ["refresh a", "refresh "])
    }

    @Test func aLinkGoesToItsPlaceOnce() async {
        let model = await launch()
        model.open(.post(id: "1", feed: "a", list: "folder/News"))
        #expect(model.systemPlace == .reader(.folder("News"), post: PostID(id: "1", feed: "a")))
        model.systemPlace = nil
        let url = WidgetLink.newNote.url()
        model.open(link: url, now: start)
        #expect(model.systemPlace == .newNote)
        model.systemPlace = nil
        model.open(link: url, now: start.addingTimeInterval(0.2))
        #expect(model.systemPlace == nil, "the Mac can hand over one click twice")
        model.open(link: url, now: start.addingTimeInterval(5))
        #expect(model.systemPlace == .newNote)
    }

    @Test func theWidgetsFirstColoursAreTheApps() {
        let (look, app) = (WidgetSummary.Look.standard, SwatchSet.standard)
        for (one, other) in [(look.page, app.panel), (look.text, app.text), (look.muted, app.muted), (look.accent, app.accent)] {
            #expect(one == .init(light: other.light, dark: other.dark))
        }
    }
}
