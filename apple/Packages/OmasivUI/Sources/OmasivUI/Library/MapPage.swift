import OmasivKit
import OmasivSync
import SwiftUI

/// What opens over a map.
private enum MapPageForm: Identifiable {
    case scope
    /// - Parameter origin: the item that a new idea is connected to.
    case add(at: CGPoint?, origin: String?)
    case edit(MapItem)
    case label(MapLine)
    /// A post that starts from an idea.
    case start(MapItem)
    /// What a deleted item stands for now.
    case relink(MapItem)
    /// What the shapes mean, how many there are, and which show.
    case kinds

    var id: String {
        switch self {
        case .scope: "scope"
        case .add: "add"
        case .edit(let item): item.id
        case .label(let line): line.id
        case .start(let item): "start " + item.id
        case .relink(let item): "relink " + item.id
        case .kinds: "kinds"
        }
    }
}

/// A map from the Library, with the item that is chosen on it (ADR 0142, 0145).
struct MapPage: View {
    let model: AppModel
    let id: String
    /// The map goes on behind the bar and to the screen's edges, beside the list.
    let fillsEdges: Bool
    let onOpen: (LibraryPlace) -> Void
    let onClose: () -> Void

    @State private var session: MapSession
    @State private var selected: String?
    @State private var fits = 0
    @State private var cardHeight: CGFloat = 0
    @State private var headerHeight: CGFloat = 0
    @State private var deleting: MapToDelete?
    @State private var form: MapPageForm?
    /// The post to open once the sheet that asked for it has closed.
    @State private var starting: IdeaDraft?
    /// The item that the next press connects.
    @State private var connecting: String?
    @State private var removing: MapItem?
    @State private var exported: ExportFile?
    @State private var isExporting = false
    @Environment(\.colorScheme) private var scheme
    @Environment(\.openURL) private var openURL
    @Environment(\.layoutTarget) private var layoutTarget

    init(
        model: AppModel, id: String, fillsEdges: Bool, onOpen: @escaping (LibraryPlace) -> Void,
        onClose: @escaping () -> Void
    ) {
        self.fillsEdges = fillsEdges
        self.model = model
        self.id = id
        self.onOpen = onOpen
        self.onClose = onClose
        _session = State(initialValue: MapSession(id, keeper: model.mapKeeper))
    }

    private var filter: MapFilter { model.mapFilter(id) }
    /// Nil when a refresh took the chosen item away, or it is hidden.
    private var chosen: MapItem? {
        selected.flatMap { session.picture?.nodes[$0] }.flatMap { shown?.nodes[$0.id] }
    }
    /// The map without what is hidden.
    private var shown: MapPicture? { session.picture?.showing(filter) }
    private var origin: MapItem? { connecting.flatMap { session.picture?.nodes[$0] } }

    var body: some View {
        Group {
            if session.isGone {
                ContentUnavailableView("This map was deleted", systemImage: LibrarySection.maps.symbol)
            } else if let picture = session.picture {
                page(picture.showing(filter), of: picture.nodes.count)
            } else if let problem = session.problem {
                ContentUnavailableView(
                    "This map can't be shown", systemImage: LibrarySection.maps.symbol, description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .toolbar {
            ToolbarItemGroup(placement: .primaryAction) { tools }
        }
        .sheet(item: $form, onDismiss: openStarted) { form in
            switch form {
            case .scope: MapForm(model: model, session: session)
            case .add(let place, let origin):
                MapAddForm(model: model, session: session, place: place, origin: origin) { key in
                    connecting = nil
                    show(key)
                }
            case .edit(let item): MapIdeaForm(model: model, session: session, item: item)
            case .label(let line): MapLabelForm(model: model, session: session, line: line)
            case .start(let item):
                StartPostSheet(
                    model: model, mapID: id, idea: item, mapSites: session.scope?.sites.map(\.site) ?? []
                ) { starting = $0 }
            case .relink(let item): MapRelinkSheet(model: model, session: session, item: item) { show($0) }
            case .kinds: MapKindsSheet(model: model, session: session) { show($0) }
            }
        }
        .confirmationDialog(
            "Remove \u{201C}\(removing?.title ?? "")\u{201D}?",
            isPresented: Binding(get: { removing != nil }, set: { if !$0 { removing = nil } }),
            titleVisibility: .visible, presenting: removing
        ) { item in
            Button("Remove", role: .destructive) { edit { _ in [.remove(item.id)] } }
            Button("Cancel", role: .cancel) {}
        } message: { _ in
            Text("It is only on this map. The lines you drew to it go too.")
        }
        .confirmsDeletingMap($deleting, model: model) { _ in onClose() }
        .exportsFile($exported, onFailure: session.fail)
        .offers(.post, session.isRefreshing ? [:] : [.refresh: { Task { await model.refresh(session) } }])
        // Again when the Library changes, such as after a sync.
        .task(id: model.savedRevision) { await model.refresh(session) }
    }

    /// Chooses an item, and shows it if it is hidden.
    private func show(_ key: String?) {
        if let key, let picture = session.picture {
            var new = filter
            if picture.showing(new).nodes[key] == nil { new.reveal(key, in: picture) }
            model.setMapFilter(new, of: id)
        }
        selected = key
    }

    /// - Parameter all: how many items the map has, with the hidden ones.
    private func page(_ picture: MapPicture, of all: Int) -> some View {
        GeometryReader { proxy in
            ZStack(alignment: .topLeading) {
                if picture.nodes.isEmpty, all > 0 {
                    ContentUnavailableView {
                        Label("Everything is hidden", systemImage: LibrarySection.maps.symbol)
                    } actions: {
                        Button("Show everything") { model.setMapFilter(MapFilter(), of: id) }.pillStyle()
                    }
                } else if picture.nodes.isEmpty {
                    ContentUnavailableView(
                        "Nothing on this map yet", systemImage: LibrarySection.maps.symbol,
                        description: Text("Add an idea, or choose which notes, links and sites it shows.")
                    )
                } else {
                    MapCanvasView(
                        session: session, picture: picture,
                        selected: origin?.id ?? chosen?.id, isConnecting: origin != nil, fits: fits,
                        covered: covered(fillsEdges ? proxy.safeAreaInsets : EdgeInsets()),
                        minimapEdges: layoutTarget.hasWideBar && model.showsMinimap
                            ? (fillsEdges ? proxy.safeAreaInsets : EdgeInsets()) : nil,
                        onPress: press, onAdd: { form = .add(at: $0, origin: nil) }
                    ) {
                        Task { await model.saveMoves(session) }
                    }
                    .ignoresSafeArea(.container, edges: fillsEdges ? [.vertical, .trailing] : [])
                    .padding(.top, Self.isNameOverMap ? 0 : headerHeight)
                }
                VStack(alignment: .leading, spacing: 0) {
                    header(picture, of: all).background { heightReader { headerHeight = $0 } }
                    if let origin {
                        MapConnectBar(
                            title: origin.title, onNew: { form = .add(at: nil, origin: origin.id) },
                            onCancel: { connecting = nil })
                    }
                    Spacer(minLength: 0)
                    if origin == nil, let chosen {
                        MapItemCard(
                            item: chosen, site: model.sites.first { $0.id.uuidString == chosen.siteID }?.name,
                            connections: picture.connections[chosen.id] ?? [], canStart: !model.sites.isEmpty,
                            onSelect: { selected = $0 },
                            onOpen: open, onAct: act, onClose: { selected = nil }
                        )
                        .background { heightReader { cardHeight = $0 } }
                    }
                }
            }
        }
    }

    /// An item or a free place was pressed.
    private func press(_ key: String?, at place: CGPoint) {
        guard let origin else {
            selected = key
            return
        }
        guard let key else {
            form = .add(at: place, origin: origin.id)
            return
        }
        guard key != origin.id else { return }
        connecting = nil
        edit { picture in
            let isThere = picture.lines.contains { $0.isManual && Set([$0.from, $0.to]) == [origin.id, key] }
            return isThere ? [] : [.connect(origin.id, key)]
        }
    }

    private func openStarted() {
        guard let idea = starting else { return }
        starting = nil
        onOpen(.draft(idea))
    }

    private func act(_ action: MapItemAction, on item: MapItem) {
        switch action {
        case .connect: connecting = item.id
        case .edit: form = .edit(item)
        case .start: form = .start(item)
        case .relink: form = .relink(item)
        // An idea is nowhere else. Everything else can be added again.
        case .remove: if item.kind == .plan { removing = item } else { edit { _ in [.remove(item.id)] } }
        case .label(let line): form = .label(line)
        case .takeAway(let line): edit { _ in [.takeAway(line)] }
        }
    }

    private func edit(_ change: @escaping @MainActor (MapPicture) -> [MapOp]) {
        Task {
            do { try await model.edit(session, change) } catch { session.fail(error) }
        }
    }

    private var moreMenu: some View {
        Menu {
            Button("Refresh", systemImage: "arrow.clockwise") { Task { await model.refresh(session) } }
                .disabled(session.isRefreshing)
            Button("What it shows", systemImage: "slider.horizontal.3") { form = .scope }
                .disabled(session.picture == nil)
            Button("Kinds and counts", systemImage: "line.3.horizontal.decrease") { form = .kinds }
                .disabled(session.picture?.nodes.isEmpty != false)
            if layoutTarget.hasWideBar {
                Toggle(
                    "Small map in the corner", systemImage: "map",
                    isOn: Binding(get: { model.showsMinimap }, set: model.setMinimap))
            }
            Menu("Export", systemImage: "square.and.arrow.up") {
                ForEach(MapExportKind.allCases) { kind in
                    Button(kind.title, systemImage: kind.symbol) { export(kind) { exported = $0 } }
                }
                Divider()
                Button("Copy as Mermaid", systemImage: "doc.on.doc") {
                    export(.mermaid) { copyToPasteboard(String(decoding: $0.data, as: UTF8.self)) }
                }
            }
            .disabled(session.picture?.nodes.isEmpty != false)
            Divider()
            Button("Delete", systemImage: "trash", role: .destructive) {
                deleting = MapToDelete(id: id, title: session.title)
            }
            .disabled(session.picture == nil)
        } label: {
            Label("More actions", systemImage: "ellipsis")
        }
        .menuIndicator(.hidden)
        .disabled(session.isGone)
    }

    private func export(_ kind: MapExportKind, then use: @escaping @MainActor (ExportFile) -> Void) {
        guard !isExporting else { return }
        isExporting = true
        Task {
            defer { isExporting = false }
            do { use(try await session.export(kind, scheme: scheme)) } catch { session.fail(error) }
        }
    }

    /// The map's name over the map.
    private func header(_ picture: MapPicture, of all: Int) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(session.title)
                .font(.title2.weight(.bold))
                .foregroundStyle(Palette.text)
                .lineLimit(2)
                .accessibilityAddTraits(.isHeader)
            Text(MapRow.count(all, shown: picture.nodes.count)).font(.subheadline).foregroundStyle(Palette.muted)
            if let problem = session.problem { Text(problem).font(.subheadline).foregroundStyle(Palette.red) }
            ForEach(picture.notices, id: \.self) {
                Text($0).font(.subheadline).foregroundStyle(Palette.muted)
            }
        }
        .padding(.horizontal, Self.isNameOverMap ? 14 : 10)
        .padding(.vertical, Self.isNameOverMap ? 10 : 6)
        // Over the map it is a card, as the chosen item's is: the map's own words don't show through it.
        .background {
            if Self.isNameOverMap {
                RoundedRectangle(cornerRadius: 20).fill(Palette.sunk)
                    .strokeBorder(Palette.line)
            }
        }
        .padding(.horizontal, Self.isNameOverMap ? 12 : 10)
        .padding(.vertical, 6)
        .allowsHitTesting(false)
    }

    /// On the Mac the name has its own space above the map.
    private static var isNameOverMap: Bool {
        #if os(macOS)
            false
        #else
            true
        #endif
    }

    private func covered(_ safe: EdgeInsets) -> EdgeInsets {
        EdgeInsets(
            top: safe.top + (Self.isNameOverMap ? headerHeight : 0), leading: 0,
            bottom: safe.bottom + (chosen == nil || origin != nil ? 0 : cardHeight), trailing: safe.trailing)
    }

    private func heightReader(_ onChange: @escaping (CGFloat) -> Void) -> some View {
        GeometryReader { proxy in
            Color.clear.onChange(of: proxy.size.height, initial: true) { onChange($1) }
        }
    }

    @ViewBuilder
    private var tools: some View {
        // Not a plain plus: beside the list, that one makes a new map.
        Button {
            form = .add(at: nil, origin: nil)
        } label: {
            Label("Add to the map", systemImage: "plus.circle.dashed")
        }
        .help("Add an idea, a note or a link to this map")
        .disabled(session.picture == nil || session.isGone)
        Button {
            fits += 1
        } label: {
            Label("Show all", systemImage: "arrow.up.left.and.arrow.down.right")
        }
        .help("Show the whole map")
        .disabled(session.picture?.nodes.isEmpty != false)
        if isExporting {
            ProgressView().controlSize(.small).accessibilityLabel("Exporting the map")
        } else {
            moreMenu
        }
    }

    private func open(_ target: MapItem.Target) {
        switch target {
        case .place(let place): onOpen(place)
        case .web(let url): openURL(url)
        }
    }
}

/// What the user can do with an item and its lines.
private enum MapItemAction {
    case connect, edit, remove, start, relink
    case label(MapLine)
    case takeAway(MapLine)
}

/// Says that the next press connects, over the map.
private struct MapConnectBar: View {
    let title: String
    let onNew: () -> Void
    let onCancel: () -> Void
    @AccessibilityFocusState private var isFocused: Bool

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 12) {
                words.lineLimit(1)
                Spacer(minLength: 0)
                buttons
            }
            VStack(alignment: .leading, spacing: 10) {
                words
                buttons
            }
        }
        .padding(14)
        .frame(maxWidth: 480, alignment: .leading)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 20))
        .overlay { RoundedRectangle(cornerRadius: 20).strokeBorder(Palette.line) }
        .padding(.horizontal, 12)
        .onAppear { isFocused = true }
    }

    private var words: some View {
        Text("Connect \u{201C}\(MapDrawing.label(title))\u{201D} to…")
            .font(.headline)
            .foregroundStyle(Palette.text)
            .accessibilityHint("Choose an item on the map")
            .accessibilityFocused($isFocused)
    }

    private var buttons: some View {
        HStack(spacing: 8) {
            Button("New idea", action: onNew).pillStyle()
            Button("Cancel", action: onCancel).pillStyle().keyboardShortcut(.cancelAction)
        }
        // The words beside them get shorter instead.
        .fixedSize()
    }
}

/// The chosen item: what it is, what it is connected to and why.
private struct MapItemCard: View {
    let item: MapItem
    /// The name of the site a post is in.
    let site: String?
    let connections: [MapConnection]
    /// There is a site for a post to go to.
    let canStart: Bool
    let onSelect: (String) -> Void
    let onOpen: (MapItem.Target) -> Void
    let onAct: (MapItemAction, MapItem) -> Void
    let onClose: () -> Void
    @Environment(\.dynamicTypeSize) private var typeSize
    @AccessibilityFocusState private var isFocused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(item.title).font(.headline).foregroundStyle(Palette.text).lineLimit(3)
                    Text(details)
                        .font(.subheadline).foregroundStyle(Palette.muted)
                }
                .accessibilityElement(children: .combine)
                .accessibilityAddTraits(.isHeader)
                .accessibilityFocused($isFocused)
                Spacer(minLength: 0)
                Button(action: onClose) {
                    Image(systemName: "xmark.circle.fill")
                        .font(.title2)
                        .foregroundStyle(Palette.muted)
                        .frame(minWidth: 32, minHeight: 32)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .keyboardShortcut(.cancelAction)
                .accessibilityLabel("Close")
            }
            if !item.note.isEmpty { Text(item.note).foregroundStyle(Palette.text).lineLimit(4) }
            if connections.isEmpty {
                Text("No connections").font(.subheadline).foregroundStyle(Palette.muted)
            } else if connections.count <= 3, !typeSize.isAccessibilitySize {
                rows
            } else {
                ScrollView { rows }.frame(height: 170)
            }
            WrappingButtons { buttons }
        }
        .padding(16)
        .frame(maxWidth: 400, alignment: .leading)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 20))
        .overlay { RoundedRectangle(cornerRadius: 20).strokeBorder(Palette.line) }
        .padding(12)
        .onAppear { isFocused = true }
        .onChange(of: item.id) { isFocused = true }
    }

    @ViewBuilder
    private var buttons: some View {
        if let target = item.target { Button("Open") { onOpen(target) }.pillStyle() }
        if item.kind == .plan, canStart { Button("Start post") { onAct(.start, item) }.pillStyle() }
        if item.canRelink { Button("Relink") { onAct(.relink, item) }.pillStyle() }
        Button("Connect") { onAct(.connect, item) }.pillStyle()
        if item.isManual {
            if item.kind == .plan { Button("Edit") { onAct(.edit, item) }.pillStyle() }
            Button("Remove") { onAct(.remove, item) }.pillStyle()
        }
    }

    private var details: String {
        let parts = [item.kind.title, site ?? "", item.isMissing ? (item.kind == .entry ? "No longer on its site" : "Deleted from your Library") : ""]
        return parts.filter { !$0.isEmpty }.joined(separator: " · ")
    }

    private var rows: some View {
        LazyVStack(alignment: .leading, spacing: 0) {
            ForEach(connections) { connection in
                HStack(spacing: 4) {
                    Button {
                        onSelect(connection.id)
                    } label: {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(connection.title).foregroundStyle(Palette.text).lineLimit(1)
                            Text(connection.reasons.joined(separator: " · "))
                                .font(.footnote).foregroundStyle(Palette.muted).lineLimit(2)
                        }
                        .padding(.vertical, 6)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityElement(children: .combine)
                    .accessibilityHint("Shows it on the map")
                    menu(connection)
                }
            }
        }
    }

    private func menu(_ connection: MapConnection) -> some View {
        Menu {
            ForEach(connection.lines) { line in
                if connection.lines.count > 1 {
                    Section(line.why(from: item.id)) { actions(line) }
                } else {
                    actions(line)
                }
            }
        } label: {
            Image(systemName: "ellipsis")
                .foregroundStyle(Palette.muted)
                #if os(macOS)
                    .frame(width: 28, height: 28)
                #else
                    .frame(width: 44, height: 44)
                #endif
                .contentShape(Rectangle())
        }
        .menuStyle(.button)
        .buttonStyle(.plain)
        .menuIndicator(.hidden)
        .fixedSize()
        .accessibilityLabel("Line to \(connection.title)")
    }

    @ViewBuilder
    private func actions(_ line: MapLine) -> some View {
        if !line.isVanished {
            Button(line.label.isEmpty ? "Add a label" : "Change the label", systemImage: "character.cursor.ibeam") {
                onAct(.label(line), item)
            }
        }
        if line.isManual || line.isVanished {
            Button("Remove the line", systemImage: "trash", role: .destructive) { onAct(.takeAway(line), item) }
        } else {
            Button("Hide the line", systemImage: "eye.slash") { onAct(.takeAway(line), item) }
        }
    }
}

/// A map as the Library's list shows it.
struct MapRow: Equatable, Identifiable {
    static let untitled = "Untitled map"

    let id: String
    let title: String
    /// "24 items · Today".
    let details: String

    init(_ map: MapSummary, now: Date = Date(), locale: Locale = .current, timeZone: TimeZone = .current) {
        id = map.id
        title = map.title.trimmed.isEmpty ? Self.untitled : map.title.trimmed
        details = [
            Self.count(Int(map.nodes)), SavedRow.day(map.updated, now: now, locale: locale, timeZone: timeZone),
        ].filter { !$0.isEmpty }.joined(separator: " · ")
    }

    static func all(_ maps: [MapSummary], words: String) -> [MapRow] {
        let words = words.trimmed
        return maps.map { MapRow($0) }.filter { words.isEmpty || $0.title.localizedStandardContains(words) }
    }

    static func count(_ items: Int) -> String { items == 1 ? "1 item" : "\(items) items" }
    /// "20 of 28 items" while some are hidden.
    static func count(_ items: Int, shown: Int) -> String {
        shown == items ? count(items) : "\(shown) of \(count(items))"
    }
}

/// A map the user asked to delete.
struct MapToDelete: Equatable {
    let id: String
    let title: String
}

extension View {
    /// Asks before a map is deleted.
    @MainActor
    func confirmsDeletingMap(
        _ map: Binding<MapToDelete?>, model: AppModel, onDeleted: @escaping (String) -> Void
    ) -> some View {
        confirmationDialog(
            "Delete \u{201C}\(map.wrappedValue?.title ?? "")\u{201D}?",
            isPresented: Binding(get: { map.wrappedValue != nil }, set: { if !$0 { map.wrappedValue = nil } }),
            titleVisibility: .visible, presenting: map.wrappedValue
        ) { map in
            Button("Delete", role: .destructive) {
                Task {
                    // A failure shows on the Library's page.
                    guard (try? await model.deleteMap(map.id)) != nil else { return }
                    onDeleted(map.id)
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: { _ in
            Text(
                model.repositories[.library]?.isLinked == true
                    ? "The notes and links on it stay. The next sync deletes the map on your other devices."
                    : "The notes and links on it stay.")
        }
    }
}
