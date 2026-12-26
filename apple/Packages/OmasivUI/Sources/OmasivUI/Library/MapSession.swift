import CoreGraphics
import Foundation
import Observation
import OmasivKit
import SwiftUI

/// A map that is open. Its calls to the core run one after another, so that each one has the revision the last one made
/// (ADR 0142).
@MainActor
@Observable
final class MapSession {
    let id: String
    private(set) var title = ""
    /// Nil until the map has been read.
    private(set) var picture: MapPicture?
    private(set) var problem: String?
    private(set) var isGone = false
    private(set) var isRefreshing = false
    /// Items that were dragged and are not saved yet.
    private(set) var moved: [String: CGPoint] = [:]

    @ObservationIgnored private var view: MapView?
    @ObservationIgnored private var last: Task<Void, Never>?
    @ObservationIgnored private let keeper: any MapKeeper

    init(_ id: String, keeper: any MapKeeper) {
        self.id = id
        self.keeper = keeper
    }

    /// What the map is drawn from. Nil until it has been read.
    var scope: MapScope? { view?.scope }

    func place(_ key: String) -> CGPoint? { moved[key] ?? picture?.nodes[key]?.place }

    /// Shows the map as it is, then finds its items and lines again.
    /// - Parameter sites: every site in the app. The map reads the ones in its scope.
    /// - Returns: whether the map changed.
    func refresh(sites: [Site] = []) async -> Bool {
        await inTurn {
            self.isRefreshing = true
            defer { self.isRefreshing = false }
            do {
                if self.view == nil { self.show(try await self.keeper.map(self.id)) }
                let before = self.view?.revision
                self.show(try await self.keeper.refreshMap(self.id, sites: Self.sites(sites, in: self.view?.scope)))
                self.problem = nil
                return self.view?.revision != before
            } catch {
                self.fail(error)
                return false
            }
        }
    }

    /// Reads the map as it is, without finding its items again.
    func open() async throws {
        var failure: (any Error)?
        _ = await inTurn {
            do { self.show(try await self.keeper.map(self.id)) } catch { failure = error }
            return false
        }
        if let failure { throw failure }
    }

    /// Shows an item somewhere else. `saveMoves` saves it.
    func move(_ key: String, to point: CGPoint) {
        if picture?.nodes[key] != nil { moved[key] = point }
    }

    /// - Returns: whether the map changed.
    func saveMoves() async -> Bool {
        await inTurn {
            // The call before this one may have saved it already.
            guard !self.moved.isEmpty else { return false }
            let batch = self.moved
            defer { for (key, point) in batch where self.moved[key] == point { self.moved[key] = nil } }
            do {
                do {
                    try await self.save(batch)
                } catch let error as OmasivError where error.code == "stale" {
                    // A sync or another window changed the map. A position does not depend on what else is on it.
                    self.show(try await self.keeper.map(self.id))
                    try await self.save(batch)
                }
                self.problem = nil
                return true
            } catch {
                self.fail(error)
                return false
            }
        }
    }

    /// The items without a saved position are saved where they show. They are placed around the ones that have one, so
    /// otherwise the whole map would be arranged again after the first drag.
    private func save(_ batch: [String: CGPoint]) async throws {
        guard let view else { return }
        var positions: [MapPosition] = []
        for node in view.graph.nodes {
            if let point = batch[node.key] {
                positions.append(MapPosition(key: node.key, x: point.x.rounded(), y: point.y.rounded()))
            } else if !node.hasPosition {
                positions.append(MapPosition(key: node.key, x: node.x, y: node.y))
            }
        }
        guard !positions.isEmpty else { return }
        show(
            try await keeper.saveMapLayout(
                id, revision: view.revision, layout: MapLayout(positions: positions, view: view.graph.view)))
    }

    /// Changes what the map is drawn from, in turn with the other calls. A failure is for the form that asked.
    func setScope(_ scope: MapScope, sites: [Site]) async throws {
        var failure: (any Error)?
        _ = await inTurn {
            guard let view = self.view else { return false }
            do {
                self.show(
                    try await self.keeper.updateMapScope(
                        self.id, revision: view.revision, scope: scope, sites: Self.sites(sites, in: scope)))
                self.problem = nil
                return true
            } catch {
                failure = error
                return false
            }
        }
        if let failure { throw failure }
    }

    /// Makes the user's own changes, in turn with the other calls. The items without a saved position are saved where they show,
    /// because a new line would otherwise arrange them again.
    /// - Parameter change: what to do on the map as it is now. Nothing is saved when there is nothing to do.
    /// - Returns: whether the map changed.
    func edit(_ change: @escaping @MainActor (MapPicture) -> [MapOp]) async throws -> Bool {
        func apply() async throws -> Bool {
            guard let view, let picture else { return false }
            let ops = change(picture)
            guard !ops.isEmpty else { return false }
            let places = view.graph.nodes.filter { !$0.hasPosition }
                .map { MapOp.place($0.key, at: CGPoint(x: $0.x, y: $0.y)) }
            show(try await keeper.editMap(id, revision: view.revision, ops: places + ops))
            return true
        }
        var failure: (any Error)?
        let isChanged = await inTurn {
            do {
                let isChanged: Bool
                do {
                    isChanged = try await apply()
                } catch let error as OmasivError where error.code == "stale" {
                    self.show(try await self.keeper.map(self.id))
                    isChanged = try await apply()
                }
                self.problem = nil
                return isChanged
            } catch {
                failure = error
                return false
            }
        }
        if let failure { throw failure }
        return isChanged
    }

    /// The map as it is after the calls before this one, so that a drag that is being saved is on it.
    func export(_ kind: MapExportKind, scheme: ColorScheme) async throws -> ExportFile {
        await last?.value
        let data: Data
        switch kind {
        case .picture:
            guard let picture, let png = await MapPhoto.png(picture, scheme: scheme, place: place) else {
                throw OmasivError(code: "export", message: "The picture could not be made.")
            }
            data = png
        case .svg: data = Data(try await keeper.renderMap(id).svg.utf8)
        case .mermaid: data = Data(try await keeper.renderMap(id).mermaid.utf8)
        }
        return ExportFile(name: kind.fileName(title), type: kind.type, data: data)
    }

    static func sites(_ sites: [Site], in scope: MapScope?) -> [Site] {
        let wanted = Set(scope?.sites.map(\.site) ?? [])
        return sites.filter { wanted.contains($0.id.uuidString) }
    }

    private func show(_ new: MapView) {
        guard new != view else { return }
        view = new
        title = new.title
        picture = MapPicture(new)
    }

    /// Shows a failure on the map's page.
    func fail(_ error: any Error) {
        if (error as? OmasivError)?.code == "notFound" { isGone = true } else { problem = AppModel.describe(error) }
    }

    private func inTurn(_ work: @escaping @MainActor () async -> Bool) async -> Bool {
        let before = last
        let task = Task {
            await before?.value
            return await work()
        }
        last = Task { _ = await task.value }
        return await task.value
    }
}
