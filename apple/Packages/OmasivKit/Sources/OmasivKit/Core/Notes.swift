import Foundation
import OmasivCore

/// The notes as they were read, and the files among them that are not notes.
public struct NotesRead: Equatable, Sendable {
    public let notes: [Note]
    public let problems: [NoteDiagnostic]

    public init(notes: [Note], problems: [NoteDiagnostic] = []) {
        self.notes = notes
        self.problems = problems
    }
}

/// Keeps the Library's notes and its scratchpad on this device (ADR 0072, 0073, 0135). Every write names the revision it was
/// made from, and is refused with "stale" when the note has changed since.
public protocol NoteKeeper: Sendable {
    /// The notes with their text, newest first.
    /// - Parameter known: notes read before. One with the same revision is not read again.
    func notes(known: [Note]) async throws -> NotesRead
    func note(_ id: String) async throws -> Note
    func createNote(title: String, body: String, tags: [String]) async throws -> Note
    /// Changes the fields that are given, in one commit.
    func updateNote(_ id: String, revision: String, title: String?, body: String?, tags: [String]?) async throws -> Note
    func deleteNote(_ id: String, revision: String) async throws
    /// The scratchpad. Its revision is "" until something has been saved in it.
    func scratchpad() async throws -> Note
    func saveScratchpad(revision: String, body: String) async throws -> Note
}

extension SiteClient: NoteKeeper {
    public nonisolated func notes(known: [Note]) async throws -> NotesRead {
        let dir = repositoriesDir
        return try await Self.noteCall {
            let list = try CoreReply.value(NoteList.self, from: BridgeNotesList(dir))
            let old = Dictionary(known.map { ($0.revision, $0) }, uniquingKeysWith: { first, _ in first })
            let notes = try list.notes.map { summary in
                if let same = old[summary.revision], same.id == summary.id { return same }
                return try CoreReply.value(Note.self, from: BridgeNoteGet(dir, summary.id))
            }
            return NotesRead(notes: notes, problems: list.diagnostics)
        }
    }

    public nonisolated func note(_ id: String) async throws -> Note {
        let dir = repositoriesDir
        return try await Self.noteCall { try CoreReply.value(Note.self, from: BridgeNoteGet(dir, id)) }
    }

    public nonisolated func createNote(title: String, body: String, tags: [String]) async throws -> Note {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(tags), as: UTF8.self)
        return try await Self.noteCall {
            try CoreReply.value(Note.self, from: BridgeNoteCreate(dir, title, body, json))
        }
    }

    public nonisolated func updateNote(
        _ id: String, revision: String, title: String?, body: String?, tags: [String]?
    ) async throws -> Note {
        let dir = repositoriesDir
        let edit = NoteEdit(title: title, body: body, tags: tags)
        let json = String(decoding: try JSONEncoder().encode(edit), as: UTF8.self)
        return try await Self.noteCall {
            try CoreReply.value(Note.self, from: BridgeNoteUpdate(dir, id, revision, json))
        }
    }

    public nonisolated func deleteNote(_ id: String, revision: String) async throws {
        let dir = repositoriesDir
        try await Self.noteCall { try CoreReply.empty(BridgeNoteDelete(dir, id, revision)) }
    }

    public nonisolated func scratchpad() async throws -> Note {
        let dir = repositoriesDir
        return try await Self.noteCall { try CoreReply.value(Note.self, from: BridgeScratchpadGet(dir)) }
    }

    public nonisolated func saveScratchpad(revision: String, body: String) async throws -> Note {
        let dir = repositoriesDir
        return try await Self.noteCall {
            try CoreReply.value(Note.self, from: BridgeScratchpadSave(dir, revision, body))
        }
    }

    private nonisolated static func noteCall<T: Sendable>(_ call: @escaping @Sendable () throws -> T) async throws -> T
    {
        try await Task.detached { try call() }.value
    }
}

/// A field that is nil is left out of the JSON, and stays as it is.
private struct NoteEdit: Encodable {
    let title: String?
    let body: String?
    let tags: [String]?
}
