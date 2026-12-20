import Foundation
import OmasivKit

#if os(iOS)
    import UIKit
#endif

/// The Library's notes and scratchpad (ADR 0135).
extension AppModel {
    private var noteDrafts: NoteDraftStore {
        NoteDraftStore(folder: shellFolder.appendingPathComponent("note-drafts", isDirectory: true))
    }

    /// Reads the notes, and gives the ones that are open what changed in them.
    func readNotes() async {
        guard repositories[.library]?.isSet == true else {
            notes = nil
            scratchpad = nil
            noteProblems = []
            return
        }
        await saveLeftDrafts()
        let before = noteSessions.map { ($0, $0.revision) }
        do {
            let read = try await noteKeeper.notes(known: notes ?? [])
            let pad = try await noteKeeper.scratchpad()
            notes = read.notes
            noteProblems = read.problems
            scratchpad = pad
            // One that was saved during the read has a newer text than the read does.
            for (session, revision) in before where session.revision == revision {
                session.refresh(
                    session.isScratchpad ? pad : read.notes.first { $0.id == session.noteID })
            }
        } catch {
            savedProblem = Self.describe(error)
        }
    }

    /// Saves what an earlier run of the app left as drafts. One that cannot be saved stays in the list.
    func saveLeftDrafts() async {
        guard !hasReadDrafts else { return }
        hasReadDrafts = true
        // All at once, so that nobody opens one without what its draft holds.
        let left = noteDrafts.all().filter { noteSession($0.key) == nil }
            .map { NoteSession($0, keeper: noteKeeper, drafts: noteDrafts) }
        noteSessions += left
        for session in left {
            await session.commit()
            dropSettledNotes()
        }
    }

    /// The open note with this id, or with the key it had before it was made.
    func noteSession(_ key: String) -> NoteSession? {
        noteSessions.first { $0.key == key || $0.noteID == key }
    }

    /// Opens a note, the scratchpad or a new note. Each call needs one to `closeNote`.
    func openNote(_ key: String) async throws -> NoteSession {
        if let open = noteSession(key) {
            open.viewers += 1
            return open
        }
        let made: NoteSession
        if NoteSession.isNew(key) {
            made = NoteSession(newNote: key, keeper: noteKeeper, drafts: noteDrafts)
        } else if key == NoteSession.scratchpad {
            made = NoteSession(
                try await noteKeeper.scratchpad(), isScratchpad: true, keeper: noteKeeper, drafts: noteDrafts)
        } else {
            made = NoteSession(try await noteKeeper.note(key), keeper: noteKeeper, drafts: noteDrafts)
        }
        // Another view may have opened it in the meantime.
        let session = noteSession(key) ?? made
        if session === made { noteSessions.append(made) }
        session.viewers += 1
        return session
    }

    /// Saves a note that the user leaves.
    func closeNote(_ session: NoteSession) async {
        session.viewers -= 1
        await saveNotes([session])
    }

    /// Saves every open note, before a sync and when the app goes to the background.
    func saveNotes() async { await saveNotes(noteSessions) }

    private func saveNotes(_ sessions: [NoteSession]) async {
        // First, because the system may stop the app at any time after this.
        for session in sessions { session.keepDraft() }
        await Self.finishingInBackground {
            var isChanged = false
            for session in sessions where await session.commit() { isChanged = true }
            self.dropSettledNotes()
            if isChanged { await self.readLibrary() }
        }
    }

    /// Writes the drafts now. For when the app quits, where there is no time for more.
    func keepNoteDrafts() {
        for session in noteSessions { session.keepDraft() }
    }

    private func dropSettledNotes() {
        noteSessions.removeAll { $0.viewers <= 0 && $0.isSettled && !$0.isCommitting }
    }

    func keepMyNote(_ session: NoteSession) async {
        if await session.keepMine() { await readLibrary() }
    }

    /// Makes a note from a passage of the open scratchpad.
    func makeNote(from range: NSRange, of session: NoteSession) async {
        await Self.finishingInBackground {
            if await session.makeNote(from: range) { await self.readLibrary() }
        }
    }

    /// Deletes a note with what is being written in it.
    func deleteNote(_ key: String) async throws {
        let session = noteSession(key)
        await session?.commit()
        if let session, !session.isMade {
            session.abandon()
            dropSettledNotes()
            return
        }
        let id = session?.noteID ?? key
        guard let revision = session?.revision ?? notes?.first(where: { $0.id == id })?.revision else { return }
        do {
            try await noteKeeper.deleteNote(id, revision: revision)
        } catch {
            await readLibrary()
            savedProblem = Self.describe(error)
            throw error
        }
        session?.abandon()
        dropSettledNotes()
        await readLibrary()
    }

    /// Asks the system for the time to finish when the app goes to the background.
    private static func finishingInBackground(_ work: @MainActor () async -> Void) async {
        #if os(iOS)
            let task = UIApplication.shared.beginBackgroundTask()
            await work()
            if task != .invalid { UIApplication.shared.endBackgroundTask(task) }
        #else
            await work()
        #endif
    }
}
