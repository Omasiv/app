import Foundation
import Network
import OmasivInbox
import OmasivKit

/// The links that other apps share with this one (ADR 0139).
extension AppModel {
    /// Whether the system has a network now.
    public nonisolated static func hasNetwork() async -> Bool {
        for await path in NWPathMonitor() { return path.status == .satisfied }
        return true
    }

    private func readWaitingLinks() { waitingLinks = linkInbox.map { $0.all().reversed() } ?? [] }

    /// Saves the links that wait. Each stays in the inbox until it is in the Library, so a failure or a quit loses nothing.
    func takeSharedLinks() async {
        guard let linkInbox, !isTakingLinks else { return }
        isTakingLinks = true
        defer { isTakingLinks = false }
        readWaitingLinks()
        guard !waitingLinks.isEmpty else { return }
        await readRepository(.library)
        // Without a network the save would keep no title and no copy.
        guard repositories[.library]?.isSet == true, await isOnline() else { return }
        savingLinks += 1
        defer { savingLinks -= 1 }
        var tried: Set<UUID> = []
        var failure: String?
        // More may come in while a page is being read.
        while let link = linkInbox.all().first(where: { !tried.contains($0.id) }) {
            tried.insert(link.id)
            do {
                _ = try await savedKeeper.saveLink(link.url, note: link.note)
                try linkInbox.remove(link.id)
            } catch {
                failure = Self.describe(error)
            }
            readWaitingLinks()
        }
        await readLibrary()
        if let failure { savedProblem = failure }
    }

    /// Drops a link that waits.
    func dropSharedLink(_ id: UUID) {
        do {
            try linkInbox?.remove(id)
        } catch {
            savedProblem = Self.describe(error)
        }
        readWaitingLinks()
    }
}
