import Foundation
import OmasivCore

/// Keeps the links saved in the Library on this device (ADR 0074, 0132). Tests use one of their own. Nothing here sends or
/// receives the Library itself: that is a sync.
public protocol SavedItemKeeper: Sendable {
    /// The saved items, newest first.
    func savedItems() async throws -> [SavedItemSummary]
    func savedItem(_ id: String) async throws -> SavedItem
    /// Reads the page and saves the link with a copy of its text. A page that cannot be read is saved without one. A link
    /// that is saved already gets the new note, when there is one.
    func saveLink(_ url: String, note: String) async throws -> SavedItem
    /// Saves the link with a passage of its page as a highlight, and the note on that. A passage that is there already is not added
    /// again (ADR 0140).
    func saveQuote(_ text: String, of url: String, note: String) async throws -> SavedItem
    func setSavedNote(_ id: String, note: String) async throws -> SavedItem
    func setSavedHighlights(_ id: String, _ highlights: [SavedHighlight]) async throws -> SavedItem
    /// Reads the page again. When that fails the old copy stays, and the answer says why.
    func refetchSavedItem(_ id: String) async throws -> SavedItem
    func deleteSavedItem(_ id: String) async throws
}

extension SiteClient: SavedItemKeeper {
    public nonisolated func savedItems() async throws -> [SavedItemSummary] {
        let dir = repositoriesDir
        return try await Self.savedCall { try CoreReply.value(SavedList.self, from: BridgeSavedList(dir)).items }
    }

    public nonisolated func savedItem(_ id: String) async throws -> SavedItem {
        let dir = repositoriesDir
        return try await Self.savedCall { try CoreReply.value(SavedItem.self, from: BridgeSavedGet(dir, id)) }
    }

    public nonisolated func saveLink(_ url: String, note: String) async throws -> SavedItem {
        let dir = repositoriesDir
        let json = try Self.json(["url": url, "note": note])
        return try await Self.savedCall { try CoreReply.value(SavedItem.self, from: BridgeSavedSave(dir, json)) }
    }

    public nonisolated func saveQuote(_ text: String, of url: String, note: String) async throws -> SavedItem {
        struct Input: Encodable {
            let url: String
            let quotes: [[String: String]]
        }
        let dir = repositoriesDir
        let json = try Self.json(Input(url: url, quotes: [["text": text, "note": note]]))
        return try await Self.savedCall { try CoreReply.value(SavedItem.self, from: BridgeSavedSave(dir, json)) }
    }

    public nonisolated func setSavedNote(_ id: String, note: String) async throws -> SavedItem {
        try await updateSaved(id, try Self.json(["note": note]))
    }

    public nonisolated func setSavedHighlights(_ id: String, _ highlights: [SavedHighlight]) async throws -> SavedItem {
        try await updateSaved(id, try Self.json(["highlights": highlights]))
    }

    public nonisolated func refetchSavedItem(_ id: String) async throws -> SavedItem {
        let dir = repositoriesDir
        return try await Self.savedCall { try CoreReply.value(SavedItem.self, from: BridgeSavedRefetch(dir, id)) }
    }

    public nonisolated func deleteSavedItem(_ id: String) async throws {
        let dir = repositoriesDir
        try await Self.savedCall { try CoreReply.empty(BridgeSavedDelete(dir, id)) }
    }

    /// The fields left out of the JSON stay as they are.
    private nonisolated func updateSaved(_ id: String, _ json: String) async throws -> SavedItem {
        let dir = repositoriesDir
        return try await Self.savedCall { try CoreReply.value(SavedItem.self, from: BridgeSavedUpdate(dir, id, json)) }
    }

    private nonisolated static func json(_ value: some Encodable) throws -> String {
        String(decoding: try JSONEncoder().encode(value), as: UTF8.self)
    }

    private nonisolated static func savedCall<T: Sendable>(_ call: @escaping @Sendable () throws -> T) async throws -> T
    {
        try await Task.detached { try call() }.value
    }
}
