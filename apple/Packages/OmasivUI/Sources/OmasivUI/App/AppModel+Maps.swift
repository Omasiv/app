import CoreGraphics
import Foundation
import OmasivKit

/// The Library's maps (ADR 0141, 0142).
extension AppModel {
    func readMaps() async {
        guard repositories[.library]?.isSet == true else {
            maps = nil
            mapProblems = []
            return
        }
        do {
            let read = try await mapKeeper.maps()
            maps = read.maps
            mapProblems = read.diagnostics
        } catch {
            savedProblem = Self.describe(error)
        }
    }

    /// - Returns: the new map's id.
    func createMap(title: String, notes: Bool, links: Bool, tags: [String]) async throws -> String {
        let scope = MapScope(notes: notes, saved: links, tags: tags, seeds: [])
        let made = try await mapKeeper.createMap(MapNew(title: title.trimmed, purpose: "", scope: scope))
        await mapsChanged()
        return made.id
    }

    /// Deletes the map as it is now. The notes and the links on it stay.
    func deleteMap(_ id: String) async throws {
        do {
            let now = try await mapKeeper.map(id)
            try await mapKeeper.deleteMap(id, revision: now.revision)
        } catch {
            await mapsChanged()
            savedProblem = Self.describe(error)
            throw error
        }
        await mapsChanged()
    }

    func refresh(_ session: MapSession) async {
        if await session.refresh() { await mapsChanged() }
    }

    func saveMoves(_ session: MapSession) async {
        await Self.finishingInBackground {
            if await session.saveMoves() { await self.mapsChanged() }
        }
    }

    /// Reads what a change to a map changes: the list, and what waits for a sync.
    private func mapsChanged() async {
        await readRepository(.library)
        await readMaps()
    }
}
