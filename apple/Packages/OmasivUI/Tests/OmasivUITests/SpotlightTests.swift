import CoreSpotlight
import Foundation
import OmasivInbox
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
private final class FakeIndex: SpotlightIndex {
    var onLoss: () -> Void = {}
    private(set) var items: [String: SystemItem] = [:]
    private(set) var log: [String] = []
    var fails = false
    var onAdd: () -> Void = {}

    private func note(_ what: String) throws {
        if fails { throw OmasivError(code: "x", message: "no index.") }
        log.append(what)
    }
    func add(_ new: [SystemItem]) async throws {
        try note("add " + new.map(\.id).sorted().joined(separator: ","))
        for item in new { items[item.id] = item }
        onAdd()
    }
    func remove(_ ids: [String]) async throws {
        try note("remove " + ids.sorted().joined(separator: ","))
        for id in ids { items[id] = nil }
    }
    func removeAll() async throws {
        try note("clear")
        items = [:]
    }
    func startLog() { log = [] }
}

@MainActor
private final class Source {
    var found: SystemItems? = SystemItems()
    func set(_ items: [SystemItem], unread: [String] = []) { found = SystemItems(items: items, unread: unread) }
}

@MainActor
@Suite("Spotlight")
struct SpotlightTests {
    private let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
    private let index = FakeIndex()
    private let source = Source()
    private let site = UUID()

    private func desk() -> SpotlightDesk {
        let desk = SpotlightDesk(index: index, folder: folder)
        desk.read = { [source] in source.found }
        return desk
    }

    private func send(_ desk: SpotlightDesk) async {
        desk.changed(after: .seconds(60))
        await desk.finish()
    }

    private func item(_ id: String, _ text: String = "") -> SystemItem {
        SystemItem(id: id, title: id, detail: "", symbol: "x", text: text)
    }

    @Test func onlyWhatChangedIsSentAlsoAfterAQuit() async {
        source.set([item("note/a"), item("note/b")])
        await send(desk())
        #expect(index.log == ["clear", "add note/a,note/b"])
        index.startLog()
        let next = desk()
        await send(next)
        #expect(index.log.isEmpty)
        source.set([item("note/a", "new words")])
        await send(next)
        #expect(index.log == ["remove note/b", "add note/a"])
        await next.finish()
        #expect(index.log.count == 2, "nothing waits")
    }

    @Test func theRecordHoldsNoWords() async throws {
        source.set([item("note/a", "a secret")])
        await send(desk())
        let kept = try String(contentsOf: folder.appendingPathComponent("spotlight.json"), encoding: .utf8)
        #expect(kept.contains("note") && !kept.contains("secret"))
    }

    @Test func whatCouldNotBeReadStays() async {
        let desk = desk()
        source.set([item("note/a"), item("post/1/x/p"), item("post/2/x/p")])
        await send(desk)
        source.set([], unread: ["note/", "post/1/"])
        await send(desk)
        #expect(index.items.keys.sorted() == ["note/a", "post/1/x/p"])
        source.found = nil
        await send(desk)
        #expect(index.items.count == 2)
    }

    @Test func turningItOffRemovesEverythingAndIsKept() async {
        let first = desk()
        source.set([item("note/a")])
        await send(first)
        first.set(false)
        await first.finish()
        #expect(index.items.isEmpty && !first.isOn)
        let next = desk()
        await send(next)
        #expect(!next.isOn && index.items.isEmpty)
        next.set(true)
        await next.finish()
        #expect(index.items.keys.sorted() == ["note/a"])
    }

    @Test func turningItOffWhileItIsFilledLeavesNothing() async {
        let desk = desk()
        source.set((0..<500).map { item("note/\($0)") })
        index.onAdd = { [index] in
            index.onAdd = {}
            desk.set(false)
        }
        await send(desk)
        #expect(index.items.isEmpty && index.log.filter { $0.hasPrefix("add") }.count == 1)
    }

    @Test func aFailureToRemoveIsSaid() async {
        let desk = desk()
        source.set([item("note/a")])
        await send(desk)
        index.fails = true
        desk.set(false)
        await desk.finish()
        #expect(desk.problem?.contains("no index.") == true)
        index.fails = false
        await send(desk)
        #expect(desk.problem == nil && index.items.isEmpty)
    }

    @Test func aLostIndexIsFilledAgain() async {
        let desk = desk()
        source.set([item("note/a")])
        await send(desk)
        index.startLog()
        index.onLoss()
        await desk.finish()
        #expect(index.log == ["clear", "add note/a"])
    }

    @Test func anIdLeadsBackToItsPlace() {
        let places: [CommandPalette.Choice] = [
            .site(site), .post(site: site, collection: "a/b c", path: "content/posts/é.md"), .library(.note("n")),
            .library(.link("l")), .library(.map("m")),
        ]
        for place in places { #expect(SystemItem.id(place).flatMap(SystemItem.choice) == place) }
        for id in ["", "note", "note/", "site/x", "post/\(site)/a", "other/1"] { #expect(SystemItem.choice(id) == nil) }
    }

    @Test func postsSayWhereTheyAreAndThatTheyAreDrafts() throws {
        func entry(_ path: String, draft: Bool = false, pending: String = "") -> EntrySummary {
            EntrySummary(
                ref: EntryRef(collection: "posts", path: path), slug: path, title: "Title", date: "", hasDraft: draft,
                draftOnly: false, pending: pending, editedAt: "2026-12-20T10:00:00Z",
                fields: [FieldValue(name: "tags", values: ["go"]), FieldValue(name: "rating", values: ["5"])])
        }
        let view = ListView(fields: [], sort: [], search: [], defaultSort: "", defaultOrder: "")
        let collection = Collection(name: "posts", label: "Articles", path: "", format: "", url: "", icon: "", view: view)
        let all = [
            CollectionEntries(
                collection: collection, tagFields: ["tags"],
                entries: [entry("a.md", draft: true), entry("b.md"), entry("c.md", pending: "delete")])
        ]
        let posts = SystemItem.posts(all, of: Site(id: site, name: "Blog", url: "https://example.com/blog.git"))
        #expect(posts.map(\.detail) == ["Draft · Articles · Blog", "Articles · Blog"])
        #expect(posts.first?.keywords == ["go"] && posts.first?.changed != nil)
        #expect(SystemItem.choice(posts[1].id) == .post(site: site, collection: "posts", path: "b.md"))
    }

    @Test func theIndexGetsANotesWords() {
        let item = SystemSpotlight.item(SystemItem(sample("n", "r", title: " ", body: "# Hello\nthere", tags: ["t"])))
        #expect(item.uniqueIdentifier == "note/n" && item.attributeSet.title == NoteRow.untitled)
        #expect(item.attributeSet.displayName == NoteRow.untitled, "Spotlight shows nothing without it")
        #expect(item.attributeSet.textContent == "# Hello\nthere" && item.attributeSet.keywords == ["t"])
        #expect(item.attributeSet.contentModificationDate != nil)
    }
}

@MainActor
@Suite("Shortcuts")
struct ShortcutTests {
    private let notes = FakeNotes()
    private let keeper = FakeKeeper()
    private let inbox = ShareInbox(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

    private func launch(isSet: Bool = true, isOnline: Bool = true) async -> AppModel {
        if isSet { await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) } }
        return await Device(repositories: keeper, notes: notes, inbox: inbox, isOnline: isOnline).launch()
    }

    @Test func textIsAddedToTheScratchpad() async throws {
        let model = await launch()
        #expect(try await model.capture(" a thought ", as: .scratchpad) == .saved)
        #expect(await notes.pad.body == "a thought\n" && inbox.all().isEmpty)
        await #expect(throws: OmasivError.self) { try await model.capture("  ", as: .note) }
    }

    @Test func withoutALibraryOrANetworkItWaits() async throws {
        let none = await launch(isSet: false)
        #expect(try await none.capture("a thought", as: .note) == .waits)
        #expect(inbox.all().map(\.kind) == [.note])
        let offline = await launch(isOnline: false)
        let link = try #require(URL(string: "https://example.com/a"))
        #expect(try await offline.capture(link, note: "why") == .waits)
        #expect(inbox.all().map(\.kind) == [.link], "the note needed no network")
        let file = try #require(URL(string: "file:///etc/hosts"))
        await #expect(throws: OmasivError.self) { try await offline.capture(file, note: "") }
    }

    @Test func itemsAreFoundByWordsAndOpened() async throws {
        await notes.set { $0.kept = [sample("n1", "r", title: "Packing list"), sample("n2", "r", title: "Other")] }
        let model = await launch()
        #expect(await model.systemItems(matching: "list pack").map(\.id) == ["note/n1"])
        #expect(await model.systemItems(["note/n2", "note/gone"]).map(\.title) == ["Other"])
        model.open(systemItem: "nonsense")
        #expect(model.systemPlace == nil)
    }
}
