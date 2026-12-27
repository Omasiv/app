import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

private let first = String(repeating: "a", count: 32)

func sample(_ id: String, _ revision: String, title: String = "Title", body: String = "", tags: [String] = [])
    -> Note
{
    Note(id: id, title: title, revision: revision, tags: tags, created: "", updated: "2026-12-20T10:00:00Z", body: body)
}

/// Keeps the notes in memory, with the core's rule about revisions.
actor FakeNotes: NoteKeeper {
    var kept: [Note] = []
    var pad = sample("scratchpad", "")
    var refusal: OmasivError?
    let gate = Gate()
    private(set) var asked: [String] = []
    private var count = 0

    func set(_ change: @Sendable (isolated FakeNotes) -> Void) { change(self) }

    var pictures: [String: Data] = [:]

    func addPicture(_ data: Data) async throws -> String {
        let link = "pictures/\(String(repeating: "a", count: 31))\(pictures.count).png"
        pictures[link] = data
        return link
    }

    func libraryPictures() async throws -> [LibraryPicture] {
        pictures.keys.sorted().map { LibraryPicture(link: $0, added: "", usedBy: []) }
    }

    private(set) var deleted: [([String], Bool)] = []

    func deletePictures(_ links: [String], unlink: Bool) async throws {
        deleted.append((links, unlink))
        for link in links { pictures[link] = nil }
    }

    func pictureFile(_ link: String) async throws -> URL {
        guard let data = pictures[link] else { throw OmasivError(code: "notFound", message: "no picture") }
        let file = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString + ".png")
        try data.write(to: file)
        return file
    }

    private func write(_ what: String) async throws -> String {
        asked.append(what)
        _ = await gate.pass()
        if let refusal { throw refusal }
        count += 1
        return "r\(count)"
    }
    private func index(_ id: String, _ revision: String) throws -> Int {
        guard let index = kept.firstIndex(where: { $0.id == id }) else {
            throw OmasivError(code: "notFound", message: "gone")
        }
        guard kept[index].revision == revision else { throw OmasivError(code: "stale", message: "changed") }
        return index
    }

    func notes(known: [Note]) async throws -> NotesRead { NotesRead(notes: kept) }
    func note(_ id: String) async throws -> Note {
        guard let found = kept.first(where: { $0.id == id }) else {
            throw OmasivError(code: "notFound", message: "gone")
        }
        return found
    }
    func createNote(title: String, body: String, tags: [String]) async throws -> Note {
        let revision = try await write("create \(title)|\(body)")
        let made = sample(String(repeating: "f", count: 32), revision, title: title, body: body, tags: tags)
        kept.insert(made, at: 0)
        return made
    }
    func updateNote(_ id: String, revision: String, title: String?, body: String?, tags: [String]?) async throws -> Note
    {
        let next = try await write("update \(title ?? "-")|\(body ?? "-")|\(tags?.joined(separator: ",") ?? "-")")
        let at = try index(id, revision)
        let old = kept[at]
        kept[at] = sample(
            id, next, title: title ?? old.title, body: body ?? old.body, tags: tags ?? old.tags)
        return kept[at]
    }
    func deleteNote(_ id: String, revision: String) async throws {
        _ = try await write("delete")
        kept.remove(at: try index(id, revision))
    }
    func scratchpad() async throws -> Note { pad }
    func saveScratchpad(revision: String, body: String) async throws -> Note {
        let next = try await write("pad \(body)")
        guard revision == pad.revision else { throw OmasivError(code: "stale", message: "changed") }
        pad = sample("scratchpad", next, body: body)
        return pad
    }
    private(set) var operations: [String] = []
    func makeNote(from passage: ScratchpadPassage) async throws -> ScratchpadAttempt {
        operations.append(passage.operationID)
        let next = try await write("note \(passage.title)|\(passage.selectedText)")
        guard passage.expectedRevision == pad.revision, !passage.body.contains("```") else {
            return ScratchpadAttempt(rejected: true, error: "no", note: sample("", ""), scratchpad: pad)
        }
        let made = sample(first, next, title: passage.title, body: passage.selectedText)
        kept.insert(made, at: 0)
        let body = (passage.body as NSString).replacingCharacters(
            in: NSRange(location: passage.start, length: passage.end - passage.start), with: "[link]")
        pad = sample("scratchpad", next, body: body)
        return ScratchpadAttempt(rejected: false, error: "", note: made, scratchpad: pad)
    }
}

@Suite("Writing notes")
@MainActor
struct NoteSessionTests {
    private let keeper = FakeKeeper()
    private let fake = FakeNotes()
    private let device: Device

    init() {
        device = Device(repositories: keeper, notes: fake)
    }

    private var drafts: [NoteDraft] {
        NoteDraftStore(folder: device.dir.appendingPathComponent("shell/note-drafts", isDirectory: true)).all()
    }

    private func launch(_ notes: [Note] = [sample(first, "r0", body: "Old")]) async -> AppModel {
        await fake.set { $0.kept = notes }
        return await relaunch()
    }

    private func relaunch() async -> AppModel {
        await keeper.set { $0.kept[.library] = RepositoryStatus(isSet: true) }
        let model = await device.launch()
        await model.readLibrary()
        return model
    }

    @Test func manyEditsAreOneCommit() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        for text in ["O", "On", "One"] { session.edit { $0.body = text } }
        session.edit { $0.tags = ["x"] }
        #expect(await fake.asked.isEmpty)
        session.keepDraft()
        #expect(drafts.map(\.content.body) == ["One"])
        await model.closeNote(session)
        #expect(await fake.asked == ["update -|One|x"], "the title did not change")
        #expect(drafts.isEmpty && model.noteSessions.isEmpty)
        #expect(model.notes?.first?.body == "One")
    }

    @Test func aNoteThatWasOnlyReadIsNotSaved() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "x" }
        session.edit { $0.body = "Old" }
        await model.closeNote(session)
        #expect(await fake.asked.isEmpty && drafts.isEmpty)
    }

    @Test func aNewNoteIsMadeOnceAndAnEmptyOneNever() async throws {
        let model = await launch([])
        let empty = try await model.openNote(NoteSession.newKey())
        await model.closeNote(empty)
        #expect(await fake.asked.isEmpty && model.noteSessions.isEmpty)

        let key = NoteSession.newKey()
        let session = try await model.openNote(key)
        session.edit { $0.body = "Hello" }
        #expect(NoteRow.all([], sessions: model.noteSessions, words: "").map(\.title) == ["Untitled note"])
        await model.saveNotes()
        session.edit { $0.title = "Named" }
        #expect(NoteRow.all(model.notes ?? [], sessions: model.noteSessions, words: "").map(\.title) == ["Named"])
        #expect(model.noteSession(session.noteID ?? "") === session)
        await model.closeNote(session)
        #expect(await fake.asked == ["create |Hello", "update Named|-|-"])
    }

    @Test func textTypedDuringASaveIsSavedNext() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "One" }
        await fake.gate.arm()
        let saving = Task { await model.saveNotes() }
        await fake.gate.untilHeld()
        session.edit { $0.body = "One two" }
        await fake.gate.open()
        await saving.value
        #expect(session.content.body == "One two" && session.isChanged && session.conflict == nil)
        await model.closeNote(session)
        #expect(await fake.kept.first?.body == "One two")
    }

    @Test func aDraftLeftBehindIsSavedAtTheNextLaunch() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "Typed before the crash" }
        model.keepNoteDrafts()
        let next = await relaunch()
        #expect(next.notes?.first?.body == "Typed before the crash")
        #expect(drafts.isEmpty && next.noteSessions.isEmpty)
    }

    @Test func aFailureKeepsTheText() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "Mine" }
        await fake.set { $0.refusal = OmasivError(code: "io", message: "disk full") }
        await model.closeNote(session)
        #expect(session.problem != nil && drafts.map(\.content.body) == ["Mine"])
        #expect(NoteRow.all(model.notes ?? [], sessions: model.noteSessions, words: "").first?.needsAttention == true)
        await fake.set { $0.refusal = nil }
        #expect(try await model.openNote(first) === session)
        await model.closeNote(session)
        #expect(await fake.kept.first?.body == "Mine")
        #expect(drafts.isEmpty && model.noteSessions.isEmpty)
    }

    @Test func aSyncChangesANoteThatIsOnlyOpen() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        await fake.set { $0.kept = [sample(first, "other", body: "Theirs")] }
        await model.readLibrary()
        #expect(session.content.body == "Theirs" && session.conflict == nil)
        await fake.set { $0.kept = [] }
        await model.readLibrary()
        #expect(session.isGone)
    }

    @Test(arguments: [true, false])
    func theUserChoosesWhenBothChanged(keepsMine: Bool) async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "Mine" }
        let theirs = sample(first, "other", body: "Theirs")
        await fake.set { $0.kept = [theirs] }
        await model.closeNote(session)
        #expect(session.conflict == .changed(theirs) && session.content.body == "Mine")
        #expect(await fake.kept.first?.body == "Theirs", "nothing is saved before the user chose")
        #expect(drafts.count == 1 && model.noteSessions.count == 1)
        if keepsMine { await model.keepMyNote(session) } else { session.keepOther() }
        #expect(session.conflict == nil && session.content.body == (keepsMine ? "Mine" : "Theirs"))
        #expect(await fake.kept.first?.body == (keepsMine ? "Mine" : "Theirs"))
        #expect(drafts.isEmpty)
    }

    @Test func textInADeletedNoteCanBeKept() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        session.edit { $0.body = "Mine" }
        await fake.set { $0.kept = [] }
        await model.closeNote(session)
        #expect(session.conflict == .deleted)
        await model.keepMyNote(session)
        #expect(await fake.kept.map(\.body) == ["Mine"])
    }

    @Test func theScratchpadIsSavedLikeANote() async throws {
        let model = await launch([])
        let session = try await model.openNote(NoteSession.scratchpad)
        session.edit { $0.body = "A thought" }
        try await model.syncRepository(.library)
        #expect(await fake.asked == ["pad A thought"], "a sync takes what is being written")
        #expect(model.scratchpad?.body == "A thought" && model.notes?.isEmpty == true)
    }

    private func scratchpad(_ body: String) async throws -> (AppModel, NoteSession) {
        let model = await launch([])
        let session = try await model.openNote(NoteSession.scratchpad)
        session.edit { $0.body = body }
        return (model, session)
    }

    @Test func aPassageBecomesANoteWithTheTextThatIsNotSavedYet() async throws {
        let (model, session) = try await scratchpad("a\n# An idea\nmore\nb")
        await model.makeNote(from: NSRange(location: 2, length: 14), of: session)
        #expect(await fake.asked == ["note An idea|# An idea\nmore"])
        #expect(session.content.body == "a\n[link]\nb" && session.isSettled && session.passageProblem == nil)
        #expect(model.notes?.map(\.title) == ["An idea"] && drafts.isEmpty)
        await model.makeNote(from: NSRange(location: 1, length: 1), of: session)
        await model.closeNote(session)
        #expect(await fake.asked.count == 1, "a line end is not a passage, and there is nothing left to save")
    }

    @Test func textTypedWhileANoteIsMadeIsKept() async throws {
        let (model, session) = try await scratchpad("one two")
        await fake.gate.arm()
        let making = Task { await model.makeNote(from: NSRange(location: 0, length: 3), of: session) }
        await fake.gate.untilHeld()
        session.edit { $0.body = "one two three" }
        await fake.gate.open()
        await making.value
        #expect(session.content.body == "one two three" && session.isChanged && session.conflict == nil)
        await model.closeNote(session)
        #expect(await fake.pad.body == "one two three")
        #expect(await fake.kept.map(\.body) == ["one"])
    }

    @Test func aPassageWithNoAnswerIsAskedAgainWithTheSameID() async throws {
        let (model, session) = try await scratchpad("one two")
        let range = NSRange(location: 0, length: 3)
        await fake.set { $0.refusal = OmasivError(code: "io", message: "disk full") }
        await model.makeNote(from: range, of: session)
        #expect(session.passageProblem != nil && session.content.body == "one two")
        #expect(drafts.map(\.content.body) == ["one two"])
        await fake.set { $0.refusal = nil }
        await model.makeNote(from: range, of: session)
        let ids = await fake.operations
        #expect(ids.count == 2 && Set(ids).count == 1 && session.passageProblem == nil)
        await model.makeNote(from: range, of: session)
        #expect(Set(await fake.operations).count == 2)
    }

    @Test func aRefusedPassageChangesNothing() async throws {
        let (model, session) = try await scratchpad("one\n```")
        await model.makeNote(from: NSRange(location: 0, length: 3), of: session)
        #expect(session.passageProblem?.contains("```") == true && session.content.body == "one\n```")
        #expect(session.conflict == nil)
        let theirs = sample("scratchpad", "other", body: "Theirs")
        await fake.set { $0.pad = theirs }
        await model.makeNote(from: NSRange(location: 0, length: 3), of: session)
        #expect(session.conflict == .changed(theirs) && session.content.body == "one\n```")
        #expect(await fake.kept.isEmpty)
    }

    @Test func aDeletedNoteIsNotSavedAgain() async throws {
        let model = await launch()
        let session = try await model.openNote(first)
        try await model.deleteNote(first)
        session.edit { $0.body = "late" }
        await model.closeNote(session)
        #expect(await fake.asked == ["delete"])
        #expect(await fake.kept.isEmpty && model.noteSessions.isEmpty && drafts.isEmpty)
    }
}

@Suite("Notes as text")
struct NoteTextTests {
    @Test func anExcerptHasNoSigns() {
        let body = "# Head\n\n- [ ] buy **milk**\n<!-- mark -->\n> see [the page](https://a.b)\n1. `one`"
        #expect(NoteRow.excerpt(body) == "Head buy milk see the page one")
        #expect(NoteRow.excerpt("\n\n").isEmpty)
        #expect(NoteRow.excerpt("- [a](notes/b.md) <!-- extraction:1 -->\n<!-- two\nlines -->") == "a")
    }

    @Test func aPassageGivesItsTitle() {
        #expect(NoteRow.title(of: "\n\n- [ ] buy **milk**\nmore") == "buy milk")
        #expect(NoteRow.title(of: "```\n---") == "---" && NoteRow.title(of: " \n").isEmpty)
        let long = NoteRow.title(of: String(repeating: "word ", count: 40))
        #expect(long.hasSuffix("word…") && long.count <= 81)
    }

    @MainActor
    @Test func notesAreFoundByTitleTextAndTag() {
        let notes = [
            sample("1", "a", title: "Café"), sample("2", "b", body: "ferry times"), sample("3", "c", tags: ["Travel"]),
        ]
        func found(_ words: String) -> [String] { NoteRow.all(notes, sessions: [], words: words).map(\.id) }
        #expect(found("cafe") == ["1"] && found("FERRY") == ["2"] && found("travel") == ["3"])
        #expect(found(" ") == ["1", "2", "3"] && found("zzz").isEmpty)
    }

    @Test func tagsAreSplitAtCommas() {
        #expect(NoteRow.tags(" travel, Food ,,travel,two words") == ["travel", "Food", "two words"])
    }

    @Test func thePreviewHasBoxesAndNoMarks() {
        #expect(
            FinishedText.page("- [ ] a\n- [x] b\n<!-- m -->\n```\n- [ ] c\n```") == "- ☐ a\n- ☑ b\n```\n- [ ] c\n```")
    }

    @Test func aMarkAtTheEndOfALineIsHidden() {
        #expect(FinishedText.page("- a <!-- extraction:1 -->\nb") == "- a \nb")
    }

    private func link(_ markdown: String, page: URL?) -> URL? {
        guard case .text(let text)? = SavedCopy.segments(markdown, page: page).first else { return nil }
        return text.pieces.compactMap(\.link).first
    }

    @Test func linksBetweenNotesOpenInTheApp() throws {
        let (note, pad) = (LibraryPlace.base(isScratchpad: false), LibraryPlace.base(isScratchpad: true))
        #expect(LibraryPlace(link: try #require(link("[a](\(first).md)", page: note))) == .note(first))
        #expect(LibraryPlace(link: try #require(link("[a](notes/\(first).md)", page: pad))) == .note(first))
        #expect(LibraryPlace(link: try #require(link("[a](saved/ab-1/index.md)", page: note))) == .link("ab-1"))
        #expect(link("[a](../../etc/passwd)", page: note) == nil)
        #expect(link("[a](https://example.com/b)", page: note)?.host() == "example.com")
        let inCopy = link("[a](omasiv-library:///notes/\(first).md)", page: URL(string: "https://example.com"))
        #expect(inCopy == nil, "a saved page cannot open the user's notes")
    }
}
