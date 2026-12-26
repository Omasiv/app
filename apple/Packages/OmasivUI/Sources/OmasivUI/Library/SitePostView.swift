import OmasivEditor
import OmasivKit
import SwiftUI

/// A post of one of the user's sites: its text in the editor, its title as the first heading and its fields in an
/// inspector, saved to its draft as they change (ADR 0172, 0179). A post the core keeps read-only is only read. On the
/// Mac and the iPad the sidebar becomes the post's (ADR 0185) and the bar publishes it (ADR 0186); the phone has a sheet
/// and a shorter bar (ADR 0215).
struct SitePostView: View {
    let model: AppModel
    let siteID: String
    /// The post's file; empty for a new post of `collection` (ADR 0184).
    let path: String
    let address: String
    /// The collection a new post goes in.
    var collection = ""
    /// Opens another post of the site, from a link to this one.
    var onOpenPost: ((String) -> Void)?

    @State private var entry: Entry?
    @State private var draft: PostDraft?
    @State private var problem: String?
    @State private var showsFields = false
    /// The phone's sheet with the sidebar's views (ADR 0205) and the fields (ADR 0215).
    @State private var showsPost = false
    @State private var editor = MarkdownEditorController()
    @State private var panel: PostPanel?
    @State private var asking: Ask?
    @State private var crossPublish: CrossPublishRequest?
    /// The post also changed on the site, and a version has to be chosen (ADR 0220).
    @State private var choosing: DraftVersionsRequest?
    /// Rename or Duplicate, and History (ADR 0222).
    @State private var naming: PostNameSheet.Kind?
    @State private var showsHistory = false
    /// Another post is opening in this one's place, so this one is not read again.
    @State private var isLeaving = false
    @State private var isWorking = false
    @State private var actionProblem: String?
    /// The picture chooser is open (ADR 0189).
    @State private var choosingPicture = false
    /// Focus mode, as Pressroom's (ADR 0188).
    @State private var isFocusing = false
    @Environment(\.postSidebar) private var postSidebar
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL
    @Environment(\.scenePhase) private var scenePhase

    private var site: Site? { model.sites.first { $0.id.uuidString == siteID } }
    /// The Mac and the iPad: the post's sidebar and the full bar.
    private var isSplit: Bool { [.mac, .iPad].contains(layoutTarget) }

    /// A question the bar asks before it acts.
    enum Ask: Identifiable {
        case publish, discard, delete, keep
        var id: Self { self }
    }
    private var web: URL? { SavedRow.webURL(address) }

    var body: some View {
        // A container, not a Group: a Group gives its modifiers to each child, so its `onDisappear` would fire when the
        // spinner gives way to the editor, and hide the post's sidebar it had just shown.
        ZStack {
            if let draft {
                VStack(alignment: .leading, spacing: 0) {
                    Group {
                        if draft.title != nil { titleField(draft) }
                        // Under the title, as a note's details are.
                        if !isSplit { phoneState(draft) }
                    }
                    .opacity(isFocusing ? 0.32 : 1)
                    .animation(.easeOut(duration: 0.2), value: isFocusing)
                    MarkdownEditor(
                        text: Binding(get: { draft.text }, set: { draft.text = $0 }), prompt: "Start writing…",
                        theme: theme, controller: editor,
                        bar: isSplit ? .window : .keyboard,
                        actions: isSplit
                            ? []
                            : [EditorAction("Add a picture", symbol: "photo", needsSelection: false) { choosingPicture = true }],
                        // Clear of the soft edge's fade, so the first line is read in full.
                        inset: isSplit ? SoftEdges.fade : 8)
                    .modifier(SoftEdges(isOn: isSplit))
                }
                .background(Palette.page.ignoresSafeArea())
                .modifier(SplitChrome(isOn: isSplit, showsFields: $showsFields, draft: draft) { status(draft) })
                .onChange(of: draft.savedAt) { Task { await panel?.refresh(client: model.client) } }
                .onDisappear { Task { await draft.flush() } }
                // Leaving the app saves what is waiting, so nothing typed is lost if it is closed.
                .onChange(of: scenePhase) { _, phase in
                    if phase != .active { Task { await draft.flush() } }
                }
            } else if let entry {
                VStack(spacing: 0) {
                // A read-only post: the title is the text's first heading (ADR 0178).
                if entry.pending == "delete" {
                    Text("This post is deleted from the site when you publish the deletion.")
                        .font(.callout).foregroundStyle(Palette.text)
                        .frame(maxWidth: .infinity).padding(10).background(Palette.sunk)
                }
                NotePreview(
                    note: NoteContent(body: Self.withTitle(entry)), isScratchpad: false,
                    reading: model.appearance.reading, onOpen: { _ in })
                .modifier(SoftEdges(isOn: isSplit))
                }
            } else if let problem {
                ContentUnavailableView(
                    "The post can't be opened", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .background(Palette.page.ignoresSafeArea())
        // The post's own heading is the title; the bar shows none, so it is not said twice.
        .navigationTitle("")
        #if os(macOS)
            // The page's own colour under the bar; nothing scrolls under it here, so the window's grey would show.
            .toolbarBackground(.hidden, for: .windowToolbar)
        #endif
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
            // The system's glass bar over the text, not the page's flat colour from the screens above.
            .toolbarBackground(.automatic, for: .navigationBar)
        #endif
        .toolbar {
            // The bar's buttons go in focus mode; only the way out stays.
            if !isFocusing {
                if isSplit { splitBar } else { phoneBar }
            }
        }
        .alert(item: $asking) { ask in alert(ask) }
        .sheet(isPresented: $showsPost) {
            if let panel {
                PostSidebar(panel: panel, onJump: { showsPost = false }, isSheet: true)
                    .padding(.top, 8)
                    .formSheet(title: "Post", closeTitle: "Done", onClose: { showsPost = false })
            }
        }
        .sheet(item: $crossPublish) { request in
            if let site {
                CrossPublishSheet(model: model, site: site, request: request, author: author(of: site)) { published in
                    crossPublish = nil
                    if published {
                        Task {
                            await open(site, path: request.path)
                            connectPanel(site)
                        }
                    }
                }
            }
        }
        .sheet(item: $choosing) { request in
            if let site {
                DraftVersionsSheet(model: model, site: site, draft: request.draft, found: request.found) { _ in
                    Task {
                        await open(site, path: draft?.path.isEmpty == false ? draft!.path : path)
                        connectPanel(site)
                    }
                }
            }
        }
        .sheet(item: $naming) { kind in
            if let site, let entry, let draft {
                PostNameSheet(model: model, site: site, kind: kind, entry: entry, draft: draft, author: author(of: site)) {
                    leave(for: $0)
                }
            }
        }
        .sheet(isPresented: $showsHistory) {
            if let site, let entry {
                PostHistorySheet(model: model, site: site, entry: entry, draft: draft, author: author(of: site)) {
                    Task {
                        await open(site, path: draft?.path ?? path)
                        connectPanel(site)
                    }
                }
            }
        }
        // A sync may have brought another version of the post.
        .onChange(of: site.flatMap { model.siteSyncs[$0.id]?.syncedAt }) { Task { await readAfterSync() } }
        .alert(
            "That didn't work", isPresented: Binding(get: { actionProblem != nil }, set: { if !$0 { actionProblem = nil } })
        ) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(actionProblem ?? "")
        }
        .onDisappear {
            if let panel { postSidebar.hide(panel) }
            if isFocusing { postSidebar.fold(false) }
        }
        .overlay(alignment: .top) { if isFocusing { focusPill } }
        .onChange(of: isFocusing) { _, on in
            editor.isFocusing = on
            postSidebar.fold(on)
            if on { showsFields = false }
            editor.focus()
        }
        .onAppear {
            editor.onEscape = { isFocusing = false }
            // Pictures pasted or dropped into the text, or chosen from the `/` menu (ADR 0189).
            editor.onPicture = { data in Task { await addPicture(data, name: "picture") } }
            editor.slashActions = [.picture]
            editor.onSlashAction = { command in if command == .picture { choosingPicture = true } }
        }
        .modifier(PostPictureChooser(isPresented: $choosingPicture, isSplit: isSplit) { data, name in
            Task { await addPicture(data, name: name) }
        })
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
        if path.isEmpty {
            await startNew(site)
        } else {
            await open(site, path: path)
        }
        connectPanel(site)
    }

    /// The post's panel, with the post as it is now: the sidebar on the Mac and the iPad, a sheet on the phone (ADR 0205).
    private func connectPanel(_ site: Site) {
        let panel = self.panel ?? PostPanel(site: site, editor: editor)
        panel.draft = draft
        panel.entry = entry
        // A post that is no longer edited has no fields to show.
        if panel.view == .fields, draft == nil { panel.view = .outline }
        panel.showFields = {
            if isSplit { showsFields = true } else { panel.view = .fields }
        }
        // On the phone these leave the post's sheet first.
        panel.openPost = { path in
            showsPost = false
            onOpenPost?(path)
        }
        panel.postTo = { preview in
            guard let entry else { return }
            showsPost = false
            crossPublish = CrossPublishRequest(
                draft: nil, collection: entry.ref.collection, path: entry.ref.path,
                title: panel.title, previews: [preview])
        }
        panel.recordWaiting = { [model] in
            guard let entry = panel.entry ?? panel.draft?.entry else { return nil }
            return model.recordsWaiting[AppModel.recordKey(site, entry.ref.path)]
        }
        panel.chooseStandardSite = { change in
            guard let entry else { return }
            guard let signIn = await model.blueskySignIn() else {
                throw OmasivError(
                    code: "signedOut", message: "Sign in to Bluesky under Settings: Standard.site publishes from that account.")
            }
            let out = try await model.client.chooseStandardSite(
                site, session: signIn.session, collection: entry.ref.collection, path: entry.ref.path, change: change,
                author: author(of: site))
            if let v = out.value {
                await model.keepBlueskySession(signIn.account, metadata: v.metadata, credentials: v.credentials)
                if out.error == nil {
                    model.recordsWaiting[AppModel.recordKey(site, entry.ref.path)] =
                        change == .exclude ? nil : AppModel.recordWaiting(v.outcome)
                }
            }
            if let error = out.error { throw error }
            // Left out, but the record is still there (ADR 0210): say so, rather than look done.
            if change == .exclude, let o = out.value?.outcome, o.state == "pending" {
                throw OmasivError(
                    code: "pending",
                    message: "Left out, but its Standard.site record could not be deleted: \(o.detail)")
            }
        }
        panel.mark = { preview, change in
            guard let entry else { return }
            try await model.client.crossPostMark(
                site, collection: entry.ref.collection, path: entry.ref.path, dest: preview.dest, change: change,
                author: author(of: site))
        }
        self.panel = panel
        if isSplit { postSidebar.show(panel) }
        Task { await panel.refresh(client: model.client) }
    }

    private func open(_ site: Site, path: String) async {
        draft = nil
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
            if let draft { model.postOpened(draft, of: site) }
        } catch {
            // Gone, as a discarded copy is: its old text is not shown as if it were there.
            entry = nil
            problem = AppModel.describe(error)
        }
    }

    /// Reads the post again when a sync changed it. One that is being typed in is left alone.
    private func readAfterSync() async {
        guard let site, let entry, !(draft?.isNew ?? false), draft.map({ $0.state == .saved }) ?? true else { return }
        let path = draft?.path ?? entry.ref.path
        guard let now = try? await model.client.entry(site, path: path), now.base != draft?.base ?? entry.base,
            draft.map({ $0.state == .saved }) ?? true
        else { return }
        await open(site, path: path)
        connectPanel(site)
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
        if let draft { model.postOpened(draft, of: site) }
    }

    /// The title field, above the text as a note's is (ADR 0179).
    private func titleField(_ draft: PostDraft) -> some View {
        TextField(
            "Title", text: Binding(get: { draft.title ?? "" }, set: { draft.title = $0 }),
            prompt: Text("Untitled").foregroundStyle(.secondary)
        )
        .labelsHidden()
        .textFieldStyle(.plain)
        .font(isSplit ? .system(size: 30, weight: .semibold) : .title.weight(.bold))
        .foregroundStyle(Palette.text)
        .submitLabel(.next)
        .onSubmit { editor.focus() }
        .padding(.top, isSplit ? 36 : 12)
        .padding(.bottom, isSplit ? 10 : 0)
        // A hairline under the title, as Craft's page has (ADR 0185).
        .overlay(alignment: .bottom) { if isSplit { Divider() } }
        .padding(.horizontal, MarkdownEditor.sideMargin)
        // The same column as the text, so the title starts where the text does.
        .frame(maxWidth: theme.column + 2 * MarkdownEditor.sideMargin, alignment: .leading)
        .frame(maxWidth: .infinity)
    }

    private var theme: EditorTheme { .app(model.appearance, size: typeSize) }

    /// Whether the edits are in the draft yet, on the phone: where a note has its date and tags.
    private func phoneState(_ draft: PostDraft) -> some View {
        saveState(draft)
            .font(.subheadline)
            .foregroundStyle(Palette.muted)
            .padding(.top, 4)
            .padding(.horizontal, MarkdownEditor.sideMargin)
            .frame(maxWidth: theme.column + 2 * MarkdownEditor.sideMargin, alignment: .leading)
            .frame(maxWidth: .infinity)
    }

    /// The words and reading time, and whether the edits are in the draft yet, at the foot of the page on the Mac and the
    /// iPad, as Pressroom's foot had them.
    private func status(_ draft: PostDraft) -> some View {
        HStack {
            Text(PostOutline.stats(draft.text))
            if isFocusing { Text("· Focus mode") }
            Spacer()
            saveState(draft)
        }
        .font(.footnote)
        .foregroundStyle(Palette.muted)
        .padding(.horizontal, 20)
        .padding(.vertical, 6)
    }

    private func saveState(_ draft: PostDraft) -> some View {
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
    }

    /// Focus mode's way out, as Pressroom's pill: what it is and Exit, also with Escape or ⇧⌘F.
    private var focusPill: some View {
        HStack(spacing: 10) {
            Text("Focus mode").font(.callout.weight(.medium)).foregroundStyle(Palette.text)
            Button {
                isFocusing = false
            } label: {
                Text("Exit").padding(.horizontal, 4)
            }
            .pillStyle()
            .keyboardShortcut("f", modifiers: [.command, .shift])
            .help("Leave focus mode (Esc)")
        }
        .padding(.leading, 14)
        .padding(.trailing, 4)
        .padding(.vertical, 4)
        .modifier(GlassCapsule())
        .padding(.top, 8)
        .transition(.move(edge: .top).combined(with: .opacity))
    }

    // MARK: Pictures (ADR 0189)

    /// Adds a picture to the post's draft where the cursor is: a placeholder line at once, the picture's line once it
    /// is in the draft, or nothing if it could not be added.
    private func addPicture(_ data: Data, name: String) async {
        guard let site, let draft, let entry else { return }
        let placeholder = NotePictures.placeholder()
        if !editor.insertBlock(placeholder) { draft.text += (draft.text.hasSuffix("\n") ? "" : "\n\n") + placeholder + "\n" }
        var line = ""
        do {
            let author = author(of: site)
            let client = model.client
            var url = ""
            let storage = await model.storageIdentities(for: try await client.mediaSettings(site).media)
            try await draft.write { path, base in
                let added = try await client.addPicture(
                    site, storage: storage, collection: entry.ref.collection, path: path, base: base, data: data, name: name,
                    author: author)
                url = added.ref.url
                return added.rev
            }
            line = PostPictures.markdown(url: url, name: name)
        } catch {
            actionProblem = AppModel.describe(error)
        }
        if !editor.replace(placeholder, with: line) {
            draft.text = NotePictures.swap(placeholder, with: line, in: draft.text)
        }
    }

    // MARK: The bar (ADR 0186)

    private var hasDraft: Bool {
        guard let entry else { return false }
        if let draft { return !draft.isNew && (entry.source == "draft" || draft.savedAt != nil) }
        return entry.source == "draft" || entry.pending == "delete"
    }
    private var pending: String { entry?.pending ?? "" }

    /// With nothing to publish the main pill would only take room.
    private var hasMainAction: Bool { PostActions.main(hasDraft: hasDraft, pending: pending) != .publish(enabled: false) }

    /// The one main pill, shown while there is something to publish: Publish, or Publish Deletion when a draft deletes the
    /// post.
    @ViewBuilder
    private var mainAction: some View {
        switch PostActions.main(hasDraft: hasDraft, pending: pending) {
        case .publish:
            Button {
                startPublish()
            } label: {
                BarActionLabel(title: "Publish", symbol: "arrow.up")
            }
            .prominentActionStyle()
            .disabled(isWorking)
            .help("Publish this post (⇧⌘P)")
            .keyboardShortcut("p", modifiers: [.command, .shift])
        case .publishDeletion:
            Button(role: .destructive) {
                asking = .publish
            } label: {
                BarActionLabel(title: "Publish Deletion", symbol: "trash")
            }
            .prominentActionStyle()
            .tint(Palette.red)
            .disabled(isWorking)
        }
    }

    /// The ⋯ menu. On the phone it also has what the wider bar shows beside it.
    private var moreMenu: some View {
        Menu {
            if !isSplit {
                ReadingButton(model: model, onProblem: { actionProblem = $0 })
            }
            if draft != nil {
                Button("Focus Mode", systemImage: "scope") { isFocusing = true }
                    .keyboardShortcut("f", modifiers: [.command, .shift])
                Divider()
            }
            if let entry, !(draft?.isNew ?? false), !entry.ref.path.isEmpty || draft != nil {
                Button("History…", systemImage: "clock.arrow.circlepath") { showsHistory = true }
                if draft != nil {
                    // The core renames the published post, so its draft goes first.
                    Button("Rename or Move…", systemImage: "pencil") { naming = .rename }.disabled(hasDraft)
                    Button("Duplicate…", systemImage: "plus.square.on.square") { naming = .duplicate }
                }
                Divider()
            }
            if !isSplit, pending == "delete" {
                Button("Keep the Post", systemImage: "arrow.uturn.backward") { asking = .keep }
            }
            if PostActions.canDiscard(hasDraft: hasDraft, pending: pending) {
                Button("Discard Draft", systemImage: "arrow.uturn.backward") { asking = .discard }
            }
            if PostActions.canDelete(hasDraft: hasDraft, pending: pending, isNew: draft?.isNew ?? false) {
                Button("Delete…", systemImage: "trash", role: .destructive) { asking = .delete }
            }
            if let web {
                Button("Open on the Web", systemImage: "safari") { openURL(web) }
            }
        } label: {
            Label("More", systemImage: "ellipsis")
        }
        .menuIndicator(.hidden)
        .help("More")
        .disabled(isWorking)
    }

    /// The phone's bar (ADR 0215): the main action while there is something to publish, the post's sheet and the ⋯ menu.
    @ToolbarContentBuilder
    private var phoneBar: some ToolbarContent {
        if hasMainAction {
            ToolbarItem(placement: .primaryAction) { mainAction }
        }
        ToolbarItemGroup(placement: .primaryAction) {
            Button("Post Details", systemImage: "list.bullet.rectangle") { showsPost = true }
                .help("Outline, Checklist, Links, Posts and Fields")
                .disabled(panel == nil || isWorking)
            moreMenu
        }
    }

    @ToolbarContentBuilder
    private var splitBar: some ToolbarContent {
        if hasMainAction {
            ToolbarItem(placement: .primaryAction) {
                HStack {
                    if pending == "delete" {
                        Button("Keep the Post") { asking = .keep }.disabled(isWorking)
                    }
                    mainAction
                }
            }
        }
        ToolbarItem(placement: .primaryAction) { moreMenu }
        ToolbarItemGroup(placement: .primaryAction) {
            ReadingButton(model: model)
            if let draft {
                Button("Fields", systemImage: "slider.horizontal.3") { showsFields.toggle() }
                    .help("Fields")
                    .disabled(draft.fields.isEmpty)
            }
        }
    }

    private func alert(_ ask: Ask) -> Alert {
        let title = panel?.title ?? entry.map(Self.title) ?? "this post"
        switch ask {
        case .publish:
            return Alert(
                title: Text(pending == "delete" ? "Publish the deletion of “\(title)”?" : "Publish “\(title)”?"),
                message: Text(
                    pending == "delete"
                        ? "It is taken off the site when the host builds it." : "It goes on the site when the host builds it."),
                primaryButton: pending == "delete"
                    ? .destructive(Text("Publish Deletion")) { act(keepsTyping: true) { try await publish($0) } }
                    : .default(Text("Publish")) { act(keepsTyping: true) { try await publish($0) } },
                secondaryButton: .cancel())
        case .discard, .keep:
            return Alert(
                title: Text(ask == .keep ? "Keep “\(title)”?" : "Discard this draft?"),
                message: Text(
                    ask == .keep
                        ? "The draft that deletes it is discarded." : "Its changes are deleted for every device."),
                primaryButton: .destructive(Text(ask == .keep ? "Keep the Post" : "Discard Draft")) {
                    act { try await discard($0) }
                },
                secondaryButton: .cancel())
        case .delete:
            return Alert(
                title: Text("Delete “\(title)”?"),
                message: Text("A draft deletes it. Publish the deletion to take it off the site."),
                primaryButton: .destructive(Text("Delete")) { act { try await delete($0) } },
                secondaryButton: .cancel())
        }
    }

    /// Runs a bar action on the site, then reads the post again.
    /// - Parameter keepsTyping: does not read it over text that could not be saved, whose state says why (ADR 0221).
    private func act(keepsTyping: Bool = false, _ run: @escaping (Site) async throws -> Void) {
        guard let site else { return }
        Task {
            isWorking = true
            defer { isWorking = false }
            do {
                await draft?.settle()
                try await run(site)
            } catch {
                actionProblem = AppModel.describe(error)
            }
            if isLeaving || keepsTyping && draft?.hasUnsaved == true { return }
            await open(site, path: draft?.path.isEmpty == false ? draft!.path : path)
            connectPanel(site)
        }
    }

    /// The draft that holds this post's changes.
    private func ownDraft(_ site: Site) async throws -> Draft {
        let target = draft?.path.isEmpty == false ? draft!.path : path
        guard let found = try await model.client.drafts(site).first(where: { $0.touched.contains(target) }) else {
            throw OmasivError(code: "notFound", message: "This post has no draft to change.")
        }
        return found
    }

    /// Publish: the sheet with the entry's cross-posts when its collection posts anywhere, else the plain alert
    /// (ADR 0199). Previews that cannot be read leave the alert, with the reason.
    private func startPublish() {
        guard let site, let entry else {
            asking = .publish
            return
        }
        Task {
            isWorking = true
            defer { isWorking = false }
            await draft?.settle()
            do {
                let d = try await ownDraft(site)
                let target = draft?.path.isEmpty == false ? draft!.path : entry.ref.path
                let previews = try await model.client.crossPostPreviews(
                    site, draft: d.name, collection: entry.ref.collection, path: target)
                if previews.isEmpty {
                    asking = .publish
                } else {
                    crossPublish = CrossPublishRequest(
                        draft: d, collection: entry.ref.collection, path: target,
                        title: panel?.title ?? Self.title(entry), previews: previews)
                }
            } catch {
                actionProblem = "The cross-posts could not be read: \(AppModel.describe(error))"
                asking = .publish
            }
        }
    }

    private func publish(_ site: Site) async throws {
        let d = try await ownDraft(site)
        do {
            try await model.publishPost(site, draft: d.name, expectTip: d.tip, author: author(of: site))
        } catch let error as OmasivError where error.versionsToChoose != nil {
            choosing = DraftVersionsRequest(draft: d, found: error.versionsToChoose ?? [])
        }
    }

    private func discard(_ site: Site) async throws {
        let found = try await ownDraft(site)
        try await model.client.discardDraft(site, draft: found.name)
        // A discarded rename leaves no post at the new place: the old one opens again (ADR 0222).
        let target = draft?.path.isEmpty == false ? draft!.path : path
        guard let old = PostActions.renamedFrom(found.touched, path: target),
            (try? await model.client.entry(site, path: target)) == nil,
            (try? await model.client.entry(site, path: old)) != nil
        else { return }
        leave(for: old)
    }

    /// Opens another post of the site in this one's place.
    private func leave(for path: String) {
        guard let onOpenPost else { return }
        isLeaving = true
        onOpenPost(path)
    }

    private func delete(_ site: Site) async throws {
        guard let entry else { return }
        _ = try await model.client.deleteEntry(
            site, collection: entry.ref.collection, path: entry.ref.path, base: entry.base, author: author(of: site))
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

    static func fields(_ entry: Entry) -> [String: Any] {
        (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
    }
}

/// Asks for pictures for the text: files on the Mac and the iPad (ADR 0189); on the phone the photo library, the camera or
/// a file, as the Library does (ADR 0215).
private struct PostPictureChooser: ViewModifier {
    @Binding var isPresented: Bool
    let isSplit: Bool
    let picked: (_ data: Data, _ name: String) -> Void
    @State private var source: PictureSource?

    @ViewBuilder
    func body(content: Content) -> some View {
        if isSplit {
            content.fileImporter(
                isPresented: $isPresented, allowedContentTypes: [.image], allowsMultipleSelection: true
            ) { result in
                guard case .success(let urls) = result else { return }
                for url in urls {
                    let open = url.startAccessingSecurityScopedResource()
                    let data = try? Data(contentsOf: url)
                    if open { url.stopAccessingSecurityScopedResource() }
                    if let data { picked(data, url.lastPathComponent) }
                }
            }
        } else {
            content
                .confirmationDialog("Add a picture", isPresented: $isPresented) {
                    ForEach(PictureSource.available) { choice in
                        Button(choice.title) { source = choice }
                    }
                    Button("Cancel", role: .cancel) {}
                }
                .notePicturePicker(source: $source) { picked($0, "picture") }
        }
    }
}

/// The text fades away at its top and bottom edges as it scrolls past them. The system's soft edge draws only under a
/// bar, and this page has none.
private struct SoftEdges: ViewModifier {
    static let fade: CGFloat = 36
    private var fade: CGFloat { Self.fade }
    /// Off on the phone, where the text runs to its edges as a note's does.
    let isOn: Bool

    @ViewBuilder
    func body(content: Content) -> some View {
        if isOn { content.mask { edges } } else { content }
    }

    private var edges: some View {
        VStack(spacing: 0) {
            LinearGradient(colors: [.clear, .black], startPoint: .top, endPoint: .bottom).frame(height: fade)
            Color.black
            LinearGradient(colors: [.black, .clear], startPoint: .top, endPoint: .bottom).frame(height: fade)
        }
        .ignoresSafeArea()
    }
}

/// What the Mac and the iPad have round the text: the fields inspector, and a foot. The phone has neither: its fields are in
/// the post's sheet, and the inspector there covers the page's colour with the system's.
private struct SplitChrome<Foot: View>: ViewModifier {
    let isOn: Bool
    @Binding var showsFields: Bool
    let draft: PostDraft
    @ViewBuilder let foot: () -> Foot

    @ViewBuilder
    func body(content: Content) -> some View {
        if isOn {
            content
                .inspector(isPresented: $showsFields) {
                    PostFieldsView(draft: draft).inspectorColumnWidth(min: 260, ideal: 320, max: 420)
                }
                .safeAreaInset(edge: .bottom, spacing: 0) { foot() }
        } else {
            content
        }
    }
}
