import OmasivKit
import SwiftUI

/// The media targets being edited (ADR 0202). The first is the default for new pictures.
struct MediaEditor: Equatable {
    struct Item: Identifiable, Equatable {
        var id = UUID()
        var media: SchemaMedia
    }

    private(set) var info: MediaSchemaInfo?
    var items: [Item] = []

    var media: [SchemaMedia] { items.map(\.media) }
    var isChanged: Bool { info.map { $0.media != media } ?? false }

    /// Starts again from what the site has. A target read again keeps its identity, matched by name.
    mutating func reset(_ info: MediaSchemaInfo) {
        let ids = Dictionary(items.map { ($0.media.name, $0.id) }, uniquingKeysWith: { first, _ in first })
        self.info = info
        items = info.media.map { m in Item(id: ids[m.name] ?? UUID(), media: m) }
    }

    /// A new target in the repository, with a name no other has: images when it is the first.
    mutating func add() -> Item {
        let taken = Set(items.map(\.media.name))
        var name = items.isEmpty ? "images" : "media\(items.count + 1)"
        var n = items.count + 1
        while taken.contains(name) {
            n += 1
            name = "media\(n)"
        }
        let item = Item(media: SchemaMedia(name: name, input: "public/\(name)", output: "/\(name)"))
        items.append(item)
        return item
    }

    /// Where the targets come from, when it is not omasiv.yml: what saving does then.
    var sourceNote: String? {
        if items.contains(where: \.media.inferred), info?.source == "omasiv.yml" {
            return "Some of these were worked out from the site's folders. Saving writes them to omasiv.yml."
        }
        switch info?.source {
        case ".pages.yml":
            return "These come from .pages.yml. Saving writes them to omasiv.yml, which then takes precedence; .pages.yml is left as it is."
        case "decap":
            return "These come from the site's Decap config. Saving writes them to omasiv.yml, which then takes precedence; the Decap config is left as it is."
        case "inferred":
            return "These were worked out from the site's folders. Saving writes them to a new omasiv.yml."
        default:
            return nil
        }
    }

    /// Where a target puts its files, in a phrase.
    static func place(_ m: SchemaMedia) -> String {
        if m.storage == "s3" {
            let bucket = m.s3?.bucket ?? ""
            return bucket.isEmpty ? "Object storage" : "Object storage · \(bucket)"
        }
        return m.input.isEmpty ? "Repository" : m.input
    }
}

/// Settings > Media (ADR 0202): where pictures and uploads go. Rows are reordered by their handles; the first is the
/// default. Save saves the targets and publishes them.
struct SiteMediaSettings: View {
    let model: AppModel
    let site: Site

    @State private var editor = MediaEditor()
    @State private var waiting: Draft?
    @State private var busy = false
    @State private var problem: String?
    @State private var editing: MediaEditor.Item?
    @State private var removing: MediaEditor.Item?
    @State private var listID = UUID()
    /// The target Add just made: cancelling its sheet removes it.
    @State private var added: UUID?

    var body: some View {
        Form {
            if let note = editor.sourceNote {
                Section { Text(note).foregroundStyle(Palette.muted) }.listRowBackground(Palette.sunk)
            }
            if editor.info == nil, problem == nil {
                Section {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Reading the media settings…").foregroundStyle(.secondary)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
            if editor.info != nil {
                Section {
                    if editor.items.isEmpty {
                        Text("No media folders yet. Pictures can't be added to posts until there is one.")
                            .foregroundStyle(Palette.muted)
                    }
                    ForEach(Array(editor.items.enumerated()), id: \.element.id) { i, item in
                        HStack(spacing: 8) {
                            DragHandle(list: listID, index: i) { row(item, first: i == 0) }
                            Button {
                                editing = item
                            } label: {
                                HStack {
                                    row(item, first: i == 0)
                                    Image(systemName: "chevron.forward").font(.caption).foregroundStyle(Palette.muted)
                                }
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                        }
                        .reorderDrop(list: listID, index: i) { DragToken.move(&editor.items, from: $0, to: $1) }
                        .contextMenu {
                            Button("Remove…", role: .destructive) { removing = item }
                        }
                    }
                    .onDelete { if let i = $0.first { removing = editor.items[i] } }
                    Button("Add Media Folder", systemImage: "plus") {
                        let item = editor.add()
                        added = item.id
                        editing = item
                    }
                        .rowActionStyle()
                } header: {
                    Text("Media")
                } footer: {
                    Text("Where pictures and uploads go. The first is the default for new pictures; drag a handle to reorder.")
                }
                .listRowBackground(Palette.sunk)
            }
            if let waiting {
                Section {
                    WaitingDraftRow(
                        what: "the media settings", busy: busy, onPublish: { Task { await publish(waiting) } },
                        onDiscard: { Task { await discard() } })
                }
                .listRowBackground(Palette.sunk)
            }
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .pageTitle("Media")
        .leaveGuard(model, changed: editor.isChanged)
        .toolbar {
            PublishingSaveButton(
                busy: busy, disabled: !editor.isChanged || waiting != nil, help: "Save the media settings and publish them"
            ) { Task { await save() } }
        }
        .sheet(item: $editing) { item in
            MediaSheet(
                media: item.media, isNew: item.id == added,
                defaultWidth: editor.info?.defaultMaxWidth ?? 0,
                taken: editor.items.filter { $0.id != item.id }.map(\.media.name)
            ) { edited in
                if let i = editor.items.firstIndex(where: { $0.id == item.id }) {
                    if let edited {
                        editor.items[i].media = edited
                    } else if item.id == added {
                        editor.items.remove(at: i)
                    }
                }
                added = nil
                editing = nil
            }
        }
        .alert(
            "Remove \(removing?.media.name ?? "")?",
            isPresented: Binding(get: { removing != nil }, set: { if !$0 { removing = nil } })
        ) {
            Button("Remove", role: .destructive) {
                if let removing { editor.items.removeAll { $0.id == removing.id } }
                removing = nil
            }
            Button("Keep It", role: .cancel) { removing = nil }
        } message: {
            Text("The files stay where they are; only the setting is removed. A field that uses it must be changed first.")
        }
        .task(id: site) { await load() }
    }

    private func row(_ item: MediaEditor.Item, first: Bool) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            HStack(spacing: 6) {
                Text(item.media.name).foregroundStyle(Palette.text)
                if first { Text("Default").font(.caption).foregroundStyle(Palette.accent) }
            }
            Text(MediaEditor.place(item.media)).font(.caption).monospaced().foregroundStyle(Palette.muted)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    // MARK: Loading and saving

    private func load() async {
        do {
            editor.reset(try await model.client.mediaSettings(site))
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.mediaDraft)
            problem = nil
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func save() async {
        guard let info = editor.info else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            let media = editor.media
            try await SiteFiles.saveAndPublish(model, site, draft: SiteClient.mediaDraft, message: "Change the media settings") {
                author in try await model.client.saveMediaSettings(site, opened: info.opened, media: media, author: author)
            }
            await load()
        } catch let error as OmasivError where error.code == "stale" {
            problem = "The site's media settings changed since they were opened. They have been read again."
            await load()
        } catch {
            problem = AppModel.describe(error)
            waiting = await SiteFiles.waiting(model, site, draft: SiteClient.mediaDraft)
        }
    }

    private func publish(_ draft: Draft) async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.publish(
                site, draft: draft.name, message: "Change the media settings", expectTip: draft.tip,
                author: SitePostView.author(of: site, in: model))
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func discard() async {
        busy = true
        defer { busy = false }
        do {
            try await model.client.discardDraft(site, draft: SiteClient.mediaDraft)
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// One media target's settings (ADR 0202). Changes apply when Done is chosen.
private struct MediaSheet: View {
    let isNew: Bool
    let defaultWidth: Int
    let taken: [String]
    let onDone: (SchemaMedia?) -> Void

    @State private var media: SchemaMedia
    private let original: SchemaMedia

    init(
        media: SchemaMedia, isNew: Bool, defaultWidth: Int, taken: [String], onDone: @escaping (SchemaMedia?) -> Void
    ) {
        _media = State(initialValue: media)
        original = media
        self.isNew = isNew
        self.defaultWidth = defaultWidth
        self.taken = taken
        self.onDone = onDone
    }

    private var s3: Binding<SchemaS3> {
        Binding(get: { media.s3 ?? SchemaS3() }, set: { media.s3 = $0 })
    }

    /// Why Done is not allowed yet; nil when it is.
    private var missing: String? {
        let name = media.name.trimmingCharacters(in: .whitespaces)
        if name.isEmpty { return "Give it a name." }
        if taken.contains(name) { return "Another media folder is called \(name)." }
        if name.contains(where: { "*[]:".contains($0) }) { return "A name can't have * [ ] or :." }
        if media.storage == "s3" {
            if (media.s3?.bucket ?? "").isEmpty { return "Enter the bucket." }
            if (media.s3?.publicUrl ?? "").isEmpty { return "Enter the public address." }
        } else if media.input.trimmingCharacters(in: .whitespaces).isEmpty {
            return "Enter the folder."
        }
        return nil
    }

    var body: some View {
        Form {
            Section {
                TextField("Name", text: $media.name, prompt: Text("images")).autocorrectionDisabled()
                Picker("Stored in", selection: $media.storage) {
                    Text("The repository").tag("repo")
                    Text("Object storage").tag("s3")
                }
            } footer: {
                Text("Fields choose a media folder by this name.")
            }
            .listRowBackground(Palette.sunk)
            if media.storage == "s3" {
                Section {
                    CodeField("Bucket", text: s3.bucket)
                    CodeField("Public address", text: s3.publicUrl, prompt: "https://media.example.com")
                    CodeField("Endpoint", text: s3.endpoint, prompt: "https://….r2.cloudflarestorage.com")
                    CodeField("Folder in the bucket", text: s3.prefix, prompt: "{year}/{month}")
                } header: {
                    Text("Object storage")
                } footer: {
                    Text("The keys are the storage account's, under Settings › Services; the one whose endpoint matches is used.")
                }
                .listRowBackground(Palette.sunk)
            } else {
                Section {
                    CodeField("Folder", text: $media.input, prompt: "public/images")
                    CodeField("Public address", text: $media.output, prompt: "/images")
                } header: {
                    Text("In the repository")
                } footer: {
                    Text("The folder in the site, and the address it is served at.")
                }
                .listRowBackground(Palette.sunk)
            }
            Section {
                TextField(
                    "Largest width, pixels",
                    text: Binding(
                        get: { media.maxWidth == 0 ? "" : String(media.maxWidth) },
                        set: { media.maxWidth = Int($0.filter(\.isNumber)) ?? 0 }),
                    prompt: Text(defaultWidth > 0 ? "\(defaultWidth)" : "")
                )
            } footer: {
                Text("Pictures wider than this are made smaller when they are added.")
            }
            .listRowBackground(Palette.sunk)
            if let missing, media != original {
                Section { Text(missing).foregroundStyle(.orange) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 460)
        #endif
        .formSheet(
            title: isNew ? "New Media Folder" : media.name,
            state: FormSheetState(hasInput: media != original),
            onClose: { onDone(nil) },
            action: FormSheetAction(title: "Done", isEnabled: missing == nil) {
                media.name = media.name.trimmingCharacters(in: .whitespaces)
                if media.storage == "repo" { media.s3 = nil }
                // A target that is set here is configured, no longer a guess.
                media.inferred = false
                onDone(media)
            })
    }
}
