import OmasivKit
import SwiftUI

/// What the user chose for a map to show.
struct MapDraft: Equatable {
    var notes = true
    var links = true
    var tags = ""
    private(set) var sites: [MapSiteScope] = []
    /// The items that are always on the map. No form shows them yet.
    private var seeds: [String] = []

    init() {}

    init(_ scope: MapScope) {
        notes = scope.notes
        links = scope.saved
        tags = scope.tags.joined(separator: ", ")
        sites = scope.sites
        seeds = scope.seeds
    }

    var scope: MapScope {
        // Saved links have no tags.
        MapScope(notes: notes, saved: links, sites: sites, tags: hasTagged ? NoteRow.tags(tags) : [], seeds: seeds)
    }
    /// Whether tags can choose between anything.
    var hasTagged: Bool { notes || !sites.isEmpty }
    var isEmpty: Bool { !notes && !links && sites.isEmpty }

    func has(_ site: String) -> Bool { sites.contains { $0.site == site } }

    /// The chosen collections of a site. None means all of them.
    func collections(_ site: String) -> [String] { sites.first { $0.site == site }?.collections ?? [] }

    mutating func toggleSite(_ site: String) {
        if has(site) {
            sites.removeAll { $0.site == site }
        } else {
            sites.append(MapSiteScope(site: site, collections: []))
        }
    }

    mutating func useAll(_ site: String) { set([], in: site) }

    mutating func toggle(_ collection: String, in site: String) {
        let old = collections(site)
        set(old.contains(collection) ? old.filter { $0 != collection } : old + [collection], in: site)
    }

    private mutating func set(_ collections: [String], in site: String) {
        guard let index = sites.firstIndex(where: { $0.site == site }) else { return }
        sites[index] = MapSiteScope(site: site, collections: collections)
    }
}

/// Asks for a new map's name and what it shows, or changes what a map shows (ADR 0142, 0143).
struct MapForm: View {
    let model: AppModel
    /// The map that is changed. Nil makes a new one.
    private let session: MapSession?
    private let onMade: (String) -> Void
    private let old: MapDraft

    @Environment(\.dismiss) private var dismiss
    @State private var title = ""
    @State private var draft: MapDraft
    /// The collections of the chosen sites, by the site's id.
    @State private var collections: [String: [OmasivKit.Collection]] = [:]
    @State private var problem: String?
    @State private var busy = false

    init(model: AppModel, onMade: @escaping (String) -> Void) {
        self.init(model: model, session: nil, old: MapDraft(), onMade: onMade)
    }

    init(model: AppModel, session: MapSession) {
        self.init(
            model: model, session: session, old: session.scope.map { MapDraft($0) } ?? MapDraft(), onMade: { _ in })
    }

    private init(model: AppModel, session: MapSession?, old: MapDraft, onMade: @escaping (String) -> Void) {
        self.model = model
        self.session = session
        self.old = old
        self.onMade = onMade
        _draft = State(initialValue: old)
    }

    /// The sites of the map that are not in the app.
    private var gone: [String] {
        let known = Set(model.sites.map(\.id.uuidString))
        return old.scope.sites.map(\.site).filter { !known.contains($0) }
    }

    private var isReady: Bool {
        !draft.isEmpty && (session == nil ? !title.trimmed.isEmpty : draft != old)
    }

    var body: some View {
        Form {
            Group {
                if session == nil {
                    Section {
                        LabeledContent("Name") {
                            TextField(
                                "Name", text: $title, prompt: Text("Trip to Lapland").foregroundStyle(.secondary)
                            )
                            .labelsHidden()
                        }
                    }
                }
                Section("Library") {
                    Toggle("Notes", isOn: $draft.notes)
                    Toggle("Links", isOn: $draft.links)
                }
                if !model.sites.isEmpty || !gone.isEmpty { sites }
                if draft.hasTagged {
                    Section {
                        LabeledContent("Tags") {
                            TextField(
                                "Tags", text: $draft.tags,
                                prompt: Text("travel, food (optional)").foregroundStyle(.secondary)
                            )
                            .labelsHidden()
                        }
                    }
                }
                if let hidden = session?.picture?.hidden, !hidden.isEmpty { hiddenLines(hidden) }
                Section {
                } footer: {
                    footer
                }
            }
            .toggleStyle(.switch)
            .listRowBackground(Palette.sunk)
            .disabled(busy)
        }
        .settingsForm()
        .formSheet(
            title: session == nil ? "New map" : "What it shows",
            state: FormSheetState(hasInput: !title.trimmed.isEmpty || draft != old, isSaving: busy),
            action: FormSheetAction(title: session == nil ? "Create" : "Save", isEnabled: isReady, isRunning: busy) {
                Task { await save() }
            }
        )
        .task(id: draft.scope.sites.map(\.site)) { await readCollections() }
    }

    private var sites: some View {
        Section("Sites") {
            ForEach(model.sites) { site in
                let id = site.id.uuidString
                let isHere = model.client.hasClone(site)
                Toggle(isOn: isOn(id)) {
                    Text(site.name)
                    if !isHere { Text("Not on this device yet").foregroundStyle(Palette.muted) }
                }
                .disabled(!isHere && !draft.has(id))
                if draft.has(id), let all = collections[id], all.count > 1 { collectionsRow(all, of: site) }
            }
            ForEach(gone, id: \.self) { id in
                Toggle(isOn: isOn(id)) {
                    Text("A site that is not in the app")
                    Text("The map can't find anything new while it is on.").foregroundStyle(Palette.muted)
                }
            }
        }
    }

    /// They come back at once, and not with Save.
    private func hiddenLines(_ hidden: [MapLine]) -> some View {
        Section("Hidden lines") {
            ForEach(hidden) { line in
                LabeledContent {
                    Button("Restore") { Task { await restore(line) } }.pillStyle()
                } label: {
                    let names = [line.from, line.to].map { session?.picture?.nodes[$0]?.title ?? "" }
                    Text(names.joined(separator: " – ")).lineLimit(2)
                    Text(line.why(from: line.from)).foregroundStyle(Palette.muted)
                }
            }
        }
    }

    private func restore(_ line: MapLine) async {
        guard let session else { return }
        problem = nil
        do { try await model.edit(session) { _ in [.restore(line)] } } catch { problem = AppModel.describe(error) }
    }

    private func collectionsRow(_ all: [OmasivKit.Collection], of site: Site) -> some View {
        let id = site.id.uuidString
        let chosen = draft.collections(id)
        let names = all.filter { chosen.contains($0.name) }.map(Self.name)
        return LabeledContent("Show from \(site.name)") {
            Menu {
                Toggle("Everything", isOn: Binding(get: { chosen.isEmpty }, set: { _ in draft.useAll(id) }))
                Divider()
                ForEach(all, id: \.name) { collection in
                    Toggle(
                        Self.name(collection),
                        isOn: Binding(
                            get: { chosen.contains(collection.name) },
                            set: { _ in draft.toggle(collection.name, in: id) }))
                }
            } label: {
                Text(chosen.isEmpty ? "Everything" : names.isEmpty ? "Nothing" : names.joined(separator: ", "))
                    .lineLimit(1)
            }
            .toggleStyle(.automatic)
            #if os(iOS)
                .menuActionDismissBehavior(.disabled)
            #endif
            .fixedSize(horizontal: false, vertical: true)
        }
    }

    @ViewBuilder
    private var footer: some View {
        if let problem {
            Text(problem).foregroundStyle(Palette.red)
        } else if draft.isEmpty {
            Text("Choose notes, links or a site.")
        } else if !draft.scope.tags.isEmpty {
            Text(
                "Only notes and posts with one of these tags show, and the addresses in them. Saved links have no tags."
            )
        } else {
            Text("The map shows how they are connected. New ones are added when you open it.")
        }
    }

    private static func name(_ collection: OmasivKit.Collection) -> String {
        collection.label.isEmpty ? collection.name : collection.label
    }

    private func isOn(_ site: String) -> Binding<Bool> {
        Binding(get: { draft.has(site) }, set: { if $0 != draft.has(site) { draft.toggleSite(site) } })
    }

    /// Without them the whole site shows, so a failure says nothing here.
    private func readCollections() async {
        for site in model.sites where draft.has(site.id.uuidString) && collections[site.id.uuidString] == nil {
            if let found = try? await model.client.collections(site) { collections[site.id.uuidString] = found }
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if let session {
                try await model.setScope(draft.scope, of: session)
                dismiss()
            } else {
                let id = try await model.createMap(title: title, scope: draft.scope)
                dismiss()
                onMade(id)
            }
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
