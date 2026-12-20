import Foundation
import OmasivCore

/// Keeps the Library's maps on this device (ADR 0141). A write that names a revision is refused with "stale" when the map has
/// changed since.
public protocol MapKeeper: Sendable {
    /// The maps, newest first, and the folders among them that are not maps.
    func maps() async throws -> MapList
    /// A map as it is drawn. Every item has a place (ADR 0142).
    func map(_ id: String) async throws -> MapView
    /// - Parameter sites: the sites of its scope (ADR 0143).
    func createMap(_ new: MapNew, sites: [Site]) async throws -> MapView
    func deleteMap(_ id: String, revision: String) async throws
    /// Saves the positions that are given. The others stay as they are.
    func saveMapLayout(_ id: String, revision: String, layout: MapLayout) async throws -> MapView
    /// Finds the map's items and lines again. Nothing is written when nothing changed, or when one of its sites cannot be read.
    func refreshMap(_ id: String, sites: [Site]) async throws -> MapView
    /// Changes what the map is drawn from.
    func updateMapScope(_ id: String, revision: String, scope: MapScope, sites: [Site]) async throws -> MapView
    /// Applies the user's own changes in one commit, all or none (ADR 0145).
    func editMap(_ id: String, revision: String, ops: [MapOp]) async throws -> MapView
    /// The map as an SVG and as a Mermaid diagram. Nothing is written.
    func renderMap(_ id: String) async throws -> MapRenders
}

extension SiteClient: MapKeeper {
    public nonisolated func maps() async throws -> MapList {
        let dir = repositoriesDir
        return try await Self.mapCall { try CoreReply.value(MapList.self, from: BridgeMapsList(dir)) }
    }

    public nonisolated func map(_ id: String) async throws -> MapView {
        let dir = repositoriesDir
        return try await Self.mapCall { try CoreReply.value(MapView.self, from: BridgeMapGet(dir, id)) }
    }

    public nonisolated func createMap(_ new: MapNew, sites: [Site]) async throws -> MapView {
        let dir = repositoriesDir
        let known = try await mapSites(sites)
        let json = String(decoding: try JSONEncoder().encode(new), as: UTF8.self)
        return try await Self.mapCall { try CoreReply.value(MapView.self, from: BridgeMapCreate(dir, json, known)) }
    }

    public nonisolated func deleteMap(_ id: String, revision: String) async throws {
        let dir = repositoriesDir
        try await Self.mapCall { try CoreReply.empty(BridgeMapDelete(dir, id, revision)) }
    }

    public nonisolated func saveMapLayout(_ id: String, revision: String, layout: MapLayout) async throws -> MapView {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(layout), as: UTF8.self)
        return try await Self.mapCall {
            try CoreReply.value(MapView.self, from: BridgeMapSaveLayout(dir, id, revision, json))
        }
    }

    public nonisolated func refreshMap(_ id: String, sites: [Site]) async throws -> MapView {
        let dir = repositoriesDir
        let known = try await mapSites(sites)
        return try await Self.mapCall { try CoreReply.value(MapView.self, from: BridgeMapRefresh(dir, id, known)) }
    }

    public nonisolated func updateMapScope(
        _ id: String, revision: String, scope: MapScope, sites: [Site]
    ) async throws -> MapView {
        let dir = repositoriesDir
        let known = try await mapSites(sites)
        let json = String(decoding: try JSONEncoder().encode(scope), as: UTF8.self)
        return try await Self.mapCall {
            try CoreReply.value(MapView.self, from: BridgeMapUpdateScope(dir, id, revision, json, known))
        }
    }

    public nonisolated func editMap(_ id: String, revision: String, ops: [MapOp]) async throws -> MapView {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(ops), as: UTF8.self)
        return try await Self.mapCall {
            try CoreReply.value(MapView.self, from: BridgeMapEdit(dir, id, revision, json))
        }
    }

    public nonisolated func renderMap(_ id: String) async throws -> MapRenders {
        let dir = repositoriesDir
        return try await Self.mapCall { try CoreReply.value(MapRenders.self, from: BridgeMapRender(dir, id)) }
    }

    /// The sites as the core reads them. One whose sign-in does not work now can still be read from what is on this device.
    private nonisolated func mapSites(_ sites: [Site]) async throws -> String {
        var known: [MapSite] = []
        for site in sites {
            let (username, token) = (try? await auth(for: site)) ?? ("", "")
            known.append(
                MapSite(
                    id: site.id.uuidString, name: site.name, dir: folder(for: site).path, branch: site.branch,
                    prefix: site.prefix, username: username, token: token))
        }
        return String(decoding: try JSONEncoder().encode(known), as: UTF8.self)
    }

    private nonisolated static func mapCall<T: Sendable>(_ call: @escaping @Sendable () throws -> T) async throws -> T {
        try await Task.detached { try call() }.value
    }
}
