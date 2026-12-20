import CoreGraphics
import Foundation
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

@Suite("The links in the Library")
@MainActor
struct LibraryModelTests {
    private let saved = FakeSaved()
    private let keeper = FakeKeeper()

    private func launch(isSet: Bool = true) async -> AppModel {
        if isSet { await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) } }
        let model = await Device(repositories: keeper, saved: saved).launch()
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

    @Test func theSyncLineCountsWhatWaits() {
        let url = "https://github.com/a/b"
        #expect(LibrarySync.waiting(RepositoryStatus()) == nil)
        #expect(LibrarySync.waiting(RepositoryStatus(isSet: true)) == "On this device only")
        #expect(LibrarySync.waiting(RepositoryStatus(isSet: true, url: url)) == nil)
        #expect(LibrarySync.waiting(RepositoryStatus(isSet: true, url: url, pending: 1)) == "1 change to sync")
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

@Suite("A saved copy as native text")
struct SavedCopyTests {
    private func blocks(_ markdown: String) -> [CopyBlock] {
        SavedCopy.blocks(markdown, page: URL(string: "https://example.com/a/b"))
    }
    private func text(_ block: CopyBlock) -> String { String(block.text.characters) }
    private func links(_ markdown: String) -> [String?] {
        blocks(markdown).flatMap { $0.text.runs.map { $0.link?.absoluteString } }
    }

    @Test func headingsParagraphsCodeAndRules() {
        let found = blocks("# One *two*\n\nSoft\nbreak\n\n```go\na\n\nb\n```\n\n---\n\n> said")
        #expect(found.map(\.kind) == [.heading(1), .paragraph, .code, .rule, .paragraph])
        #expect(found.map(text).prefix(3) == ["One two", "Soft break", "a\n\nb"])
        #expect(found.map(\.isQuote) == [false, false, false, false, true])
    }

    @Test func listsKeepTheirMarkersAndDepth() {
        let found = blocks("- one\n\n  more\n- two\n  1. in\n  2. side")
        #expect(found.map(text) == ["one", "more", "two", "in", "side"])
        #expect(found.map(\.marker) == ["•", nil, "•", "1.", "2."])
        #expect(found.map(\.listDepth) == [1, 1, 1, 2, 2])
    }

    @Test func aTableRowIsOneLine() {
        let found = blocks("| A | *B* c |\n|---|---|\n| 1 | 2 |")
        #expect(found.map(text) == ["A  |  B c", "1  |  2"])
        #expect(found.map(\.kind) == [.tableRow(isHeader: true), .tableRow(isHeader: false)])
    }

    @Test func picturesAreLinksAndOnlySafeLinksOpen() {
        #expect(blocks("![A cat](c.png)").map(text) == ["Picture: A cat"])
        #expect(blocks("![](c.png)").map(text) == ["Picture"])
        #expect(links("![A cat](c.png)") == ["https://example.com/a/c.png"])
        #expect(links("[x](/y)") == ["https://example.com/y"])
        #expect(links("[x](mailto:a@example.com)") == ["mailto:a@example.com"])
        #expect(links("[x](omasiv://do) [y](file:///etc/hosts) [z](javascript:1)").allSatisfy { $0 == nil })
    }

    @Test func anEmptyCopyHasNoBlocks() {
        #expect(blocks("").isEmpty && blocks("\n\n").isEmpty)
    }
}
