import OmasivKit
import SwiftUI

/// Puts an idea, a note, a saved link or an address on a map (ADR 0145).
struct MapAddForm: View {
    let model: AppModel
    let session: MapSession
    /// Where on the map. Nil lets the map choose.
    let place: CGPoint?
    /// The item that a new idea is connected to. Then it can only be an idea.
    let origin: String?
    let onAdded: (String?) -> Void

    private enum Source: String, CaseIterable, Identifiable {
        case idea = "Idea"
        case library = "Library"
        case address = "Address"
        var id: Self { self }
    }

    /// The Mac's dialog is as tall as its rows. The search finds the others.
    private static var most: Int {
        #if os(macOS)
            8
        #else
            30
        #endif
    }

    @Environment(\.dismiss) private var dismiss
    @State private var source = Source.idea
    @State private var title = ""
    @State private var note = ""
    @State private var words = ""
    @State private var address = ""
    @State private var problem: String?
    @State private var busy = false
    @FocusState private var isTitleFocused: Bool

    private var addition: MapAddition? {
        switch source {
        case .idea: title.trimmed.isEmpty ? nil : .idea(title: title, note: note)
        case .address: MapAddition.address(from: address).map { .address($0) }
        case .library: nil
        }
    }

    var body: some View {
        Form {
            Group {
                if origin == nil {
                    Section {
                        PillSegments(
                            title: "What to add", options: Source.allCases, label: \.rawValue, selection: $source)
                    }
                    .listRowBackground(Color.clear)
                    .listRowInsets(EdgeInsets())
                }
                switch source {
                case .idea: MapIdeaFields(title: $title, note: $note, isTitleFocused: $isTitleFocused)
                case .library: library
                case .address:
                    Section {
                        LabeledContent("Address") {
                            TextField("Address", text: $address, prompt: Text("https://…").foregroundStyle(.secondary))
                                .labelsHidden()
                                .plainEntry(url: true)
                        }
                    }
                    .listRowBackground(Palette.sunk)
                }
                Section {
                } footer: {
                    if let problem {
                        Text(problem).foregroundStyle(Palette.red)
                    } else {
                        Text(help)
                    }
                }
            }
            .disabled(busy)
        }
        .settingsForm()
        .formSheet(
            title: origin == nil ? "Add to the map" : "New idea",
            state: FormSheetState(hasInput: ![title, note, address].allSatisfy(\.trimmed.isEmpty), isSaving: busy),
            action: source == .library
                ? nil
                : FormSheetAction(title: "Add", isEnabled: addition != nil, isRunning: busy) {
                    if let addition { Task { await add(addition) } }
                }
        )
        .onAppear { isTitleFocused = true }
    }

    private var help: String {
        switch source {
        case .idea: "An idea is only on this map. It is not in your notes."
        case .library: "What you add stays on the map, whatever the map shows."
        case .address: "The address is only on this map. The page is not saved in your links."
        }
    }

    private var library: some View {
        let all = MapAddition.choices(
            notes: model.notes ?? [], links: model.savedItems ?? [], on: session.picture, words: words)
        return Section {
            TextField("Search", text: $words, prompt: Text("Search notes and links").foregroundStyle(.secondary))
                .labelsHidden()
                .autocorrectionDisabled()
            if all.isEmpty {
                Text(words.trimmed.isEmpty ? "Every note and link is on this map." : "Nothing found")
                    .foregroundStyle(Palette.muted)
            }
            ForEach(all.prefix(Self.most), id: \.self) { choice in
                if case .item(_, let kind, let title, _) = choice {
                    Button {
                        Task { await add(choice) }
                    } label: {
                        VStack(alignment: .leading, spacing: 1) {
                            Text(title).foregroundStyle(Palette.text).lineLimit(1)
                            Text(kind.title).font(.footnote).foregroundStyle(Palette.muted)
                        }
                        .frame(maxWidth: .infinity, alignment: .leading)
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityElement(children: .combine)
                    .accessibilityHint("Adds it to the map")
                }
            }
            if all.count > Self.most {
                Text("\(all.count - Self.most) more. Search to find them.").foregroundStyle(Palette.muted)
            }
        }
        .listRowBackground(Palette.sunk)
    }

    private func add(_ addition: MapAddition) async {
        if case .address(let url) = addition,
            let old = session.picture?.nodes.values.first(where: { $0.kind == .url && $0.address == url })
        {
            // It is there already, so it only shows.
            dismiss()
            onAdded(old.id)
            return
        }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            let key = try await model.add(addition, to: session, at: place, from: origin)
            dismiss()
            onAdded(key)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

private struct MapIdeaFields: View {
    @Binding var title: String
    @Binding var note: String
    let isTitleFocused: FocusState<Bool>.Binding

    var body: some View {
        Section {
            LabeledContent("Idea") {
                TextField("Idea", text: $title, prompt: Text("Build a sauna").foregroundStyle(.secondary))
                    .labelsHidden()
                    .focused(isTitleFocused)
            }
            LabeledContent("Note") {
                TextField("Note", text: $note, prompt: Text("Optional").foregroundStyle(.secondary), axis: .vertical)
                    .labelsHidden()
                    .lineLimit(1...5)
            }
        }
        .listRowBackground(Palette.sunk)
    }
}

/// Changes an idea's words.
struct MapIdeaForm: View {
    let model: AppModel
    let session: MapSession
    let item: MapItem
    @State private var title: String
    @State private var note: String
    @FocusState private var isTitleFocused: Bool

    init(model: AppModel, session: MapSession, item: MapItem) {
        self.model = model
        self.session = session
        self.item = item
        _title = State(initialValue: item.title)
        _note = State(initialValue: item.note)
    }

    var body: some View {
        MapEditForm(
            model: model, session: session, title: "Edit the idea", isChanged: title != item.title || note != item.note,
            isReady: !title.trimmed.isEmpty,
            change: { picture in
                // It was removed on another device.
                guard let now = picture.nodes[item.id], now.isManual else { return [] }
                return [.update(MapAddition.idea(title: title, note: note).node(ideaKey: now.id, color: now.color))]
            }
        ) {
            MapIdeaFields(title: $title, note: $note, isTitleFocused: $isTitleFocused)
        }
    }
}

/// Gives a line the user's own words.
struct MapLabelForm: View {
    let model: AppModel
    let session: MapSession
    let line: MapLine
    @State private var text: String
    @FocusState private var isFocused: Bool

    init(model: AppModel, session: MapSession, line: MapLine) {
        self.model = model
        self.session = session
        self.line = line
        _text = State(initialValue: line.label)
    }

    var body: some View {
        MapEditForm(
            model: model, session: session, title: "Label", isChanged: text.trimmed != line.label, isReady: true,
            change: { _ in [.label(line, text)] }
        ) {
            Section {
                LabeledContent("Label") {
                    TextField("Label", text: $text, prompt: Text("leads to").foregroundStyle(.secondary))
                        .labelsHidden()
                        .focused($isFocused)
                }
            } footer: {
                Text("It shows on the line. Leave it empty for no label.")
            }
            .listRowBackground(Palette.sunk)
        }
        .onAppear { isFocused = true }
    }
}

/// Chooses what a deleted item stands for now: the one it was renamed to, or another (ADR 0252).
struct MapRelinkSheet: View {
    let model: AppModel
    let session: MapSession
    let item: MapItem
    let onRelinked: (String) -> Void

    @State private var words = ""
    @State private var all: [MapAddition]?
    @State private var problem: String?
    @State private var busy = false
    @FocusState private var isSearching: Bool
    @Environment(\.dismiss) private var dismiss

    /// The search finds the others.
    private static let most = 50

    var body: some View {
        PickerSheet(
            title: "Relink", prompt: "Search \(item.kind.plural.lowercased())", words: $words, isSearching: $isSearching
        ) {
            if let problem {
                Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
            }
            if let all {
                let found = MapAddition.matching(all, words)
                Section {
                    if found.isEmpty {
                        Text(words.trimmed.isEmpty ? "There is nothing to choose." : "Nothing matches.")
                            .foregroundStyle(Palette.muted)
                    }
                    ForEach(found.prefix(Self.most), id: \.self) { choice in
                        if case .item(let key, _, let title, let detail) = choice {
                            Button {
                                Task { await relink(to: key) }
                            } label: {
                                PickerRow(title: title, detail: detail)
                            }
                            .buttonStyle(.plain)
                        }
                    }
                    if found.count > Self.most {
                        Text("\(found.count - Self.most) more. Search to find them.").foregroundStyle(Palette.muted)
                    }
                } footer: {
                    Text("\u{201C}\(item.title)\u{201D} becomes the one you choose, and keeps its lines and place.")
                        .foregroundStyle(Palette.muted)
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            } else if problem == nil {
                Section { ProgressView().frame(maxWidth: .infinity) }.listRowBackground(Palette.sunk)
            }
        }
        .task {
            guard let picture = session.picture else { return }
            do { all = try await model.relinks(for: item, on: picture) } catch { problem = AppModel.describe(error) }
        }
    }

    private func relink(to key: String) async {
        guard !busy else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.relink(item, to: key, on: session)
            dismiss()
            onRelinked(key)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// A form that saves one change to a map.
private struct MapEditForm<Fields: View>: View {
    let model: AppModel
    let session: MapSession
    let title: String
    let isChanged: Bool
    let isReady: Bool
    let change: @MainActor (MapPicture) -> [MapOp]
    @ViewBuilder let fields: Fields
    @Environment(\.dismiss) private var dismiss
    @State private var problem: String?
    @State private var busy = false

    var body: some View {
        Form {
            fields.disabled(busy)
            if let problem {
                Section {
                } footer: {
                    Text(problem).foregroundStyle(Palette.red)
                }
            }
        }
        .settingsForm()
        .formSheet(
            title: title, state: FormSheetState(hasInput: isChanged, isSaving: busy), height: .half,
            action: FormSheetAction(title: "Save", isEnabled: isChanged && isReady, isRunning: busy) {
                Task { await save() }
            })
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.edit(session, change)
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
