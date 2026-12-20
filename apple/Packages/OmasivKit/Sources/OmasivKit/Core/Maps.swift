import Foundation
import OmasivCore

/// Keeps the Library's maps on this device (ADR 0141). A write that names a revision is refused with "stale" when the map has
/// changed since.
public protocol MapKeeper: Sendable {
    /// The maps, newest first, and the folders among them that are not maps.
    func maps() async throws -> MapList
    /// A map as it is drawn. Every item has a place (ADR 0142).
    func map(_ id: String) async throws -> MapView
    func createMap(_ new: MapNew) async throws -> MapView
    func deleteMap(_ id: String, revision: String) async throws
    /// Saves the positions that are given. The others stay as they are.
    func saveMapLayout(_ id: String, revision: String, layout: MapLayout) async throws -> MapView
    /// Finds the map's items and lines again. Nothing is written when nothing changed.
    func refreshMap(_ id: String) async throws -> MapView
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

    public nonisolated func createMap(_ new: MapNew) async throws -> MapView {
        let dir = repositoriesDir
        let json = String(decoding: try JSONEncoder().encode(new), as: UTF8.self)
        return try await Self.mapCall { try CoreReply.value(MapView.self, from: BridgeMapCreate(dir, json)) }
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

    public nonisolated func refreshMap(_ id: String) async throws -> MapView {
        let dir = repositoriesDir
        return try await Self.mapCall { try CoreReply.value(MapView.self, from: BridgeMapRefresh(dir, id)) }
    }

    private nonisolated static func mapCall<T: Sendable>(_ call: @escaping @Sendable () throws -> T) async throws -> T {
        try await Task.detached { try call() }.value
    }
}
