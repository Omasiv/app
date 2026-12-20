import Foundation
import Observation
import OmasivKit

/// What the user can change in a note.
struct NoteContent: Codable, Equatable, Sendable {
    var title = ""
    var body = ""
    var tags: [String] = []

    var isBlank: Bool { title.trimmed.isEmpty && body.trimmed.isEmpty }

    init(title: String = "", body: String = "", tags: [String] = []) {
        self.title = title
        self.body = body
        self.tags = tags
    }

    init(_ note: Note) { self.init(title: note.title, body: note.body, tags: note.tags) }
}

/// Text that is not in the Library yet, as it is kept on this device (ADR 0135).
struct NoteDraft: Codable, Equatable, Sendable {
    let key: String
    /// Nil for a note that has not been made.
    let noteID: String?
    let revision: String
    /// What the note held when the user began.
    let saved: NoteContent
    let content: NoteContent
}

/// The drafts, one file each.
struct NoteDraftStore: Sendable {
    let folder: URL

    private func file(_ key: String) -> URL { folder.appendingPathComponent(key + ".json") }

    func save(_ draft: NoteDraft) throws {
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try JSONEncoder().encode(draft).write(to: file(draft.key), options: .atomic)
    }

    func remove(_ key: String) { try? FileManager.default.removeItem(at: file(key)) }

    /// A file that cannot be read is left where it is.
    func all() -> [NoteDraft] {
        let files = (try? FileManager.default.contentsOfDirectory(at: folder, includingPropertiesForKeys: nil)) ?? []
        return files.filter { $0.pathExtension == "json" }.sorted { $0.path < $1.path }.compactMap {
            try? JSONDecoder().decode(NoteDraft.self, from: Data(contentsOf: $0))
        }
    }
}

/// A note being written. The text goes to a draft on this device as the user types, and to the Library in one commit when they
/// leave it (ADR 0135).
@MainActor
@Observable
final class NoteSession {
    static let scratchpad = "scratchpad"
    static func newKey() -> String { "new-" + UUID().uuidString.lowercased() }
    static func isNew(_ key: String) -> Bool { key.hasPrefix("new-") }

    /// The note changed in the Library while the user was writing. Nothing is saved until they have chosen.
    enum Conflict: Equatable {
        case changed(Note)
        case deleted
    }

    /// The note's id, or a key of its own for a note that has not been made.
    let key: String
    private(set) var noteID: String?
    private(set) var revision: String
    private(set) var content: NoteContent
    private(set) var conflict: Conflict?
    /// Why the text is not in the Library.
    private(set) var problem: String?
    /// The note was deleted, and there was nothing to keep.
    private(set) var isGone = false
    /// How many views show it now.
    @ObservationIgnored var viewers = 0

    private var saved: NoteContent
    @ObservationIgnored private let keeper: any NoteKeeper
    @ObservationIgnored private let drafts: NoteDraftStore
    @ObservationIgnored private var draftTimer: Task<Void, Never>?
    @ObservationIgnored private var commitTask: Task<Bool, Never>?

    var isScratchpad: Bool { key == Self.scratchpad }
    var isMade: Bool { noteID != nil || isScratchpad }
    var isChanged: Bool { content != saved }
    var isCommitting: Bool { commitTask != nil }
    /// There is nothing here that the Library does not have.
    var isSettled: Bool { isGone || (conflict == nil && (isMade ? !isChanged : content.isBlank)) }

    /// A note that will be made when the user leaves it.
    init(newNote key: String, keeper: any NoteKeeper, drafts: NoteDraftStore) {
        self.key = key
        revision = ""
        content = NoteContent()
        saved = NoteContent()
        self.keeper = keeper
        self.drafts = drafts
    }

    init(_ note: Note, isScratchpad: Bool = false, keeper: any NoteKeeper, drafts: NoteDraftStore) {
        key = isScratchpad ? Self.scratchpad : note.id
        noteID = isScratchpad ? nil : note.id
        revision = note.revision
        content = NoteContent(note)
        saved = NoteContent(note)
        self.keeper = keeper
        self.drafts = drafts
    }

    /// What an earlier run of the app did not get to save.
    init(_ draft: NoteDraft, keeper: any NoteKeeper, drafts: NoteDraftStore) {
        key = draft.key
        noteID = draft.noteID
        revision = draft.revision
        content = draft.content
        saved = draft.saved
        self.keeper = keeper
        self.drafts = drafts
    }

    func edit(_ change: (inout NoteContent) -> Void) {
        var new = content
        change(&new)
        guard new != content, !isGone else { return }
        content = new
        guard draftTimer == nil else { return }
        draftTimer = Task { [weak self] in
            try? await Task.sleep(for: .milliseconds(500))
            guard !Task.isCancelled else { return }
            self?.keepDraft()
        }
    }

    /// Writes what the Library does not have to this device, now.
    func keepDraft() {
        draftTimer?.cancel()
        draftTimer = nil
        guard !isSettled else {
            drafts.remove(key)
            return
        }
        do {
            try drafts.save(
                NoteDraft(key: key, noteID: noteID, revision: revision, saved: saved, content: content))
        } catch {
            problem = "Your text could not be kept on this device: \(AppModel.describe(error))"
        }
    }

    /// Puts the text in the Library, in one commit. With nothing to save it does nothing.
    /// - Returns: whether the Library changed.
    @discardableResult
    func commit() async -> Bool {
        while let commitTask { _ = await commitTask.value }
        keepDraft()
        guard !isSettled, conflict == nil else { return false }
        // The task ends itself, so that nobody who waits for it can see it still running.
        let task = Task {
            defer { commitTask = nil }
            return await write()
        }
        commitTask = task
        return await task.value
    }

    private func write() async -> Bool {
        let sent = content
        do {
            let note = try await send(sent)
            if !isScratchpad { noteID = note.id }
            revision = note.revision
            // The core may have tidied the tags. The text in the editor stays as it is.
            saved = sent
            problem = nil
            keepDraft()
            return true
        } catch {
            await explain(error)
            return false
        }
    }

    private func send(_ new: NoteContent) async throws -> Note {
        if isScratchpad { return try await keeper.saveScratchpad(revision: revision, body: new.body) }
        guard let noteID else {
            return try await keeper.createNote(title: new.title.trimmed, body: new.body, tags: new.tags)
        }
        let title = new.title.trimmed.isEmpty ? NoteRow.untitled : new.title.trimmed
        return try await keeper.updateNote(
            noteID, revision: revision, title: new.title == saved.title ? nil : title,
            body: new.body == saved.body ? nil : new.body, tags: new.tags == saved.tags ? nil : new.tags)
    }

    private func explain(_ error: any Error) async {
        switch (error as? OmasivError)?.code {
        case "stale":
            do {
                let note = isScratchpad ? try await keeper.scratchpad() : try await keeper.note(noteID ?? "")
                show(note)
            } catch let next where (next as? OmasivError)?.code == "notFound" {
                conflict = .deleted
            } catch {
                problem = AppModel.describe(error)
            }
        case "notFound": conflict = .deleted
        default: problem = AppModel.describe(error)
        }
    }

    /// Takes in what the Library holds now, after a sync or another change.
    func refresh(_ note: Note?) {
        guard isMade, !isGone, !isCommitting else { return }
        guard let note else {
            if isChanged || conflict != nil { conflict = .deleted } else { isGone = true }
            return
        }
        if note.revision != revision { show(note) }
    }

    private func show(_ note: Note) {
        let theirs = NoteContent(note)
        if !isChanged || theirs == content {
            take(note)
        } else {
            conflict = .changed(note)
        }
    }

    private func take(_ note: Note) {
        revision = note.revision
        content = NoteContent(note)
        saved = content
        conflict = nil
        problem = nil
        keepDraft()
    }

    /// Saves the user's text over the other version, or as a new note when the old one was deleted.
    func keepMine() async -> Bool {
        switch conflict {
        case .changed(let note):
            revision = note.revision
            saved = NoteContent(note)
        case .deleted:
            noteID = nil
            revision = ""
            saved = NoteContent()
        case nil: return false
        }
        conflict = nil
        return await commit()
    }

    /// Drops the user's text.
    func keepOther() {
        switch conflict {
        case .changed(let note): take(note)
        case .deleted: abandon()
        case nil: break
        }
    }

    /// Nothing is saved from here on.
    func abandon() {
        isGone = true
        conflict = nil
        keepDraft()
    }
}
