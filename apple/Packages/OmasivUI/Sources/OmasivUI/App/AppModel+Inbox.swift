import Foundation
import Network
import OmasivInbox
import OmasivKit

/// What other apps share with this one (ADR 0139, 0140).
extension AppModel {
    /// Whether the system has a network now.
    public nonisolated static func hasNetwork() async -> Bool {
        for await path in NWPathMonitor() { return path.status == .satisfied }
        return true
    }

    /// Adds something through the inbox, so that it waits there when it can't be saved now.
    func addToInbox(_ item: SharedItem) throws -> Task<Void, Never> {
        guard let shareInbox else {
            throw OmasivError(code: "library", message: "This build can't capture, because it has no shared folder.")
        }
        try shareInbox.add(item)
        return Task {
            await untilLoaded()
            await takeSharedItems()
        }
    }

    private func readWaitingItems() { waitingItems = shareInbox.map { $0.all().reversed() } ?? [] }

    /// Saves what waits. Each item stays in the inbox until it is in the Library, so a failure or a quit loses nothing.
    func takeSharedItems() async {
        guard let shareInbox, !isTakingItems else { return }
        isTakingItems = true
        defer { isTakingItems = false }
        readWaitingItems()
        guard !waitingItems.isEmpty else { return }
        await readRepository(.library)
        guard repositories[.library]?.isSet == true else { return }
        // Without a network a link would keep no title and no copy. Text needs none.
        let isOnline = await isOnline()
        var tried: Set<UUID> = []
        func next() -> SharedItem? {
            shareInbox.all().first { !tried.contains($0.id) && (isOnline || !$0.kind.readsPage) }
        }
        guard next() != nil else { return }
        savingLinks += 1
        defer { savingLinks -= 1 }
        var failure: String?
        // More may come in while a page is being read, and while the Library is.
        repeat {
            while let item = next() {
                tried.insert(item.id)
                do {
                    try await save(item)
                    try shareInbox.remove(item.id)
                } catch {
                    failure = Self.describe(error)
                }
                readWaitingItems()
            }
            await readLibrary()
        } while next() != nil
        if let failure { savedProblem = failure }
    }

    private func save(_ item: SharedItem) async throws {
        switch item.kind {
        case .link: _ = try await savedKeeper.saveLink(item.url, note: item.note)
        case .quote: _ = try await savedKeeper.saveQuote(item.text, of: item.url, note: item.note)
        case .note:
            _ = try await noteKeeper.createNote(title: NoteRow.title(of: item.text), body: item.markdown, tags: [])
        case .scratchpad:
            // An earlier run of the app may have left a draft of it.
            await saveLeftDrafts()
            let pad = try await openNote(NoteSession.scratchpad)
            let reason = await pad.append(item.markdown)
            await closeNote(pad)
            if let reason { throw OmasivError(code: "scratchpad", message: reason) }
        }
    }

    /// Saves several pages, one after another. They go through the inbox, so that one that can't be saved now waits in the Library
    /// (ADR 0258).
    /// - Returns: how many still wait.
    func saveToLibrary(_ pages: [SharedContent]) async throws -> Int {
        guard let shareInbox else {
            throw OmasivError(code: "library", message: "This build can't save several pages.")
        }
        // One after the other in time too, as the inbox takes the oldest first.
        let start = Date()
        let items = pages.enumerated().compactMap { index, page in
            SharedItem(.link, of: page, shared: start.addingTimeInterval(Double(index) / 1000))
        }
        for item in items { try shareInbox.add(item) }
        await takeSharedItems()
        let left = Set(shareInbox.all().map(\.id))
        return items.filter { left.contains($0.id) }.count
    }

    /// Whether several pages can be saved now.
    var canSaveSeveral: Bool { shareInbox != nil && repositories[.library]?.isSet == true }

    /// Drops an item that waits.
    func dropSharedItem(_ id: UUID) {
        do {
            try shareInbox?.remove(id)
        } catch {
            savedProblem = Self.describe(error)
        }
        readWaitingItems()
    }
}

extension SharedItem {
    /// The user's words, the passage, and a link to the page it is from.
    var markdown: String {
        var parts = [note, text].filter { !$0.isEmpty }
        if !url.isEmpty {
            let name = title.isEmpty ? URL(string: url)?.host() ?? url : title
            let label = name.replacing(/[\[\]\\]/) { "\\" + $0.output }
            let target = url.replacing("(", with: "%28").replacing(")", with: "%29")
            parts.append("[\(label)](\(target))")
        }
        return parts.joined(separator: "\n\n")
    }
}
