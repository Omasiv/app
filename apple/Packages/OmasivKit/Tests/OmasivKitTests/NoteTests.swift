import Foundation
import Testing

@testable import OmasivKit

/// The real core, on this device only.
@Suite("Notes in the Library")
struct NoteTests {
    private let client = SiteClient(
        dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true),
        credentials: MemoryCredentialStore(), signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))

    private func code(_ body: () async throws -> Void) async -> String? {
        do {
            try await body()
            return nil
        } catch { return (error as? OmasivError)?.code }
    }

    @Test func aNoteIsMadeChangedAndDeleted() async throws {
        try await client.create(.library)
        #expect(try await client.notes(known: []) == NotesRead(notes: []))
        let made = try await client.createNote(title: "Trip \"ideas\"", body: "One\n\n- two\n", tags: ["travel", " "])
        #expect(made.title == "Trip \"ideas\"" && made.body == "One\n\n- two\n" && made.tags == ["travel"])
        let changed = try await client.updateNote(
            made.id, revision: made.revision, title: nil, body: "Three", tags: nil)
        #expect(changed.title == made.title && changed.body == "Three" && changed.tags == ["travel"])
        #expect(try await client.notes(known: [made]).notes == [changed], "an old text is not used again")
        #expect(try await client.notes(known: [changed]).notes == [changed])

        let stale = await code {
            _ = try await client.updateNote(made.id, revision: made.revision, title: "x", body: nil, tags: nil)
        }
        #expect(stale == "stale")
        #expect(await code { try await client.deleteNote(made.id, revision: made.revision) } == "stale")
        try await client.deleteNote(made.id, revision: changed.revision)
        #expect(try await client.notes(known: [changed]).notes.isEmpty)
        #expect(await code { _ = try await client.note(made.id) } == "notFound")
        let gone = await code {
            _ = try await client.updateNote(made.id, revision: changed.revision, title: "x", body: nil, tags: nil)
        }
        #expect(gone == "notFound")
    }

    @Test func theScratchpadStartsEmpty() async throws {
        try await client.create(.library)
        let empty = try await client.scratchpad()
        #expect(empty.body.isEmpty && empty.revision.isEmpty)
        let saved = try await client.saveScratchpad(revision: "", body: "First")
        #expect(try await client.scratchpad() == saved)
        #expect(await code { _ = try await client.saveScratchpad(revision: "", body: "Second") } == "stale")
        #expect(try await client.notes(known: []).notes.isEmpty, "it is not one of the notes")
    }
}
