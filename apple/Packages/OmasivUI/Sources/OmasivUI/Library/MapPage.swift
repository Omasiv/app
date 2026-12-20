import OmasivKit
import SwiftUI

/// A map from the Library, with the item that is chosen on it (ADR 0142).
struct MapPage: View {
    let model: AppModel
    let id: String
    let onOpen: (LibraryPlace) -> Void
    let onClose: () -> Void

    @State private var session: MapSession
    @State private var selected: String?
    @State private var fits = 0
    @State private var cardHeight: CGFloat = 0
    @State private var deleting: MapToDelete?
    @Environment(\.openURL) private var openURL

    init(model: AppModel, id: String, onOpen: @escaping (LibraryPlace) -> Void, onClose: @escaping () -> Void) {
        self.model = model
        self.id = id
        self.onOpen = onOpen
        self.onClose = onClose
        _session = State(initialValue: MapSession(id, keeper: model.mapKeeper))
    }

    /// Nil when a refresh took the chosen item away.
    private var chosen: MapItem? { selected.flatMap { session.picture?.nodes[$0] } }

    var body: some View {
        Group {
            if session.isGone {
                ContentUnavailableView("This map was deleted", systemImage: LibrarySection.maps.symbol)
            } else if let picture = session.picture {
                page(picture)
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
        .confirmsDeletingMap($deleting, model: model) { _ in onClose() }
        // Again when the Library changes, such as after a sync.
        .task(id: model.savedRevision) { await model.refresh(session) }
    }

    private func page(_ picture: MapPicture) -> some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 4) {
                Text(session.title)
                    .font(.title2.weight(.bold))
                    .foregroundStyle(Palette.text)
                    .lineLimit(2)
                    .accessibilityAddTraits(.isHeader)
                Text(MapRow.count(picture.nodes.count)).font(.subheadline).foregroundStyle(Palette.muted)
                if let problem = session.problem { Text(problem).font(.subheadline).foregroundStyle(Palette.red) }
                ForEach(picture.notices, id: \.self) {
                    Text($0).font(.subheadline).foregroundStyle(Palette.muted)
                }
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 12)
            if picture.nodes.isEmpty {
                ContentUnavailableView(
                    "Nothing on this map yet", systemImage: LibrarySection.maps.symbol,
                    description: Text("Notes and links show here when your Library has some that fit this map."))
            } else {
                MapCanvasView(
                    session: session, picture: picture,
                    selected: Binding(get: { chosen?.id }, set: { selected = $0 }), fits: fits,
                    covered: chosen == nil ? 0 : cardHeight
                ) {
                    Task { await model.saveMoves(session) }
                }
                .overlay(alignment: .bottomLeading) {
                    if let chosen {
                        MapItemCard(
                            item: chosen, connections: picture.connections[chosen.id] ?? [],
                            onSelect: { selected = $0 },
                            onOpen: open, onClose: { selected = nil }
                        )
                        .background {
                            GeometryReader { proxy in
                                Color.clear.onChange(of: proxy.size.height, initial: true) { cardHeight = $1 }
                            }
                        }
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity, alignment: .topLeading)
    }

    @ViewBuilder
    private var tools: some View {
        Button {
            fits += 1
        } label: {
            Label("Show all", systemImage: "arrow.up.left.and.arrow.down.right")
        }
        .help("Show the whole map")
        .disabled(session.picture?.nodes.isEmpty != false)
        Button {
            Task { await model.refresh(session) }
        } label: {
            Label("Refresh", systemImage: "arrow.clockwise")
        }
        .help("Find new notes, links and connections")
        .disabled(session.isRefreshing || session.isGone)
        Button {
            deleting = MapToDelete(id: id, title: session.title)
        } label: {
            Label("Delete", systemImage: "trash")
        }
        .help("Delete the map")
        .disabled(session.picture == nil || session.isGone)
    }

    private func open(_ target: MapItem.Target) {
        switch target {
        case .place(let place): onOpen(place)
        case .web(let url): openURL(url)
        }
    }
}

/// The chosen item: what it is, what it is connected to and why.
private struct MapItemCard: View {
    let item: MapItem
    let connections: [MapConnection]
    let onSelect: (String) -> Void
    let onOpen: (MapItem.Target) -> Void
    let onClose: () -> Void
    @Environment(\.dynamicTypeSize) private var typeSize
    @AccessibilityFocusState private var isFocused: Bool

    var body: some View {
        VStack(alignment: .leading, spacing: 10) {
            HStack(alignment: .top, spacing: 12) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(item.title).font(.headline).foregroundStyle(Palette.text).lineLimit(3)
                    Text(item.isMissing ? "\(item.kind.title) · Deleted from your Library" : item.kind.title)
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
            if connections.isEmpty {
                Text("No connections").font(.subheadline).foregroundStyle(Palette.muted)
            } else if connections.count <= 3, !typeSize.isAccessibilitySize {
                rows
            } else {
                ScrollView { rows }.frame(height: 170)
            }
            if let target = item.target {
                Button("Open") { onOpen(target) }.pillStyle()
            }
        }
        .padding(16)
        .frame(maxWidth: 400, alignment: .leading)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 20))
        .overlay { RoundedRectangle(cornerRadius: 20).strokeBorder(Palette.line) }
        .padding(12)
        .onAppear { isFocused = true }
        .onChange(of: item.id) { isFocused = true }
    }

    private var rows: some View {
        LazyVStack(alignment: .leading, spacing: 0) {
            ForEach(connections) { connection in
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
            }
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

/// Asks for a new map's name and what it shows.
struct NewMapForm: View {
    let model: AppModel
    let onMade: (String) -> Void
    @Environment(\.dismiss) private var dismiss
    @State private var title = ""
    @State private var notes = true
    @State private var links = true
    @State private var tags = ""
    @State private var problem: String?
    @State private var busy = false

    private var chosenTags: [String] { notes ? NoteRow.tags(tags) : [] }

    var body: some View {
        Form {
            Section {
                LabeledContent("Name") {
                    TextField("Name", text: $title, prompt: Text("Trip to Lapland").foregroundStyle(.secondary))
                        .labelsHidden()
                }
                Toggle("Notes", isOn: $notes).toggleStyle(.switch)
                Toggle("Links", isOn: $links).toggleStyle(.switch)
                if notes {
                    LabeledContent("Tags") {
                        TextField(
                            "Tags", text: $tags, prompt: Text("travel, food (optional)").foregroundStyle(.secondary)
                        )
                        .labelsHidden()
                    }
                }
            } footer: {
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                } else if !notes, !links {
                    Text("Choose notes, links or both.")
                } else if !chosenTags.isEmpty {
                    Text("Only notes with one of these tags show, and the addresses in them. Saved links have no tags.")
                } else {
                    Text("The map shows how they are connected. New ones are added when you open it.")
                }
            }
            .listRowBackground(Palette.sunk)
            .disabled(busy)
        }
        .settingsForm()
        .formSheet(
            title: "New map",
            state: FormSheetState(hasInput: !title.trimmed.isEmpty || !tags.trimmed.isEmpty, isSaving: busy),
            action: FormSheetAction(
                title: "Create", isEnabled: !title.trimmed.isEmpty && (notes || links), isRunning: busy
            ) {
                Task { await create() }
            })
    }

    private func create() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            let id = try await model.createMap(title: title, notes: notes, links: links, tags: chosenTags)
            dismiss()
            onMade(id)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
