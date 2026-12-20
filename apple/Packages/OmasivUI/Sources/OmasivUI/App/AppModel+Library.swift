import Foundation
import OmasivKit

/// The links saved in the Library (ADR 0132). Every change is made on this device, and waits there for a sync.
extension AppModel {
    /// Reads the Library's state and its saved links. It uses no network.
    func readLibrary() async {
        await readRepository(.library)
        await readSavedItems()
        await readNotes()
        await readMaps()
    }

    func readSavedItems() async {
        guard repositories[.library]?.isSet == true else {
            savedItems = nil
            return
        }
        do {
            savedItems = try await savedKeeper.savedItems()
            savedRevision += 1
            savedProblem = nil
        } catch {
            savedProblem = Self.describe(error)
        }
    }

    func savedItem(_ id: String) async throws -> SavedItem { try await savedKeeper.savedItem(id) }

    /// Saves a link with a copy of its page. It can take as long as the page does.
    func saveLink(_ text: String, note: String) async throws {
        let address = try Self.webAddress(text)
        savingLinks += 1
        defer { savingLinks -= 1 }
        try await changingLibrary { _ = try await self.savedKeeper.saveLink(address, note: note.trimmed) }
    }

    func setSavedNote(_ id: String, note: String) async throws {
        try await changingLibrary { _ = try await self.savedKeeper.setSavedNote(id, note: note.trimmed) }
    }

    /// Keeps a passage of the copy. One that is kept already is not kept twice.
    func addHighlight(_ text: String, to id: String, now: Date = Date()) async throws {
        let text = text.trimmed
        guard !text.isEmpty else { return }
        try await changeHighlights(of: id) { list in
            guard !list.contains(where: { $0.text == text }) else { return }
            list.append(SavedHighlight(text: text, added: now.formatted(.iso8601), note: ""))
        }
    }

    func setHighlightNote(_ highlight: SavedHighlight, note: String, in id: String) async throws {
        try await changeHighlights(of: id) { list in
            guard let index = list.firstIndex(of: highlight) else {
                throw OmasivError(code: "notFound", message: "This highlight was removed.")
            }
            list[index] = SavedHighlight(text: highlight.text, added: highlight.added, note: note.trimmed)
        }
    }

    func removeHighlight(_ highlight: SavedHighlight, from id: String) async throws {
        try await changeHighlights(of: id) { list in
            if let index = list.firstIndex(of: highlight) { list.remove(at: index) }
        }
    }

    /// Changes the highlights as they are now, because a sync may have brought more since they were shown.
    private func changeHighlights(
        of id: String, _ change: @MainActor (inout [SavedHighlight]) throws -> Void
    ) async throws {
        try await changingLibrary {
            let old = try await self.savedKeeper.savedItem(id).highlightList
            var list = old
            try change(&list)
            if list != old { _ = try await self.savedKeeper.setSavedHighlights(id, list) }
        }
    }

    func refetchSavedItem(_ id: String) async throws {
        try await changingLibrary { _ = try await self.savedKeeper.refetchSavedItem(id) }
    }

    func deleteSavedItem(_ id: String) async throws {
        try await changingLibrary { try await self.savedKeeper.deleteSavedItem(id) }
    }

    /// Makes a change and reads the result, also after a failure. The failure shows on the Library's page.
    private func changingLibrary(_ body: @MainActor () async throws -> Void) async throws {
        do {
            try await body()
        } catch {
            await readLibrary()
            savedProblem = Self.describe(error)
            throw error
        }
        await readLibrary()
    }

    private static func webAddress(_ text: String) throws -> String {
        let text = text.trimmed
        guard SavedRow.webURL(text) != nil else {
            throw OmasivError(code: "invalid", message: "Enter a link that starts with https:// or http://.")
        }
        return text
    }
}
