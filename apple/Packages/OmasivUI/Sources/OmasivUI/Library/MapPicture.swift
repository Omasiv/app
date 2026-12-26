import CoreGraphics
import Foundation
import OmasivKit
import OmasivSync

/// What an item on a map is.
enum MapItemKind: String, CaseIterable {
    case note, saved, url, tag, plan, entry, reader

    var title: String {
        switch self {
        case .note: "Note"
        case .saved: "Saved link"
        case .url: "Web address"
        case .tag: "Tag"
        case .plan: "Idea"
        case .entry: "Post"
        case .reader: "Article"
        }
    }
}

/// An item on a map, ready to draw.
struct MapItem: Equatable, Identifiable {
    let id: String
    let kind: MapItemKind
    let title: String
    let place: CGPoint
    /// The note or link behind it was deleted.
    let isMissing: Bool
    /// The site that a post is in.
    let siteID: String?
    /// What Open opens. Nil for a tag and for something that is gone.
    let target: Target?
    /// The user put it on the map.
    let isManual: Bool
    /// The user's words about an idea.
    let note: String
    let address: String
    let color: String

    /// The user put it there, what it was is gone, and there can be another of its kind.
    var canRelink: Bool { isManual && isMissing && [.note, .saved, .entry].contains(kind) }

    enum Target: Equatable {
        case place(LibraryPlace)
        case web(URL)
    }
}

/// A line between two items.
struct MapLine: Equatable, Hashable, Identifiable {
    let from: String
    let to: String
    let kind: String
    let reason: String
    /// The user's own words for it.
    let label: String
    /// The user drew it.
    let isManual: Bool
    /// It has a label, and what it was found by is gone.
    let isVanished: Bool

    var id: String { "\(from)|\(to)|\(kind)" }
    var edge: MapEdge { MapEdge(from: from, to: to, kind: kind, reason: reason, label: label) }

    /// Why there is a line, seen from one of its ends. The user's own words come first.
    func why(from key: String) -> String {
        let isFrom = key == from
        let base: String
        if !label.isEmpty {
            base = label
        } else {
            switch kind {
            case "link", "note-link", "relation": base = isFrom ? "Links to it" : "Links here"
            case "tag": base = isFrom ? "Has this tag" : "Tagged with this"
            case "manual": base = reason.isEmpty ? "Connected by hand" : reason
            default: base = reason
            }
        }
        return isVanished ? base + " (no longer in the text)" : base
    }
}

/// A line as one of its items sees it.
struct MapConnection: Equatable, Identifiable {
    /// The item at the other end.
    let id: String
    let title: String
    /// Why they are connected. One for each line between the two.
    var reasons: [String]
    var lines: [MapLine]

    /// The same connection by some of its lines.
    fileprivate func with(_ kept: [MapLine]) -> MapConnection {
        guard kept.count < lines.count else { return self }
        var reasons: [String] = []
        for line in kept {
            let why = line.why(from: line.from == id ? line.to : line.from)
            if !reasons.contains(why) { reasons.append(why) }
        }
        return MapConnection(id: id, title: title, reasons: reasons, lines: kept)
    }
}

/// A map's items, its lines, and who is connected to whom.
struct MapPicture: Equatable {
    let nodes: [String: MapItem]
    /// The items with the most connections first. Their names are drawn first too.
    let order: [String]
    let lines: [MapLine]
    /// Lines that the user took off the map.
    let hidden: [MapLine]
    let connections: [String: [MapConnection]]
    /// What the user should know about the whole map.
    let notices: [String]

    init(_ view: MapView) {
        let graph = view.graph
        var nodes: [String: MapItem] = [:]
        for node in graph.nodes { nodes[node.key] = MapItem(node) }
        var lines: [MapLine] = []
        var found: [String: [MapConnection]] = [:]
        func connect(_ from: String, _ to: String, _ line: MapLine) {
            guard let other = nodes[to] else { return }
            let reason = line.why(from: from)
            if let index = found[from]?.firstIndex(where: { $0.id == to }) {
                if found[from]?[index].reasons.contains(reason) == false { found[from]?[index].reasons.append(reason) }
                found[from]?[index].lines.append(line)
            } else {
                found[from, default: []].append(
                    MapConnection(id: to, title: other.title, reasons: [reason], lines: [line]))
            }
        }
        for edge in graph.edges where nodes[edge.from] != nil && nodes[edge.to] != nil {
            let line = MapLine(
                from: edge.from, to: edge.to, kind: edge.kind, reason: edge.reason, label: edge.label,
                isManual: edge.manual, isVanished: edge.vanished)
            lines.append(line)
            connect(edge.from, edge.to, line)
            connect(edge.to, edge.from, line)
        }
        for key in found.keys {
            found[key]?.sort { $0.title.localizedStandardCompare($1.title) == .orderedAscending }
        }
        self.nodes = nodes
        self.lines = lines
        hidden = graph.excluded.filter { nodes[$0.from] != nil && nodes[$0.to] != nil }.map {
            MapLine(
                from: $0.from, to: $0.to, kind: $0.kind, reason: $0.reason, label: $0.label, isManual: false,
                isVanished: false)
        }
        connections = found
        order = nodes.values.sorted {
            let (a, b) = (found[$0.id]?.count ?? 0, found[$1.id]?.count ?? 0)
            return a == b ? $0.id < $1.id : a > b
        }.map(\.id)
        notices =
            (graph.truncated ? ["This map has room for \(graph.nodes.count) items. The others are left out."] : [])
            + view.diagnostics
    }

    private init(
        nodes: [String: MapItem], order: [String], lines: [MapLine], hidden: [MapLine],
        connections: [String: [MapConnection]], notices: [String]
    ) {
        self.nodes = nodes
        self.order = order
        self.lines = lines
        self.hidden = hidden
        self.connections = connections
        self.notices = notices
    }

    /// The map without what the filter leaves out (ADR 0252). A line goes with either of its items. Items without a line are
    /// the ones with none left.
    func showing(_ filter: MapFilter) -> MapPicture {
        guard !filter.isEmpty else { return self }
        var kept = nodes.filter { filter.shows($0.value.kind) }
        let lines = lines.filter { filter.shows($0.group) && kept[$0.from] != nil && kept[$0.to] != nil }
        if filter.hidesAlone {
            let joined = Set(lines.flatMap { [$0.from, $0.to] })
            kept = kept.filter { joined.contains($0.key) }
        }
        let shown = connections.compactMapValues { all -> [MapConnection]? in
            let left = all.compactMap { connection -> MapConnection? in
                guard kept[connection.id] != nil else { return nil }
                let lines = connection.lines.filter { filter.shows($0.group) }
                return lines.isEmpty ? nil : connection.with(lines)
            }
            return left.isEmpty ? nil : left
        }.filter { kept[$0.key] != nil }
        return MapPicture(
            nodes: kept, order: order.filter { kept[$0] != nil }, lines: lines, hidden: hidden, connections: shown,
            notices: notices)
    }

    func isConnected(_ key: String, to other: String) -> Bool {
        connections[key]?.contains { $0.id == other } ?? false
    }

    /// What VoiceOver says for an item.
    func spoken(_ item: MapItem) -> String {
        let names = (connections[item.id] ?? []).map(\.title)
        let start = "\(item.title), \(item.kind.title.lowercased())"
        guard !names.isEmpty else { return start + ", no connections" }
        let rest = names.count - 3
        return start + ", connected to " + names.prefix(3).joined(separator: ", ")
            + (rest > 0 ? " and \(rest) more" : "")
    }
}

extension MapItem {
    fileprivate init(_ node: MapGraphNode) {
        let kind = MapItemKind(rawValue: node.type) ?? .entry
        let name = node.title.trimmed.isEmpty ? (kind == .note ? NoteRow.untitled : node.url) : node.title.trimmed
        id = node.key
        self.kind = kind
        title = kind == .tag ? "#" + name : kind == .url ? Self.short(name) : name
        place = CGPoint(x: node.x, y: node.y)
        isMissing = node.missing
        isManual = node.manual
        note = node.note.trimmed
        address = node.url
        color = node.color
        let key = node.key.split(separator: ":", maxSplits: 1).last.map(String.init) ?? ""
        siteID = kind == .entry ? key.split(separator: ":").first.map(String.init) : nil
        switch kind {
        case _ where node.missing: target = nil
        case .note: target = .place(.note(key))
        case .saved: target = .place(.link(key))
        case .entry:
            // The key is "entry:<site>:<path>"; the path may hold colons.
            let parts = node.key.split(separator: ":", maxSplits: 2).map(String.init)
            target = parts.count == 3 ? .place(.post(site: parts[1], path: parts[2], address: node.url)) : nil
        default: target = SavedRow.webURL(node.url).map { .web($0) }
        }
    }

    /// An address without what every address has.
    private static func short(_ address: String) -> String {
        String(address.replacing(/^https?:\/\/(www\.)?/, with: "").replacing(/\/$/, with: ""))
    }
}

/// Which part of a map shows, and how large.
struct MapCamera: Equatable {
    static let scales: ClosedRange<CGFloat> = 0.08...3

    var scale: CGFloat = 1
    /// Where the map's origin is on the screen.
    var origin = CGPoint.zero

    func screen(_ point: CGPoint) -> CGPoint {
        CGPoint(x: point.x * scale + origin.x, y: point.y * scale + origin.y)
    }

    func map(_ point: CGPoint) -> CGPoint {
        CGPoint(x: (point.x - origin.x) / scale, y: (point.y - origin.y) / scale)
    }

    mutating func pan(_ by: CGSize) {
        origin.x += by.width
        origin.y += by.height
    }

    /// Zooms and keeps what is at `point` where it is.
    mutating func zoom(_ by: CGFloat, around point: CGPoint) {
        guard by.isFinite, by > 0 else { return }
        let fixed = map(point)
        scale = min(max(scale * by, Self.scales.lowerBound), Self.scales.upperBound)
        origin = CGPoint(x: point.x - fixed.x * scale, y: point.y - fixed.y * scale)
    }

    /// Moves as little as it takes to have a point of the map inside `area`.
    mutating func reveal(_ point: CGPoint, in area: CGRect) {
        guard area.width > 0, area.height > 0 else { return }
        let at = screen(point)
        origin.x += min(max(at.x, area.minX), area.maxX) - at.x
        origin.y += min(max(at.y, area.minY), area.maxY) - at.y
    }

    /// Moves a point of the map to a place on the screen.
    mutating func center(_ point: CGPoint, at place: CGPoint) {
        origin = CGPoint(x: place.x - point.x * scale, y: place.y - point.y * scale)
    }

    /// The least box with every point in it.
    static func box(_ points: [CGPoint]) -> CGRect? {
        guard let first = points.first else { return nil }
        return points.reduce(CGRect(origin: first, size: .zero)) { $0.union(CGRect(origin: $1, size: .zero)) }
    }

    /// Shows every point. A few items are not made larger than they are drawn.
    /// - Parameter area: the part of the screen that nothing covers.
    static func fitting(_ points: [CGPoint], in area: CGRect, margin: CGFloat = 60) -> MapCamera {
        guard let box = box(points), area.width > 0, area.height > 0 else { return MapCamera() }
        let room = CGSize(width: max(area.width - 2 * margin, 40), height: max(area.height - 2 * margin, 40))
        let fit = min(room.width / max(box.width, 1), room.height / max(box.height, 1), 1)
        let scale = max(fit, scales.lowerBound)
        return MapCamera(
            scale: scale,
            origin: CGPoint(x: area.midX - box.midX * scale, y: area.midY - box.midY * scale))
    }
}

/// Where the items and their names go on the screen.
enum MapDrawing {
    /// The radius of an item, larger with more connections, and smaller when the map is far away.
    static func radius(connections: Int, scale: CGFloat) -> CGFloat {
        let full = min(8 + CGFloat(connections).squareRoot() * 2, 18)
        return max(full * min(max(scale, 0.35), 1.6), 3.5)
    }

    /// The item under a finger or the pointer: the nearest one that is near enough.
    /// - Parameter reach: how far from an item's edge a press still means it.
    static func item(
        at point: CGPoint, in items: some Sequence<(key: String, at: CGPoint, radius: CGFloat)>, reach: CGFloat
    ) -> String? {
        var best: (key: String, distance: CGFloat)?
        for item in items {
            let distance = hypot(item.at.x - point.x, item.at.y - point.y)
            guard distance <= item.radius + reach, distance < best?.distance ?? .infinity else { continue }
            best = (item.key, distance)
        }
        return best?.key
    }

    /// The dots behind a map. They are on the map, so they move and grow with it. Far away every second one fades out, so there
    /// are never too many.
    /// - Returns: the space between the dots on the screen, and how strong the ones between every second dot are.
    static func grid(scale: CGFloat) -> (step: CGFloat, strength: CGFloat) {
        guard scale.isFinite, scale > 0 else { return (24, 1) }
        var step = 32 * scale
        while step < 20 { step *= 2 }
        while step >= 40 { step /= 2 }
        return (step, min((step - 20) / 12, 1))
    }

    /// A name short enough to draw.
    static func label(_ title: String) -> String {
        title.count > 26 ? title.prefix(25).trimmingCharacters(in: .whitespaces) + "…" : title
    }
}

/// The names that are drawn. One that would cover another is left out, so they can be read at every size.
struct MapLabels {
    private var taken: [CGRect] = []

    /// Keeps names off something else that is drawn.
    mutating func block(_ rect: CGRect) { taken.append(rect) }

    func isFree(_ rect: CGRect) -> Bool { !taken.contains { $0.intersects(rect) } }

    mutating func take(_ rect: CGRect) -> Bool {
        guard isFree(rect) else { return false }
        taken.append(rect)
        return true
    }
}
