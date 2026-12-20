import Foundation
import Testing

@testable import OmasivKit

/// The real core, on this device only. The address is this device's own, where nothing answers.
@Suite("Links saved in the Library")
struct SavedItemTests {
    private let client = SiteClient(
        dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true),
        credentials: MemoryCredentialStore(), signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
    private let url = "http://127.0.0.1:1/page"

    private func code(_ body: () async throws -> Void) async -> String? {
        do {
            try await body()
            return nil
        } catch { return (error as? OmasivError)?.code }
    }

    @Test func aPageThatCannotBeReadIsSavedAndEdited() async throws {
        try await client.create(.library)
        #expect(try await client.savedItems().isEmpty)
        let item = try await client.saveLink(url, note: "Why \"this\"\nmatters")
        #expect(item.url == url && item.copy == "none" && !item.copyError.isEmpty)
        #expect(item.note == "Why \"this\"\nmatters")
        #expect(try await client.savedItems().map(\.id) == [item.id])

        let marks = [SavedHighlight(text: "One", added: "2026-12-20T10:00:00Z", note: "")]
        #expect(try await client.setSavedHighlights(item.id, marks).highlightList == marks)
        let noted = try await client.setSavedNote(item.id, note: "")
        #expect(noted.note.isEmpty && noted.highlightList == marks, "an edit changes only its own field")
        #expect(try await !client.refetchSavedItem(item.id).copyError.isEmpty)
        #expect(try await client.savedItem(item.id).highlightList == marks)

        try await client.deleteSavedItem(item.id)
        #expect(try await client.savedItems().isEmpty)
        #expect(await code { _ = try await client.savedItem(item.id) } == "notFound")
    }

    @Test func savingTheSameLinkAgainKeepsOneItem() async throws {
        try await client.create(.library)
        let first = try await client.saveLink(url, note: "first")
        #expect(try await client.saveLink(url, note: "").note == "first")
        #expect(try await client.saveLink(url, note: "second").id == first.id)
        #expect(try await client.savedItems().map(\.note) == ["second"])
    }

    @Test func aQuoteIsKeptOnceOnItsLink() async throws {
        try await client.create(.library)
        let first = try await client.saveLink(url, note: "first")
        _ = try await client.saveQuote("words", of: url, note: "why")
        let item = try await client.saveQuote("words", of: url, note: "")
        #expect(item.id == first.id && item.note == "first")
        #expect(item.highlightList.map(\.text) == ["words"] && item.highlightList.map(\.note) == ["why"])
    }
}
