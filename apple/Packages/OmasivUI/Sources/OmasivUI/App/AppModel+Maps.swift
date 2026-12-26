import CoreGraphics
import Foundation
import OmasivKit
import OmasivSync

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
    func createMap(title: String, scope: MapScope) async throws -> String {
        let made = try await mapKeeper.createMap(
            MapNew(title: title.trimmed, purpose: "", scope: scope), sites: MapSession.sites(sites, in: scope))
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
        setMapFilter(MapFilter(), of: id)
        await mapsChanged()
    }

    func refresh(_ session: MapSession) async {
        if await session.refresh(sites: sites) { await mapsChanged() }
    }

    func setScope(_ scope: MapScope, of session: MapSession) async throws {
        try await session.setScope(scope, sites: sites)
        await mapsChanged()
    }

    func edit(_ session: MapSession, _ change: @escaping @MainActor (MapPicture) -> [MapOp]) async throws {
        if try await session.edit(change) { await mapsChanged() }
    }

    /// Puts something on a map.
    /// - Parameters:
    ///   - place: where on the map. Nil puts it near what it is connected to.
    ///   - origin: the item that a new idea is connected to.
    /// - Returns: the new item.
    func add(
        _ addition: MapAddition, to session: MapSession, at place: CGPoint? = nil, from origin: String? = nil
    ) async throws -> String? {
        let node = addition.node(ideaKey: MapAddition.newIdeaKey())
        try await edit(session) { picture in
            [.add(node, at: place)]
                + (origin.flatMap { picture.nodes[$0] }.map { [.connect($0.id, node.key)] } ?? [])
        }
        if !node.key.isEmpty { return node.key }
        return session.picture?.nodes.values.first { $0.isManual && $0.kind == .url && $0.address == node.url }?.id
    }

    /// What a deleted item can stand for now. A post's are read from its site, on this device.
    func relinks(for item: MapItem, on picture: MapPicture) async throws -> [MapAddition] {
        guard item.kind == .entry else {
            return MapAddition.relinks(
                for: item, MapAddition.library(notes: notes ?? [], links: savedItems ?? []), on: picture)
        }
        guard let site = sites.first(where: { $0.id.uuidString == item.siteID }) else {
            throw OmasivError(code: "notFound", message: "Its site is no longer on this device.")
        }
        var posts: [MapAddition] = []
        for collection in try await client.collections(site) {
            posts += try await client.entries(site, collection: collection.name).entries
                .filter { $0.pending != "delete" }
                .map {
                    .item(
                        key: MapItem.key(site: site.id, path: $0.ref.path), kind: .entry,
                        title: $0.title.trimmed.isEmpty ? $0.ref.path : $0.title, url: $0.ref.path)
                }
        }
        return MapAddition.relinks(for: item, posts, on: picture)
    }

    /// Has a deleted item stand for another one, and finds its title and lines.
    func relink(_ item: MapItem, to key: String, on session: MapSession) async throws {
        try await edit(session) { $0.nodes[item.id] == nil ? [] : [.relink(item.id, to: key)] }
        await refresh(session)
    }

    func saveMoves(_ session: MapSession) async {
        await Self.finishingInBackground {
            if await session.saveMoves() { await self.mapsChanged() }
        }
    }

    /// Reads what a change to a map changes: the list, and what waits for a sync.
    func mapsChanged() async {
        await readRepository(.library)
        await readMaps()
    }
}
