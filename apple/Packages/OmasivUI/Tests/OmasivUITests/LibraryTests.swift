import CoreGraphics
import Foundation
import OmasivInbox
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private func mark(_ text: String) -> SavedHighlight {
    SavedHighlight(text: text, added: "2026-12-20T10:00:00Z", note: "")
}

private func summary(
    _ id: String, title: String = "", site: String = "", note: String = "", saved: String = "",
    copy: String = "fetched",
    highlights: Int64 = 0
) -> SavedItemSummary {
    SavedItemSummary(
        id: id, url: "https://example.com/\(id)", title: title, site: site, discussion: "", note: note, saved: saved,
        copy: copy, highlights: highlights)
}

/// Keeps the saved links in memory.
private actor FakeSaved: SavedItemKeeper {
    var items: [SavedItemSummary] = []
    var marks: [SavedHighlight] = []
    var refusal: OmasivError?
    private(set) var asked: [String] = []

    func set(_ change: @Sendable (isolated FakeSaved) -> Void) { change(self) }
    private func ask(_ what: String) throws {
        asked.append(what)
        if let refusal { throw refusal }
    }
    private func item(_ id: String) throws -> SavedItem {
        guard let found = items.first(where: { $0.id == id }) else {
            throw OmasivError(code: "notFound", message: "gone")
        }
        return SavedItem(
            id: id, url: found.url, title: found.title, site: "", discussion: "", note: found.note, saved: "",
            copy: found.copy, copyError: "", copyText: "", highlightList: marks)
    }

    func savedItems() async throws -> [SavedItemSummary] { items }
    func savedItem(_ id: String) async throws -> SavedItem { try item(id) }
    func saveLink(_ url: String, note: String) async throws -> SavedItem {
        try ask("save \(url) \(note)")
        items.insert(summary("new", note: note), at: 0)
        return try item("new")
    }
    func saveQuote(_ text: String, of url: String, note: String) async throws -> SavedItem {
        try ask("quote \(url) \(text)|\(note)")
        items.insert(summary("new"), at: 0)
        return try item("new")
    }
    func setSavedNote(_ id: String, note: String) async throws -> SavedItem {
        try ask("note \(id) \(note)")
        return try item(id)
    }
    func setSavedHighlights(_ id: String, _ highlights: [SavedHighlight]) async throws -> SavedItem {
        try ask("highlights")
        marks = highlights
        return try item(id)
    }
    func refetchSavedItem(_ id: String) async throws -> SavedItem {
        try ask("refetch \(id)")
        return try item(id)
    }
    func deleteSavedItem(_ id: String) async throws {
        try ask("delete \(id)")
        items.removeAll { $0.id == id }
    }
}

@Suite("Links and text from other apps")
@MainActor
struct SharedItemTests {
    private let saved = FakeSaved()
    private let notes = FakeNotes()
    private let keeper = FakeKeeper()
    private let inbox = ShareInbox(
        folder: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true))

    private func share(_ name: String, at seconds: TimeInterval = 0) throws {
        let url = try #require(URL(string: "https://example.com/\(name)"))
        try inbox.add(
            try #require(
                SharedItem(
                    .link, of: SharedContent(url: url, title: name), note: "why",
                    shared: Date(timeIntervalSince1970: seconds))))
    }

    private func launch(isSet: Bool = true, isOnline: Bool = true) async -> AppModel {
        if isSet { await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) } }
        return await Device(
            repositories: keeper, saved: saved, notes: notes, inbox: inbox, isOnline: isOnline
        ).launch()
    }

    @Test func waitingLinksAreSavedAndLeaveTheInbox() async throws {
        try share("b", at: 2)
        try share("a", at: 1)
        let model = await launch()
        await model.takeSharedItems()
        #expect(await saved.asked == ["save https://example.com/a why", "save https://example.com/b why"])
        #expect(inbox.all().isEmpty && model.waitingItems.isEmpty && model.savedItems?.count == 2)
        await model.takeSharedItems()
        #expect(await saved.asked.count == 2 && model.savingLinks == 0)
    }

    @Test(arguments: [(false, true), (true, false)])
    func linksWaitForALibraryAndANetwork(isSet: Bool, isOnline: Bool) async throws {
        try share("a", at: 1)
        try share("b", at: 2)
        let model = await launch(isSet: isSet, isOnline: isOnline)
        await model.takeSharedItems()
        #expect(await saved.asked.isEmpty)
        #expect(model.waitingItems.map(\.title) == ["b", "a"] && inbox.all().count == 2)
        let first = try #require(model.waitingItems.first)
        model.dropSharedItem(first.id)
        #expect(model.waitingItems.map(\.title) == ["a"] && inbox.all().map(\.title) == ["a"])
    }

    @Test func severalPostsAreSavedInTheirOrder() async throws {
        let model = await launch()
        await model.readLibrary()
        #expect(model.canSaveSeveral)
        let posts = [
            post("1", url: "https://a.example/1"), post("2", url: "https://a.example/2"), post("3", url: ""),
            post("4", url: "https://a.example/1"),
        ]
        let pages = LibraryPages.toSave(posts, saved: [])
        #expect(try await model.saveToLibrary(pages) == 0)
        #expect(await saved.asked == ["save https://a.example/1 ", "save https://a.example/2 "])
        #expect(LibraryPages.toSave(posts, saved: [summary("x")]).count == 2)
    }

    @Test func postsWaitForANetwork() async throws {
        let model = await launch(isOnline: false)
        let pages = LibraryPages.toSave([post("1", url: "https://a.example/1")], saved: [])
        #expect(try await model.saveToLibrary(pages) == 1)
        #expect(await saved.asked.isEmpty && model.waitingItems.count == 1)
        #expect(LibraryPages.ending(1, waiting: 1) == "It waits in your Library")
        #expect(LibraryPages.ending(3, waiting: 1) == "Saved 2, and 1 waits in your Library")
        #expect(LibraryPages.ending(3, waiting: 0) == "Saved 3 posts to your Library")
    }

    @Test func aLinkThatCannotBeSavedStays() async throws {
        try share("a", at: 1)
        try share("b", at: 2)
        await saved.set { $0.refusal = OmasivError(code: "x", message: "disk full") }
        let model = await launch()
        await model.takeSharedItems()
        #expect(await saved.asked.count == 2, "each is tried once")
        #expect(model.savedProblem == "disk full" && model.waitingItems.count == 2)
        await saved.set { $0.refusal = nil }
        await model.takeSharedItems()
        #expect(model.savedProblem == nil && inbox.all().isEmpty)
    }

    @Test func aWaitingRowSaysWhereItIsFrom() throws {
        let url = try #require(URL(string: "https://example.com/a"))
        let link = try #require(SharedItem(.link, of: SharedContent(url: url), note: "why"))
        #expect(SavedRow(link).title == "https://example.com/a" && SavedRow(link).details == "example.com · Waiting")
        #expect(SavedRow.matching([link], "WHY").count == 1 && SavedRow.matching([link], "zzz").isEmpty)
        let pad = try #require(SharedItem(.scratchpad, of: SharedContent(text: "First\nsecond")))
        #expect(SavedRow(pad).title == "First" && SavedRow(pad).details == "Scratchpad · Waiting")
        #expect(SavedRow.matching([pad], "SECOND").count == 1)
    }

    private func share(_ kind: SharedItem.Kind, _ text: String, note: String = "") throws {
        let page = SharedContent(url: URL(string: "https://example.com/a_(b)"), title: "A [page]", text: text)
        try inbox.add(try #require(SharedItem(kind, of: page, note: note)))
    }

    @Test func aQuoteIsSavedOnItsLink() async throws {
        try share(.quote, "words", note: "why")
        let model = await launch()
        await model.takeSharedItems()
        #expect(await saved.asked == ["quote https://example.com/a_(b) words|why"])
        #expect(inbox.all().isEmpty)
    }

    @Test func textNeedsNoNetwork() async throws {
        try share(.quote, "quoted")
        try share(.note, "First\nsecond", note: "why")
        let model = await launch(isOnline: false)
        await model.takeSharedItems()
        #expect(
            await notes.asked == [
                "create First|why\n\nFirst\nsecond\n\n[A \\[page\\]](https://example.com/a_%28b%29)"
            ])
        #expect(await saved.asked.isEmpty)
        #expect(inbox.all().map(\.kind) == [.quote] && model.waitingItems.count == 1)
    }

    @Test func scratchpadTextGoesAfterWhatIsBeingWritten() async throws {
        await notes.set { $0.pad = sample("scratchpad", "r0", body: "old") }
        let model = await launch()
        let open = try await model.openNote(NoteSession.scratchpad)
        open.edit { $0.body = "old and new" }
        try inbox.add(try #require(SharedItem(.scratchpad, of: SharedContent(text: "words"))))
        await model.takeSharedItems()
        #expect(await notes.pad.body == "old and new\n\nwords\n")
        #expect(open.content.body == "old and new\n\nwords\n" && inbox.all().isEmpty)
    }

    @Test func scratchpadTextThatCannotBeSavedIsAddedOnceLater() async throws {
        await notes.set {
            $0.pad = sample("scratchpad", "r0", body: "old")
            $0.refusal = OmasivError(code: "x", message: "disk full")
        }
        let model = await launch()
        let open = try await model.openNote(NoteSession.scratchpad)
        try inbox.add(try #require(SharedItem(.scratchpad, of: SharedContent(text: "words"))))
        await model.takeSharedItems()
        #expect(model.savedProblem == "disk full" && inbox.all().count == 1)
        #expect(open.content.body == "old" && open.isSettled)
        await notes.set { $0.refusal = nil }
        await model.takeSharedItems()
        #expect(await notes.pad.body == "old\n\nwords\n")
        #expect(inbox.all().isEmpty && model.savedProblem == nil)
    }

    @Test func scratchpadTextWaitsWhileTheUserHasAVersionToChoose() async throws {
        await notes.set { $0.pad = sample("scratchpad", "r0", body: "old") }
        let model = await launch()
        let open = try await model.openNote(NoteSession.scratchpad)
        open.edit { $0.body = "mine" }
        open.refresh(sample("scratchpad", "r1", body: "theirs"))
        try inbox.add(try #require(SharedItem(.scratchpad, of: SharedContent(text: "words"))))
        await model.takeSharedItems()
        #expect(open.content.body == "mine" && open.conflict != nil && inbox.all().count == 1)
    }
}

@Suite("The links in the Library")
@MainActor
struct LibraryModelTests {
    private let saved = FakeSaved()
    private let keeper = FakeKeeper()

    private func launch(isSet: Bool = true) async -> AppModel {
        if isSet { await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) } }
        let model = await Device(repositories: keeper, saved: saved, notes: FakeNotes()).launch()
        await model.readLibrary()
        return model
    }

    @Test func nothingIsReadBeforeTheLibraryIsSetUp() async throws {
        await saved.set { $0.items = [summary("a")] }
        let model = await launch(isSet: false)
        #expect(model.savedItems == nil && model.savedProblem == nil)
        try await model.startRepository(.library)
        #expect(model.savedItems?.map(\.id) == ["a"])
        try await model.removeRepository(.library, onlyCopy: true)
        #expect(model.savedItems == nil)
    }

    @Test func aSavedLinkShowsInTheList() async throws {
        let model = await launch()
        let before = model.savedRevision
        try await model.saveLink("  https://example.com/a \n", note: " why ")
        #expect(await saved.asked == ["save https://example.com/a why"])
        #expect(model.savedItems?.map(\.id) == ["new"])
        #expect(model.savingLinks == 0 && model.savedRevision > before)
    }

    @Test(arguments: ["", "example.com", "ftp://example.com/a", "javascript:alert(1)", "https://"])
    func onlyWebLinksAreSaved(text: String) async {
        let model = await launch()
        await #expect(throws: OmasivError.self) { try await model.saveLink(text, note: "") }
        #expect(await saved.asked.isEmpty)
    }

    @Test func aFailureIsShownAndTheListStays() async {
        await saved.set {
            $0.items = [summary("a")]
            $0.refusal = OmasivError(code: "x", message: "disk full")
        }
        let model = await launch()
        await #expect(throws: OmasivError.self) { try await model.deleteSavedItem("a") }
        #expect(model.savedProblem == "disk full" && model.savedItems?.count == 1)
        await saved.set { $0.refusal = nil }
        try? await model.deleteSavedItem("a")
        #expect(model.savedProblem == nil && model.savedItems?.isEmpty == true)
    }

    @Test func aPassageIsKeptOnceAndGetsANote() async throws {
        await saved.set {
            $0.items = [summary("a")]
            $0.marks = [mark("one")]
        }
        let model = await launch()
        let now = try Date("2026-12-20T10:00:00Z", strategy: .iso8601)
        for text in [" two\n", "two", "one", "  "] { try await model.addHighlight(text, to: "a", now: now) }
        #expect(await saved.marks == [mark("one"), mark("two")])
        #expect(await saved.asked == ["highlights"], "nothing is written when nothing changes")
        try await model.setHighlightNote(mark("two"), note: " why ", in: "a")
        #expect(await saved.marks.last?.note == "why")
        await #expect(throws: OmasivError.self) { try await model.setHighlightNote(mark("two"), note: "x", in: "a") }
    }

    @Test func onlyTheChosenHighlightIsRemoved() async throws {
        await saved.set {
            $0.items = [summary("a")]
            $0.marks = [mark("one"), mark("two"), mark("one")]
        }
        let model = await launch()
        try await model.removeHighlight(mark("one"), from: "a")
        #expect(await saved.marks == [mark("two"), mark("one")])
        try await model.removeHighlight(mark("gone"), from: "a")
        #expect(await saved.marks.count == 2)
    }
}

@Suite("What the Library's list says")
struct SavedRowTests {
    private let now = try! Date("2026-12-20T12:00:00Z", strategy: .iso8601)

    private func details(_ item: SavedItemSummary) -> String {
        SavedRow(item, now: now, locale: Locale(identifier: "en_GB"), timeZone: .gmt).details
    }

    @Test func aRowSaysWhereWhenAndWhatIsMissing() {
        #expect(details(summary("a", site: "a.dev", saved: "2026-12-20T01:00:00Z")) == "a.dev · Today")
        #expect(
            details(summary("a", site: "a.dev", saved: "2026-12-19T23:00:00Z", copy: "none", highlights: 2))
                == "a.dev · Yesterday · 2 highlights · No copy")
        #expect(details(summary("a", saved: "2026-12-12T01:00:00Z", highlights: 1)) == "12 Dec · 1 highlight")
        #expect(details(summary("a", saved: "2025-12-12T01:00:00Z")) == "12 Dec 2025")
        #expect(details(summary("a", saved: "nonsense")).isEmpty)
        #expect(SavedRow(summary("a")).title == "https://example.com/a")
    }

    @Test func theSearchLooksInTitlesSitesAndNotes() {
        let items = [summary("a", title: "Café life"), summary("b", site: "grug.dev"), summary("c", note: "for Life")]
        #expect(SavedRow.matching(items, " life ").map(\.id) == ["a", "c"])
        #expect(SavedRow.matching(items, "cafe").map(\.id) == ["a"])
        #expect(SavedRow.matching(items, "GRUG").map(\.id) == ["b"])
        #expect(SavedRow.matching(items, " ").count == 3)
    }

    @Test func theSyncButtonSaysWhatWaits() {
        #expect(SyncGlance().symbol == "arrow.triangle.2.circlepath" && SyncGlance().title == "Up to date")
        #expect(SyncGlance(pending: 1).symbol == "arrow.up" && SyncGlance(pending: 1).title == "1 change to send")
        #expect(SyncGlance(pending: 2).title == "2 changes to send")
        #expect(SyncGlance(incoming: true).symbol == "arrow.down")
        #expect(SyncGlance(incoming: true).title == "Changes from another device")
        let both = SyncGlance(pending: 2, incoming: true)
        #expect(both.symbol == "arrow.up.arrow.down" && both.title == "2 changes to send, and changes from another device")
        // While it runs, and after, the result wins over what waits.
        #expect(SyncGlance(pending: 2, isWorking: true).title == "Syncing")
        #expect(SyncGlance(pending: 2, justSynced: true).symbol == "checkmark")
        #expect(SyncGlance(failed: true).symbol == "exclamationmark.arrow.triangle.2.circlepath")
        #expect(SyncGlance(hasConflicts: true).title == "Choose versions to finish syncing")
    }

    @Test func aPageShowsTheNewestHighlights() {
        let all = ["1", "2", "3", "4"].map(mark)
        #expect(HighlightList.recent(all).map(\.text) == ["4", "3", "2"])
        #expect(HighlightList.moreTitle(all) == "View all 4 highlights")
        #expect(HighlightList.moreTitle(Array(all.prefix(3))) == nil)
        #expect(HighlightList.recent([]).isEmpty)
    }

    @Test func twoColumnsNeedRoom() {
        #expect(LibraryLayouts.registry.missing().isEmpty)
        func isSingle(_ target: LayoutTarget, _ width: CGFloat, _ height: CGFloat) -> Bool {
            LibraryLayouts.shape(target: target, size: CGSize(width: width, height: height)) == .single
        }
        #expect(!isSingle(.mac, 900, 600) && isSingle(.mac, 600, 400))
        #expect(!isSingle(.iPad, 900, 700) && isSingle(.iPad, 700, 1000))
        #expect(isSingle(.iPhone, 850, 390))
        #expect(LibraryLayouts.shape(target: .duoBook, size: CGSize(width: 900, height: 600)) == .split(.hinge))
    }
}
