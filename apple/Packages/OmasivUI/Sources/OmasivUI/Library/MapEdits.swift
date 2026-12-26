import CoreGraphics
import Foundation
import OmasivKit

/// The user's changes to a map, as the core takes them (ADR 0145).
extension MapOp {
    private static let noNode = MapNodeRow(key: "", type: "", title: "", note: "", color: "", url: "")
    private static let noEdge = MapEdge(from: "", to: "", kind: "", reason: "", label: "")

    private static func op(
        _ name: String, node: MapNodeRow? = nil, edge: MapEdge? = nil, key: String = "", newKey: String = "",
        text: String = "",
        at place: CGPoint? = nil
    ) -> MapOp {
        MapOp(
            name: name, hasNode: node != nil, node: node ?? noNode, hasEdge: edge != nil, edge: edge ?? noEdge,
            key: key,
            newKey: newKey, text: text, hasPlace: place != nil, x: Double(place?.x.rounded() ?? 0),
            y: Double(place?.y.rounded() ?? 0))
    }

    static func place(_ key: String, at place: CGPoint) -> MapOp { op("placeNode", key: key, at: place) }
    static func add(_ node: MapNodeRow, at place: CGPoint?) -> MapOp { op("addNode", node: node, at: place) }
    static func update(_ node: MapNodeRow) -> MapOp { op("updateNode", node: node, key: node.key) }
    static func remove(_ key: String) -> MapOp { op("removeNode", key: key) }
    /// An idea becomes the post that was made from it.
    static func draft(_ idea: String, as post: String, title: String) -> MapOp {
        op("draftPlan", key: idea, newKey: post, text: title.trimmed)
    }
    /// The item stands for another note, link or post of its kind. Its lines and its place stay.
    static func relink(_ key: String, to newKey: String) -> MapOp { op("relinkNode", key: key, newKey: newKey) }
    static func connect(_ from: String, _ to: String) -> MapOp {
        op("addEdge", edge: MapEdge(from: from, to: to, kind: "manual", reason: "", label: ""))
    }
    static func label(_ line: MapLine, _ text: String) -> MapOp {
        op("annotateEdge", edge: line.edge, text: text.trimmed)
    }
    static func restore(_ line: MapLine) -> MapOp { op("restoreEdge", edge: line.edge) }
    /// A line the user drew goes. One that was found is hidden, because it would be found again. One that is not found any
    /// more shows only for its label.
    static func takeAway(_ line: MapLine) -> MapOp {
        op(line.isManual ? "removeEdge" : line.isVanished ? "dismissEdge" : "excludeEdge", edge: line.edge)
    }
}

/// Something the user puts on a map.
enum MapAddition: Hashable {
    case idea(title: String, note: String)
    case address(String)
    /// A note or a saved link, by its key on the map.
    case item(key: String, kind: MapItemKind, title: String, url: String)

    /// - Parameters:
    ///   - ideaKey: the key of the idea.
    ///   - color: an idea can have one from another app, and keeps it.
    func node(ideaKey: String, color: String = "") -> MapNodeRow {
        switch self {
        case .idea(let title, let note):
            MapNodeRow(key: ideaKey, type: "plan", title: title.trimmed, note: note.trimmed, color: color, url: "")
        case .address(let url):
            // The core gives it the key that the address has everywhere.
            MapNodeRow(key: "", type: "url", title: url, note: "", color: "", url: url)
        case .item(let key, let kind, let title, let url):
            MapNodeRow(key: key, type: kind.rawValue, title: title, note: "", color: "", url: url)
        }
    }

    static func newIdeaKey() -> String {
        "plan:" + UUID().uuidString.replacingOccurrences(of: "-", with: "").lowercased()
    }

    /// The address as it is kept. People leave out the start.
    static func address(from text: String) -> String? {
        let text = text.trimmed
        if let url = SavedRow.webURL(text) { return url.absoluteString }
        guard !text.contains("://"), text.contains("."), !text.contains(" ") else { return nil }
        return SavedRow.webURL("https://" + text)?.absoluteString
    }

    /// The notes and saved links that are not on the map and have the words.
    static func choices(notes: [Note], links: [SavedItemSummary], on picture: MapPicture?, words: String)
        -> [MapAddition]
    {
        matching(library(notes: notes, links: links).filter { picture?.nodes[$0.key] == nil }, words)
    }

    /// Its key on a map; empty for something that has none yet.
    var key: String { if case .item(let key, _, _, _) = self { key } else { "" } }

    static func library(notes: [Note], links: [SavedItemSummary]) -> [MapAddition] {
        notes.map {
                MapAddition.item(
                    key: "note:\($0.id)", kind: .note, title: $0.title.trimmed.isEmpty ? NoteRow.untitled : $0.title,
                    url: "")
            }
            + links.map {
                MapAddition.item(key: "saved:\($0.id)", kind: .saved, title: SavedRow($0).title, url: $0.url)
            }
    }

    /// What a deleted item can stand for now: its kind, and nothing that has its own item put there by the user. One that the
    /// map found is offered, and the two become one.
    static func relinks(for item: MapItem, _ all: [MapAddition], on picture: MapPicture) -> [MapAddition] {
        all.filter { choice in
            guard case .item(let key, let kind, _, _) = choice else { return false }
            return kind == item.kind && key != item.id && picture.nodes[key]?.isManual != true
        }
    }

    static func matching(_ all: [MapAddition], _ words: String) -> [MapAddition] {
        let words = words.trimmed
        return all.filter { choice in
            guard case .item(_, _, let title, let url) = choice else { return false }
            return words.isEmpty || title.localizedStandardContains(words) || url.localizedStandardContains(words)
        }
    }
}
