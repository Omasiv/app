import OmasivKit
import SwiftUI

/// Settings > Collections (ADR 0201): the site's collections, to reorder, add and remove; each opens its own page.
/// Save saves the whole list and publishes it.
struct SiteCollectionsSettings: View {
    let model: AppModel
    let site: Site

    @State private var editor = CollectionsEditor()
    @State private var waiting: Draft?
    @State private var removing: CollectionsEditor.Item?
    @State private var listID = UUID()

    var body: some View {
        Form {
            if let note = editor.sourceNote {
                Section { Text(note).foregroundStyle(Palette.muted) }.listRowBackground(Palette.sunk)
            }
            if editor.info == nil, editor.problem == nil {
                Section {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Reading the collections…").foregroundStyle(.secondary)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
            if editor.info != nil {
                Section {
                    ForEach(Array(editor.items.enumerated()), id: \.element.id) { i, item in
                        HStack(spacing: 8) {
                            DragHandle(list: listID, index: i) { row(item) }
                            NavigationLink {
                                CollectionPage(model: model, site: site, editor: editor, id: item.id, save: save)
                            } label: {
                                row(item)
                            }
                        }
                        .reorderDrop(list: listID, index: i) { DragToken.move(&editor.items, from: $0, to: $1) }
                        .contextMenu {
                            Button("Remove…", role: .destructive) { removing = item }
                        }
                    }
                    .onMove { editor.items.move(fromOffsets: $0, toOffset: $1) }
                    .onDelete { if let i = $0.first { removing = editor.items[i] } }
                    Button("Add Collection", systemImage: "plus") { editor.add() }
                        .rowActionStyle()
                } header: {
                    Text("Collections")
                } footer: {
                    Text("The folders your entries live in, and the fields each one holds. Drag a handle to reorder.")
                }
                .listRowBackground(Palette.sunk)
            }
            if let waiting {
                Section {
                    WaitingDraftRow(
                        what: "the collections", busy: editor.busy, onPublish: { Task { await publish(waiting) } },
                        onDiscard: { Task { await discard() } })
                }
                .listRowBackground(Palette.sunk)
            }
            if let problem = editor.problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .pageTitle("Collections")
        .leaveGuard(model, changed: editor.isChanged)
        .toolbar {
            PublishingSaveButton(
                busy: editor.busy, disabled: !editor.isChanged || waiting != nil,
                help: "Save the collections and publish them"
            ) { Task { await save() } }
        }
        .alert(
            "Remove \(removing.map { Self.name($0.collection) } ?? "")?",
            isPresented: Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
        ) {
            Button("Remove", role: .destructive) {
                if let removing { editor.remove(removing.id) }
                removing = nil
            }
            Button("Keep It", role: .cancel) { removing = nil }
        } message: {
            Text("The entries stay in their folder; only the collection is removed from the schema. Save to publish it.")
        }
        .task(id: site) { await load() }
    }

    private func row(_ item: CollectionsEditor.Item) -> some View {
        let c = item.collection
        return VStack(alignment: .leading, spacing: 2) {
            Text(Self.name(c)).foregroundStyle(Palette.text)
            HStack(spacing: 6) {
                Text(c.path.isEmpty ? "No folder" : c.path).monospaced()
                Text("·")
                Text(c.fields.count == 1 ? "1 field" : "\(c.fields.count) fields")
                if !item.from.isEmpty, item.from != c.name { Text("· was \(item.from)") }
                if item.from.isEmpty { Text("· new") }
            }
            .font(.caption)
            .foregroundStyle(Palette.muted)
        }
    }

    static func name(_ c: SchemaCollection) -> String {
        !c.label.isEmpty ? c.label : !c.name.isEmpty ? c.name : "New collection"
    }

    // MARK: Loading and saving

    private func load() async {
        do {
            editor.reset(try await model.client.collectionSchema(site))
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.collectionsDraft)
            editor.problem = nil
        } catch {
            editor.problem = AppModel.describe(error)
        }
    }

    /// Saves every collection and publishes them. A save the site changed under is read again.
    private func save() async {
        guard let info = editor.info else { return }
        editor.busy = true
        editor.problem = nil
        defer { editor.busy = false }
        do {
            let edits = editor.edits
            try await SiteFiles.saveAndPublish(
                model, site, draft: SiteClient.collectionsDraft, message: "Change the collections"
            ) { author in
                try await model.client.saveCollections(site, opened: info.opened, edits: edits, author: author)
            }
            await load()
        } catch let error as OmasivError where error.code == "stale" {
            editor.problem = "The site's collections changed since they were opened. They have been read again."
            await load()
        } catch {
            editor.problem = AppModel.describe(error)
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.collectionsDraft)
        }
    }

    private func publish(_ draft: Draft) async {
        editor.busy = true
        defer { editor.busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Change the collections", expectTip: draft.tip,
                author: SitePostView.author(of: site, in: model))
            await load()
        } catch {
            editor.problem = AppModel.describe(error)
        }
    }

    private func discard() async {
        editor.busy = true
        defer { editor.busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.collectionsDraft)
            await load()
        } catch {
            editor.problem = AppModel.describe(error)
        }
    }
}

/// One collection's page (ADR 0201): its details, the entry list's columns, and its fields.
private struct CollectionPage: View {
    let model: AppModel
    let site: Site
    @Bindable var editor: CollectionsEditor
    let id: CollectionsEditor.Item.ID
    let save: () async -> Void

    var body: some View {
        if let i = editor.index(of: id) {
            form($editor.items[i].collection)
        } else {
            ContentUnavailableView("Removed", systemImage: "tray", description: Text("This collection was removed."))
        }
    }

    /// The icons the picker offers: the core's, and the collection's own when it is not one of them.
    private func iconChoices(_ current: String) -> [String] {
        let icons = editor.info?.icons ?? []
        return current.isEmpty || icons.contains(current) ? icons : icons + [current]
    }

    private func form(_ c: Binding<SchemaCollection>) -> some View {
        Form {
            Section {
                TextField("Label", text: c.label, prompt: Text(c.wrappedValue.name))
                Picker("Icon", selection: c.icon) {
                    Label("Automatic", systemImage: "wand.and.stars").tag("")
                    // A name the site set that the core does not offer stays choosable, so opening the page changes nothing.
                    ForEach(iconChoices(c.wrappedValue.icon), id: \.self) { name in
                        Label(CollectionIcon.title(name), systemImage: CollectionIcon.symbol(name)).tag(name)
                    }
                }
                CodeField("Name", text: c.name)
                CodeField("Folder", text: c.path, prompt: "content/posts")
                CodeField("New file names", text: c.filename, prompt: "{slug}.md")
                CodeField(
                    "Page address", text: c.url,
                    prompt: c.wrappedValue.urlGuess.isEmpty ? "/posts/{slug}/" : c.wrappedValue.urlGuess)
                if c.wrappedValue.url.isEmpty, !c.wrappedValue.urlGuess.isEmpty {
                    Button("Use \(c.wrappedValue.urlGuess)") { c.wrappedValue.url = c.wrappedValue.urlGuess }
                        .rowActionStyle()
                }
                Picker("Format", selection: c.format) {
                    Text("YAML front matter").tag("yaml-frontmatter")
                    Text("TOML front matter").tag("toml-frontmatter")
                    Text("JSON front matter").tag("json-frontmatter")
                }
            } header: {
                Text("Details")
            } footer: {
                Text("New file names and page addresses can use {slug}, {year}, {month} and {day}.")
            }
            .listRowBackground(Palette.sunk)
            columns(c)
            Section {
                SchemaFieldRows(
                    fields: c.fields, collections: editor.items.map(\.collection.name), media: editor.info?.media ?? [])
            } header: {
                Text("Fields")
            } footer: {
                Text("A Markdown field named body is the entry's text. Drag to reorder.")
            }
            .listRowBackground(Palette.sunk)
            if let problem = editor.problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .pageTitle(SiteCollectionsSettings.name(c.wrappedValue))
        .leaveGuard(model, changed: editor.isChanged, asksOnBack: false)
        .toolbar {
            PublishingSaveButton(
                busy: editor.busy, disabled: !editor.isChanged, help: "Save the collections and publish them"
            ) { Task { await save() } }
        }
    }

    /// The columns of the entry list, in order. None is the default list, with the tags.
    @State private var columnsID = UUID()

    private func columns(_ c: Binding<SchemaCollection>) -> some View {
        let shown = c.wrappedValue.view?.fields ?? []
        let others = c.wrappedValue.fields.map(\.name).filter { !shown.contains($0) && $0 != "body" }
        return Section {
            if shown.isEmpty {
                Text("The default list: the title, with the tags.").foregroundStyle(Palette.muted)
            }
            ForEach(Array(shown.enumerated()), id: \.element) { i, name in
                HStack(spacing: 8) {
                    let label = c.wrappedValue.fields.first { $0.name == name }?.label.nonEmpty ?? name
                    DragHandle(list: columnsID, index: i) { Text(label) }
                    Text(label)
                    Spacer()
                    Button("Remove", systemImage: "minus.circle") {
                        var v = c.wrappedValue.view ?? SchemaListView()
                        v.fields.removeAll { $0 == name }
                        c.wrappedValue.view = v.isEmpty ? nil : v
                    }
                    .labelStyle(.iconOnly)
                    .buttonStyle(.plain)
                    .foregroundStyle(Palette.muted)
                    .help("Remove this column")
                }
                .reorderDrop(list: columnsID, index: i) { from, to in
                    var v = c.wrappedValue.view ?? SchemaListView()
                    DragToken.move(&v.fields, from: from, to: to)
                    c.wrappedValue.view = v.isEmpty ? nil : v
                }
            }
            .onMove { from, to in
                var v = c.wrappedValue.view ?? SchemaListView()
                v.fields.move(fromOffsets: from, toOffset: to)
                c.wrappedValue.view = v.isEmpty ? nil : v
            }
            .onDelete { set in
                var v = c.wrappedValue.view ?? SchemaListView()
                v.fields.remove(atOffsets: set)
                c.wrappedValue.view = v.isEmpty ? nil : v
            }
            if !others.isEmpty {
                Menu {
                    ForEach(others, id: \.self) { name in
                        Button(name) {
                            var v = c.wrappedValue.view ?? SchemaListView()
                            v.fields.append(name)
                            c.wrappedValue.view = v.isEmpty ? nil : v
                        }
                    }
                } label: {
                    Label("Add a Column", systemImage: "plus")
                }
                .menuStyle(.button)
                .rowActionStyle()
            }
        } header: {
            Text("List page")
        } footer: {
            Text("The columns in the entry list, in order.")
        }
        .listRowBackground(Palette.sunk)
    }
}

private struct FieldRef: Identifiable {
    let id: Int
}

/// A list of fields: rows to reorder, add and remove, each opening its sheet. An object's fields use the same rows.
struct SchemaFieldRows: View {
    @Binding var fields: [SchemaField]
    let collections: [String]
    let media: [String]

    @State private var editing: FieldRef?
    @State private var listID = UUID()

    var body: some View {
        ForEach(Array(fields.enumerated()), id: \.offset) { i, f in
            HStack(spacing: 8) {
                DragHandle(list: listID, index: i) { Self.card(f) }
                Button {
                    editing = FieldRef(id: i)
                } label: {
                    HStack {
                        Self.card(f)
                        Image(systemName: "chevron.forward").font(.caption).foregroundStyle(Palette.muted)
                    }
                    .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
            }
            .reorderDrop(list: listID, index: i) { DragToken.move(&fields, from: $0, to: $1) }
        }
        .onMove { fields.move(fromOffsets: $0, toOffset: $1) }
        .onDelete { fields.remove(atOffsets: $0) }
        Button("Add Field", systemImage: "plus") {
            fields.append(SchemaField(name: "", type: "string"))
            editing = FieldRef(id: fields.count - 1)
        }
        .rowActionStyle()
        .sheet(item: $editing) { ref in
            if fields.indices.contains(ref.id) {
                SchemaFieldSheet(field: fields[ref.id], collections: collections, media: media) { edited in
                    if let edited, fields.indices.contains(ref.id) { fields[ref.id] = edited }
                    // A new field left without a name is not kept.
                    if fields.indices.contains(ref.id), fields[ref.id].name.isEmpty { fields.remove(at: ref.id) }
                    editing = nil
                }
            }
        }
    }

    /// A field's row: its label and name, and its type.
    static func card(_ f: SchemaField) -> some View {
        HStack {
            VStack(alignment: .leading, spacing: 2) {
                Text(f.label.nonEmpty ?? f.name.nonEmpty ?? "New field").foregroundStyle(Palette.text)
                Text(f.name).font(.caption).monospaced().foregroundStyle(Palette.muted)
            }
            Spacer()
            Text(summary(f)).font(.caption).foregroundStyle(Palette.muted)
        }
    }

    /// The type, and whether the field is required.
    static func summary(_ f: SchemaField) -> String {
        var s = CollectionsEditor.typeWord(f.type)
        if f.type == "list", !f.of.isEmpty { s += " of " + CollectionsEditor.typeWord(f.of).lowercased() }
        if f.required { s += " · required" }
        return s
    }
}

/// One field's settings (ADR 0201): name, label, type and required; its type's options; and its rules (ADR 0033).
/// Changes apply when Done is chosen.
struct SchemaFieldSheet: View {
    let collections: [String]
    let media: [String]
    /// The edited field, or nil when cancelled.
    let onDone: (SchemaField?) -> Void

    @State private var field: SchemaField
    private let original: SchemaField

    init(field: SchemaField, collections: [String], media: [String], onDone: @escaping (SchemaField?) -> Void) {
        _field = State(initialValue: field)
        original = field
        self.collections = collections
        self.media = media
        self.onDone = onDone
    }

    /// The type that decides the options: a list's item type.
    private var itemType: String { field.type == "list" ? field.of : field.type }

    var body: some View {
        Form {
            Section {
                CodeField("Name", text: $field.name, prompt: "title")
                TextField("Label", text: $field.label, prompt: Text(field.name))
                Picker("Type", selection: $field.type) {
                    ForEach(CollectionsEditor.types, id: \.0) { Text($0.1).tag($0.0) }
                }
                Toggle("Required", isOn: $field.required)
            }
            .listRowBackground(Palette.sunk)
            options
            rules
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 520)
        #endif
        .formSheet(
            title: field.label.nonEmpty ?? field.name.nonEmpty ?? "New Field",
            state: FormSheetState(hasInput: field != original),
            onClose: { onDone(nil) },
            action: FormSheetAction(title: "Done", isEnabled: !field.name.trimmed.isEmpty) {
                field.name = field.name.trimmed
                onDone(field)
            })
    }

    @ViewBuilder
    private var options: some View {
        let shows =
            field.type == "list" || itemType == "select" || itemType == "image" || itemType == "markdown"
            || itemType == "relation" || itemType == "ref" || itemType == "object"
        if shows {
            Section {
                if field.type == "list" {
                    Picker("Items", selection: $field.of) {
                        Text("Text").tag("")
                        ForEach(CollectionsEditor.types.filter { !["list", "markdown", "raw"].contains($0.0) }, id: \.0) {
                            Text($0.1).tag($0.0)
                        }
                    }
                }
                if itemType == "select" {
                    TextField(
                        "Choices, one per line",
                        text: Binding(
                            get: { field.options.joined(separator: "\n") },
                            set: { field.options = $0.split(separator: "\n", omittingEmptySubsequences: false).map(String.init) }),
                        axis: .vertical
                    )
                    .lineLimit(2...8)
                }
                if itemType == "image" || itemType == "markdown", media.count > 1 {
                    Picker("Pictures go to", selection: $field.media) {
                        Text("The default").tag("")
                        ForEach(media, id: \.self) { Text($0).tag($0) }
                    }
                }
                if itemType == "relation" {
                    Picker("Collection", selection: $field.to) {
                        Text("Choose…").tag("")
                        ForEach(collections, id: \.self) { Text($0).tag($0) }
                    }
                }
                if itemType == "ref" {
                    CodeField("Data file", text: $field.file, prompt: "data/authors.yml")
                    CodeField("Records under", text: $field.key, prompt: "The whole file")
                }
                if itemType == "object" {
                    SchemaFieldRows(fields: $field.fields, collections: collections, media: media)
                }
            } header: {
                Text(itemType == "object" ? "Its fields" : "Options")
            }
            .listRowBackground(Palette.sunk)
        }
    }

    @ViewBuilder
    private var rules: some View {
        let t = field.type
        if ["string", "text", "number", "list"].contains(t) {
            Section {
                TextField(t == "number" ? "At least" : t == "list" ? "At least, items" : "At least, characters",
                    text: number(\.min))
                TextField(t == "number" ? "At most" : t == "list" ? "At most, items" : "At most, characters",
                    text: number(\.max))
                if t == "string" || t == "text" {
                    CodeField("Pattern", text: $field.pattern, prompt: "^[a-z-]+$")
                    if !field.pattern.isEmpty {
                        Toggle("May match anywhere in the value", isOn: $field.partial)
                    }
                }
                if t == "string" || t == "number" {
                    Toggle("Unique: no other entry has the same value", isOn: $field.unique)
                }
                TextField("Message when it fails", text: $field.message, prompt: Text("The usual wording"))
            } header: {
                Text("Rules")
            } footer: {
                Text("An empty value passes every rule but Required.")
            }
            .listRowBackground(Palette.sunk)
        }
    }

    /// A limit as text: empty is none.
    private func number(_ key: WritableKeyPath<SchemaField, Double?>) -> Binding<String> {
        Binding(
            get: { field[keyPath: key].map { $0 == $0.rounded() ? String(Int($0)) : String($0) } ?? "" },
            set: { field[keyPath: key] = Double($0.trimmed) })
    }
}

extension String {
    /// The string, or nil when it is empty.
    fileprivate var nonEmpty: String? { isEmpty ? nil : self }
}
