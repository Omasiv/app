import OmasivKit
import SwiftUI

/// Renames a post, or copies it, under a name the person gives (ADR 0222). Both start a draft, which then opens.
struct PostNameSheet: View {
    enum Kind: String, Identifiable {
        case rename, duplicate
        var id: Self { self }
    }

    let model: AppModel
    let site: Site
    let kind: Kind
    let entry: Entry
    let draft: PostDraft
    let author: (name: String, email: String)
    /// Opens the renamed post or the copy, by its file.
    let onDone: (String) -> Void

    @Environment(\.dismiss) private var dismiss
    @State private var name: String
    @State private var target: String
    @State private var collections: [OmasivKit.Collection] = []
    @State private var problem: String?
    @State private var busy = false
    private let startingName: String

    init(
        model: AppModel, site: Site, kind: Kind, entry: Entry, draft: PostDraft, author: (name: String, email: String),
        onDone: @escaping (String) -> Void
    ) {
        self.model = model
        self.site = site
        self.kind = kind
        self.entry = entry
        self.draft = draft
        self.author = author
        self.onDone = onDone
        startingName = Self.startingName(kind, slug: draft.entry.slug, path: draft.path)
        _name = State(initialValue: startingName)
        _target = State(initialValue: entry.ref.collection)
    }

    /// The post's name; a copy's says so. A post made since it was opened has its name in its path only.
    static func startingName(_ kind: Kind, slug: String, path: String) -> String {
        var name = slug
        if name.isEmpty {
            let file = URL(fileURLWithPath: path).deletingPathExtension()
            name = file.lastPathComponent.replacing(/^\d{4}-\d{2}-\d{2}-/, with: "")
        }
        return kind == .duplicate ? name + "-copy" : name
    }

    /// A name with letters or digits in it; a rename also needs something to have changed.
    static func canGo(_ kind: Kind, name: String, from old: String, movesCollection: Bool) -> Bool {
        let slug = PostDraft.slug(name)
        guard !slug.isEmpty else { return false }
        return kind == .duplicate || movesCollection || slug != old
    }

    private var moves: Bool { target != entry.ref.collection }

    var body: some View {
        Form {
            Group {
                Section {
                    TextField("Name", text: $name)
                        .autocorrectionDisabled()
                        #if os(iOS)
                            .textInputAutocapitalization(.never)
                        #endif
                    if kind == .rename, collections.count > 1 {
                        Picker("Collection", selection: $target) {
                            ForEach(collections, id: \.name) { Text($0.label.isEmpty ? $0.name : $0.label).tag($0.name) }
                        }
                    }
                } footer: {
                    Text(footer).foregroundStyle(Palette.muted)
                }
                if let problem {
                    Section { Text(problem).foregroundStyle(Palette.red) }
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .disabled(busy)
        .formSheet(
            title: kind == .rename ? "Rename or Move" : "Duplicate",
            state: FormSheetState(hasInput: name != startingName || moves, isSaving: busy), height: .half,
            action: FormSheetAction(
                title: kind == .duplicate ? "Duplicate" : moves ? "Move" : "Rename",
                isEnabled: Self.canGo(kind, name: name, from: startingName, movesCollection: moves), isRunning: busy
            ) { Task { await go() } })
        .task {
            guard kind == .rename else { return }
            collections = (try? await model.client.collections(site)) ?? []
        }
    }

    private var footer: String {
        switch kind {
        case .duplicate:
            "The copy is a draft with this post's text and fields. It has its own cross-posts."
        case .rename:
            (moves ? "The file is named the way that collection names its posts. " : "")
                + "This is a draft until you publish it. The post's address usually changes, and links to the old one aren't updated or redirected."
        }
    }

    private func go() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            await draft.settle()
            // The copy and the rename read the draft, so they would miss what could not be saved.
            guard !draft.hasUnsaved else {
                throw OmasivError(code: "invalid", message: "The post has changes that aren't saved. Save them first.")
            }
            let (collection, slug) = (entry.ref.collection, PostDraft.slug(name))
            let saved =
                switch kind {
                case .rename:
                    try await model.client.moveEntry(
                        site, collection: collection, path: draft.path, to: target, name: slug, base: draft.base,
                        author: author)
                case .duplicate:
                    try await model.client.duplicateEntry(
                        site, collection: collection, path: draft.path, name: slug, author: author)
                }
            dismiss()
            onDone(saved.path)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
