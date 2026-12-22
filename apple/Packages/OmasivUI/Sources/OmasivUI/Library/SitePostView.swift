import OmasivEditor
import OmasivKit
import SwiftUI

/// A post of one of the user's sites: its text in the editor, its title as the first heading and its fields in an
/// inspector, saved to its draft as they change (ADR 0172, 0179). A post the core keeps read-only is only read.
struct SitePostView: View {
    let model: AppModel
    let siteID: String
    /// The post's file; empty for a new post of `collection` (ADR 0184).
    let path: String
    let address: String
    /// The collection a new post goes in.
    var collection = ""

    @State private var entry: Entry?
    @State private var draft: PostDraft?
    @State private var problem: String?
    @State private var showsFields = false
    @State private var editor = MarkdownEditorController()
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL
    @Environment(\.scenePhase) private var scenePhase

    private var site: Site? { model.sites.first { $0.id.uuidString == siteID } }
    private var web: URL? { SavedRow.webURL(address) }

    var body: some View {
        Group {
            if let draft {
                VStack(alignment: .leading, spacing: 0) {
                    if draft.title != nil { titleField(draft) }
                    MarkdownEditor(
                        text: Binding(get: { draft.text }, set: { draft.text = $0 }), prompt: "Start writing…",
                        theme: .app(model.appearance, size: typeSize), controller: editor,
                        bar: [.mac, .iPad].contains(layoutTarget) ? .top : .keyboard)
                    .modifier(SoftEdges())
                }
                .inspector(isPresented: $showsFields) {
                    PostFieldsView(draft: draft).inspectorColumnWidth(min: 260, ideal: 320, max: 420)
                }
                .safeAreaInset(edge: .bottom, spacing: 0) { status(draft) }
                .background(Palette.page.ignoresSafeArea())
                .onDisappear { Task { await draft.flush() } }
                // Leaving the app saves what is waiting, so nothing typed is lost if it is closed.
                .onChange(of: scenePhase) { _, phase in
                    if phase != .active { Task { await draft.flush() } }
                }
            } else if let entry {
                // A read-only post: the title is the text's first heading (ADR 0178).
                NotePreview(
                    note: NoteContent(body: Self.withTitle(entry)), isScratchpad: false,
                    reading: model.appearance.reading, onOpen: { _ in })
                .modifier(SoftEdges())
            } else if let problem {
                ContentUnavailableView(
                    "The post can't be opened", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        // The post's own heading is the title; the bar shows none, so it is not said twice.
        .navigationTitle("")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
            // The system's glass bar over the text, not the page's flat colour from the screens above.
            .toolbarBackground(.automatic, for: .navigationBar)
        #endif
        .toolbar {
            if let draft {
                ToolbarItem(placement: .primaryAction) {
                    Button("Fields", systemImage: "slider.horizontal.3") { showsFields.toggle() }
                        .help("Fields")
                        .disabled(draft.fields.isEmpty)
                }
            }
            if let web {
                ToolbarItem(placement: .primaryAction) {
                    Button("Open on the Web", systemImage: "safari") { openURL(web) }.help("Open on the Web")
                }
            }
        }
        .task(id: path) { await load() }
    }

    /// The text with the title as its first `#` heading, unless the text already starts with one.
    static func withTitle(_ entry: Entry) -> String {
        let body = entry.body.drop { $0.isNewline || $0 == " " }
        if body.hasPrefix("# ") { return String(body) }
        return "# " + title(entry) + "\n\n" + body
    }

    private func load() async {
        guard let site else {
            problem = "Its site is no longer on this device."
            return
        }
        if path.isEmpty { return await startNew(site) }
        do {
            let entry = try await model.client.entry(site, path: path)
            self.entry = entry
            guard !entry.readOnly, entry.pending != "delete" else { return }
            let fields = (try? await model.client.definitions(site))?.first { $0.name == entry.ref.collection }?.fields ?? []
            let author = author(of: site)
            let client = model.client
            draft = PostDraft(entry: entry, fields: fields) { path, base, fieldsJSON, deleteJSON, body in
                try await client.saveEntry(
                    site, collection: entry.ref.collection, path: path, base: base, fieldsJSON: fieldsJSON,
                    deleteJSON: deleteJSON, body: body, author: author)
            }
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// A blank post of the collection, made on its first save (ADR 0184).
    private func startNew(_ site: Site) async {
        let fields = (try? await model.client.definitions(site))?.first { $0.name == collection }?.fields ?? []
        let blank = Entry(
            ref: EntryRef(collection: collection, path: ""), slug: "", fieldsJSON: "{}", keys: [], body: "",
            format: "yaml-frontmatter", source: "draft", base: "", readOnly: false, readOnlyReason: "", pending: "")
        let author = author(of: site)
        let client = model.client
        let collection = collection
        entry = blank
        draft = PostDraft(
            entry: blank, fields: fields,
            create: { slug, fieldsJSON, body in
                try await client.newEntry(
                    site, collection: collection, slug: slug, fieldsJSON: fieldsJSON, body: body, author: author)
            },
            save: { path, base, fieldsJSON, deleteJSON, body in
                try await client.saveEntry(
                    site, collection: collection, path: path, base: base, fieldsJSON: fieldsJSON,
                    deleteJSON: deleteJSON, body: body, author: author)
            })
    }

    /// The title field, above the text as a note's is (ADR 0179).
    private func titleField(_ draft: PostDraft) -> some View {
        TextField(
            "Title", text: Binding(get: { draft.title ?? "" }, set: { draft.title = $0 }),
            prompt: Text("Untitled").foregroundStyle(.secondary)
        )
        .labelsHidden()
        .textFieldStyle(.plain)
        .font(.title.weight(.bold))
        .foregroundStyle(Palette.text)
        .submitLabel(.next)
        .onSubmit { editor.focus() }
        .padding(.horizontal, MarkdownEditor.sideMargin)
        .padding(.top, 12)
        .frame(maxWidth: model.appearance.reading.width.points + 2 * MarkdownEditor.sideMargin, alignment: .leading)
        .frame(maxWidth: .infinity)
    }

    /// Whether the edits are in the draft yet, at the foot of the page.
    private func status(_ draft: PostDraft) -> some View {
        Group {
            switch draft.state {
            case .unsaved:
                Text(draft.isNew && !draft.canCreate ? "Give the post a title to save it" : "Not saved yet")
            case .saving: Text("Saving…")
            case .saved:
                if let at = draft.savedAt {
                    Text("Saved to the draft at \(at.formatted(date: .omitted, time: .shortened))")
                } else {
                    Text(draft.entry.source == "draft" ? "Draft" : "Published")
                }
            case .refused(let why): Text(why).foregroundStyle(Palette.red)
            }
        }
        .font(.footnote)
        .foregroundStyle(Palette.muted)
        .frame(maxWidth: .infinity, alignment: .trailing)
        .padding(.horizontal, 20)
        .padding(.vertical, 6)
    }

    /// Who a change is by: the site's account's author, else its username (ADR 0179).
    private func author(of site: Site) -> (name: String, email: String) { Self.author(of: site, in: model) }

    /// Who a change to a site is by: its account's author, else its username (ADR 0179).
    static func author(of site: Site, in model: AppModel) -> (name: String, email: String) {
        let account = model.accounts.first { $0.id == site.accountID }
        let name = account?.authorName.trimmed ?? ""
        return (name.isEmpty ? (account?.username ?? "") : name, account?.authorEmail.trimmed ?? "")
    }

    /// The post's title field, or its slug.
    static func title(_ entry: Entry) -> String {
        let title = (fields(entry)["title"] as? String)?.trimmed ?? ""
        return title.isEmpty ? entry.slug : title
    }

    private static func fields(_ entry: Entry) -> [String: Any] {
        (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
    }
}

/// The text fades away at its top and bottom edges as it scrolls past them. The system's soft edge draws only under a
/// bar, and this page has none.
private struct SoftEdges: ViewModifier {
    private let fade: CGFloat = 36

    func body(content: Content) -> some View {
        content.mask {
            VStack(spacing: 0) {
                LinearGradient(colors: [.clear, .black], startPoint: .top, endPoint: .bottom).frame(height: fade)
                Color.black
                LinearGradient(colors: [.black, .clear], startPoint: .top, endPoint: .bottom).frame(height: fade)
            }
            .ignoresSafeArea()
        }
    }
}
