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

/// A passage of the scratchpad that becomes a note (ADR 0073, 0138).
public struct ScratchpadPassage: Encodable, Equatable, Sendable {
    /// The revision the text was read at. "" for a scratchpad that has not been saved.
    public let expectedRevision: String
    /// The scratchpad's whole text, also what is not saved yet.
    public let body: String
    public let selectedText: String
    public let title: String
    /// Names this request. The same request with the same id never makes a second note.
    public let operationID: String
    /// Where the passage is, in UTF-16.
    public let start: Int
    public let end: Int

    /// - Returns: nil when the range is not in the text, or cuts a character in two.
    public init?(_ range: NSRange, of body: String, revision: String, title: String) {
        guard let found = Range(range, in: body),
            found.lowerBound.samePosition(in: body.unicodeScalars) != nil,
            found.upperBound.samePosition(in: body.unicodeScalars) != nil
        else { return nil }
        expectedRevision = revision
        self.body = body
        selectedText = String(body[found])
        self.title = title
        operationID = UUID().uuidString.replacing("-", with: "").lowercased()
        start = range.location
        end = range.location + range.length
    }

    /// Whether only the id differs.
    public func asksTheSame(as other: ScratchpadPassage) -> Bool {
        (expectedRevision, body, title, start, end)
            == (other.expectedRevision, other.body, other.title, other.start, other.end)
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
    /// Makes a note from a passage and puts its link in the passage's place, in one commit. After an error the commit may have
    /// been made, so the next try must be the same request.
    func makeNote(from passage: ScratchpadPassage) async throws -> ScratchpadAttempt
    /// Keeps a picture in the Library and gives the link a note writes for it, relative to the note: "pictures/<name>"
    /// (ADR 0166). Not a picture is "invalid".
    func addPicture(_ data: Data) async throws -> String
    /// The picture a note links to, as a file on this device. A link that is not to one is "notFound".
    func pictureFile(_ link: String) async throws -> URL
    /// The Library's pictures, newest first, each with the notes that link to it (ADR 0167).
    func libraryPictures() async throws -> [LibraryPicture]
    /// Removes a picture. One that a note links to is "inUse" unless `force`.
    /// Deletes pictures in one commit (ADR 0171). A picture a note uses is "inUse" unless `unlink`, which takes its lines
    /// out of the notes too.
    func deletePictures(_ links: [String], unlink: Bool) async throws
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

    public nonisolated func makeNote(from passage: ScratchpadPassage) async throws -> ScratchpadAttempt {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(passage), as: UTF8.self)
        return try await Self.noteCall {
            try CoreReply.value(ScratchpadAttempt.self, from: BridgeScratchpadTryExtract(dir, json))
        }
    }

    public nonisolated func addPicture(_ data: Data) async throws -> String {
        let dir = repositoriesDir
        // Bytes do not cross the bridge: the picture goes through a file in a folder of the app's own.
        let uploads = FileManager.default.temporaryDirectory.appendingPathComponent("NotePictures", isDirectory: true)
        return try await Self.noteCall {
            try FileManager.default.createDirectory(at: uploads, withIntermediateDirectories: true)
            let file = uploads.appendingPathComponent(UUID().uuidString)
            try data.write(to: file)
            defer { try? FileManager.default.removeItem(at: file) }
            return try CoreReply.check(BridgeNotePictureAdd(dir, uploads.path, file.path)).value
        }
    }

    public nonisolated func pictureFile(_ link: String) async throws -> URL {
        let dir = repositoriesDir
        let cache = try FileManager.default.url(
            for: .cachesDirectory, in: .userDomainMask, appropriateFor: nil, create: true
        ).appendingPathComponent("LibraryPictures", isDirectory: true)
        return try await Self.noteCall {
            URL(fileURLWithPath: try CoreReply.check(BridgeNotePictureFile(dir, link, cache.path)).path)
        }
    }

    public nonisolated func libraryPictures() async throws -> [LibraryPicture] {
        let dir = repositoriesDir
        return try await Self.noteCall { try CoreReply.value([LibraryPicture].self, from: BridgeLibraryPictures(dir)) }
    }

    public nonisolated func deletePictures(_ links: [String], unlink: Bool) async throws {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(links), as: UTF8.self)
        try await Self.noteCall { try CoreReply.empty(BridgeNotePicturesDelete(dir, json, unlink)) }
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
