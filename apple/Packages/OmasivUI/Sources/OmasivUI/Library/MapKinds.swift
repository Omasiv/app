import OmasivKit
import OmasivSync
import SwiftUI

/// The lines of a map as its sheet lists them (ADR 0252).
enum MapLineGroup: String, CaseIterable, Identifiable {
    case link, relation, tag, drawn

    var id: Self { self }
    var title: String {
        switch self {
        case .link: "Links"
        case .relation: "Post fields"
        case .tag: "Tags"
        case .drawn: "Drawn by you"
        }
    }
}

extension MapLine {
    var group: MapLineGroup {
        if isManual { return .drawn }
        return MapLineGroup(rawValue: kind) ?? .link
    }
}

extension MapItemKind {
    /// Several of them.
    var plural: String {
        switch self {
        case .note: "Notes"
        case .saved: "Saved links"
        case .url: "Web addresses"
        case .tag: "Tags"
        case .plan: "Ideas"
        case .entry: "Posts"
        case .reader: "Articles"
        }
    }
}

extension MapFilter {
    func shows(_ kind: MapItemKind) -> Bool { !hiddenItems.contains(kind.rawValue) }
    func shows(_ group: MapLineGroup) -> Bool { !hiddenLines.contains(group.rawValue) }

    mutating func show(_ kind: MapItemKind, _ on: Bool) {
        if on { hiddenItems.remove(kind.rawValue) } else { hiddenItems.insert(kind.rawValue) }
    }
    mutating func show(_ group: MapLineGroup, _ on: Bool) {
        if on { hiddenLines.remove(group.rawValue) } else { hiddenLines.insert(group.rawValue) }
    }

    /// Shows an item that was asked for: its kind, and items without lines when it is one.
    mutating func reveal(_ key: String, in picture: MapPicture) {
        guard let item = picture.nodes[key] else { return }
        show(item.kind, true)
        if picture.showing(self).nodes[key] == nil { hidesAlone = false }
    }
}

/// What is on a map, counted.
struct MapCounts: Equatable {
    struct Hub: Equatable, Identifiable {
        let item: MapItem
        let lines: Int
        var id: String { item.id }
    }

    /// Only the kinds the map has.
    let kinds: [(kind: MapItemKind, count: Int)]
    let groups: [(group: MapLineGroup, count: Int)]
    /// Items without a line.
    let alone: Int
    /// The most connected ones first.
    let hubs: [Hub]
    let missing: [MapItem]

    static let mostHubs = 5

    init(_ picture: MapPicture) {
        let items = Dictionary(grouping: picture.nodes.values, by: \.kind)
        kinds = [MapItemKind.entry, .note, .saved, .url, .reader, .tag, .plan].compactMap { kind in
            items[kind].map { (kind, $0.count) }
        }
        let lines = Dictionary(grouping: picture.lines, by: \.group)
        groups = MapLineGroup.allCases.compactMap { group in lines[group].map { (group, $0.count) } }
        func count(_ key: String) -> Int { picture.connections[key]?.reduce(0) { $0 + $1.lines.count } ?? 0 }
        alone = picture.nodes.keys.count { count($0) == 0 }
        hubs = picture.nodes.values.map { Hub(item: $0, lines: count($0.id)) }.filter { $0.lines > 0 }
            .sorted { ($1.lines, $0.item.title, $0.id) < ($0.lines, $1.item.title, $1.id) }
            .prefix(Self.mostHubs).map { $0 }
        missing = picture.order.compactMap { picture.nodes[$0] }.filter(\.isMissing)
    }

    static func == (a: Self, b: Self) -> Bool {
        a.alone == b.alone && a.hubs == b.hubs && a.missing == b.missing
            && a.kinds.elementsEqual(b.kinds, by: ==) && a.groups.elementsEqual(b.groups, by: ==)
    }
}

/// What the shapes on a map mean, how many there are, and which show (ADR 0252).
struct MapKindsSheet: View {
    let model: AppModel
    let session: MapSession
    /// Shows an item on the map. The sheet closes.
    let onSelect: (String) -> Void
    @Environment(\.dismiss) private var dismiss

    private var filter: MapFilter { model.mapFilter(session.id) }

    var body: some View {
        Form {
            if let picture = session.picture {
                let counts = MapCounts(picture)
                Group {
                    Section("Items") {
                        ForEach(counts.kinds, id: \.kind) { row in
                            Toggle(isOn: isOn { $0.shows(row.kind) } set: { $0.show(row.kind, $1) }) {
                                MapLegendLabel(title: row.kind.plural, count: row.count) { MapSwatch(kind: row.kind) }
                            }
                        }
                        if counts.alone > 0 {
                            Toggle(isOn: isOn { !$0.hidesAlone } set: { $0.hidesAlone = !$1 }) {
                                MapLegendLabel(title: "Items with no lines", count: counts.alone) { Color.clear }
                            }
                        }
                    }
                    if !counts.groups.isEmpty {
                        Section("Lines") {
                            ForEach(counts.groups, id: \.group) { row in
                                Toggle(isOn: isOn { $0.shows(row.group) } set: { $0.show(row.group, $1) }) {
                                    MapLegendLabel(title: row.group.title, count: row.count) {
                                        MapLineSwatch(isDrawn: row.group == .drawn)
                                    }
                                }
                            }
                        }
                    }
                    if !counts.hubs.isEmpty {
                        Section("Most connected") {
                            ForEach(counts.hubs) { hub in
                                row(hub.item, detail: hub.lines == 1 ? "1 line" : "\(hub.lines) lines")
                            }
                        }
                    }
                    if !counts.missing.isEmpty {
                        Section("Deleted") {
                            ForEach(counts.missing) { row($0, detail: $0.kind.title) }
                        }
                    }
                    Section {
                        Button("Show everything") { model.setMapFilter(MapFilter(), of: session.id) }
                            .pillStyle()
                            .disabled(filter.isEmpty)
                    } footer: {
                        Text("What you hide is hidden on this device only. Exports have everything.")
                            .foregroundStyle(Palette.muted)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 480)
        #endif
        .formSheet(title: "Kinds and counts", closeTitle: "Done")
    }

    private func isOn(_ get: @escaping (MapFilter) -> Bool, set: @escaping (inout MapFilter, Bool) -> Void)
        -> Binding<Bool>
    {
        Binding(
            get: { get(filter) },
            set: { on in
                var new = filter
                set(&new, on)
                model.setMapFilter(new, of: session.id)
            })
    }

    private func row(_ item: MapItem, detail: String) -> some View {
        Button {
            onSelect(item.id)
            dismiss()
        } label: {
            HStack(spacing: 10) {
                MapSwatch(kind: item.kind, isMissing: item.isMissing)
                PickerRow(title: item.title, detail: detail)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityHint("Shows it on the map")
    }
}

/// A shape or a line as the map draws it, what it is, and how many.
private struct MapLegendLabel<Sample: View>: View {
    let title: String
    let count: Int
    @ViewBuilder let sample: () -> Sample

    var body: some View {
        HStack(spacing: 10) {
            sample().frame(width: MapSwatch.side, height: MapSwatch.side)
            Text(title).foregroundStyle(Palette.text)
            Text("\(count)").foregroundStyle(Palette.muted).monospacedDigit()
        }
        .accessibilityElement(children: .combine)
    }
}

private struct MapSwatch: View {
    static let side: CGFloat = 22
    let kind: MapItemKind
    var isMissing = false

    var body: some View {
        Canvas { context, size in
            MapPainter.draw(
                kind, isMissing: isMissing, at: CGPoint(x: size.width / 2, y: size.height / 2), radius: 8, in: context)
        }
        .frame(width: Self.side, height: Self.side)
        .accessibilityHidden(true)
    }
}

private struct MapLineSwatch: View {
    let isDrawn: Bool

    var body: some View {
        Rectangle()
            .fill(Palette.muted.opacity(isDrawn ? MapPainter.drawnLine.opacity : MapPainter.foundLine.opacity))
            .frame(height: isDrawn ? MapPainter.drawnLine.width : MapPainter.foundLine.width)
            .accessibilityHidden(true)
    }
}
