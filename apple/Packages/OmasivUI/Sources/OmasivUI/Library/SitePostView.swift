import OmasivEditor
import OmasivKit
import SwiftUI

/// A post of one of the user's sites: its text in the editor, its title as the first heading and its fields in an
/// inspector, saved to its draft as they change (ADR 0172, 0179). A post the core keeps read-only is only read. On the
/// Mac and the iPad the sidebar becomes the post's (ADR 0185) and the bar publishes it (ADR 0186); the phone has a sheet
/// and a shorter bar (ADR 0215). A single file of the site opens here too (ADR 0248): a page as a post is, and a data file
/// as its fields.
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
    /// Closes the page where it is not pushed, as beside the Library's list. A pushed one goes back by itself.
    var onClose: (() -> Void)?
    /// Shows the fields once the post has loaded: one of them breaks a rule (ADR 0226).
    var startsInFields = false
    /// The single file to open, in place of a collection's post. Its path is `path`.
    var file: SiteFile?
    /// The idea on a map that a new post starts from (ADR 0251).
    var idea: IdeaDraft?

    @State private var entry: Entry?
    @State private var draft: PostDraft?
    /// The site's media, to choose the draft's pictures from (ADR 0227).
    @State private var pictures: PostMedia?
    /// The posts and data records its fields can point at (ADR 0228).
    @State private var choices: PostChoices?
    /// What to know about a data file.
    @State private var notes: [String] = []
    @State private var problem: String?
    @State private var showsFields = false
    /// The phone's sheet with the sidebar's views (ADR 0205) and the fields (ADR 0215).
    @State private var showsPost = false
    /// The post with its replies, over the editor where My Posts would close it, once the post's sheet has closed (ADR 0255).
    @State private var conversation: MyPostSubject?
    @State private var asksConversation: MyPostSubject?
    @State private var editor = MarkdownEditorController()
    @State private var panel: PostPanel?
    @State private var asking: Ask?
    @State private var crossPublish: CrossPublishRequest?
    /// Show the fields once the publish sheet has closed: one of them breaks a rule.
    @State private var fixesFields = false
    @State private var hasShownFields = false
    /// Rename or Duplicate, and History (ADR 0222).
    @State private var naming: PostNameSheet.Kind?
    @State private var showsHistory = false
    /// Copy to Another Site (ADR 0230), and the copy to open once its sheet has closed.
    @State private var copiesToSite = false
    @State private var copied: PostToOpen?
    /// Another post is opening in this one's place, so this one is not read again.
    @State private var isLeaving = false
    @State private var isWorking = false
    @State private var actionProblem: String?
    /// The picture chooser is open (ADR 0189).
    @State private var choosingPicture = false
    @State private var choosingFile = false
    @State private var choosingSaved = false
    /// Focus mode, as Pressroom's (ADR 0188).
    @State private var isFocusing = false
    /// Find is at the right of a single file, which has no sidebar of its own (ADR 0281).
    @State private var showsFind = false
    /// The finished page is shown, not the text.
    @State private var isPreview = false
    @Environment(\.postSidebar) private var postSidebar
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL
    @Environment(\.scenePhase) private var scenePhase
    @Environment(\.dismiss) private var dismiss
    @Environment(\.isPresented) private var isPushed
    #if os(macOS)
        @Environment(\.openWindow) private var openWindow
    #endif

    private var site: Site? { model.sites.first { $0.id.uuidString == siteID } }
    /// The Mac and the iPad: the post's sidebar and the full bar.
    private var isSplit: Bool { [.mac, .iPad].contains(layoutTarget) }
    private var isData: Bool { file?.isData ?? false }
    /// What the page calls itself in its questions.
    private var noun: String { file == nil ? "Post" : "File" }

    /// A question the bar asks before it acts.
    enum Ask: Identifiable {
        case discard, delete, keep
        var id: Self { self }
    }
    private var web: URL? { SavedRow.webURL(address) }

    var body: some View {
        // A container, not a Group: a Group gives its modifiers to each child, so its `onDisappear` would fire when the
        // spinner gives way to the editor, and hide the post's sidebar it had just shown.
        ZStack {
            if let draft {
                VStack(alignment: .leading, spacing: 0) {
                    if isData {
                        if !isSplit { phoneState(draft) }
                        PostFieldsView(draft: draft, pictures: pictures, choices: choices, notes: notes)
                            .registryLayout(SiteLayoutScreen.file, in: SiteLayouts.registry)
                    } else {
                        Group {
                            if draft.title != nil { titleField(draft) }
                            // Under the title, as a note's details are.
                            if !isSplit { phoneState(draft) }
                        }
                        .opacity(isFocusing ? 0.32 : 1)
                        .animation(.easeOut(duration: 0.2), value: isFocusing)
                        Group {
                            if isPreview {
                                SitePostPreview(
                                    model: model, site: site, path: draft.path, text: draft.text, page: web,
                                    media: pictures?.media)
                            } else {
                                writing(draft)
                            }
                        }
                        .modifier(SoftEdges(isOn: isSplit))
                    }
                }
                .pageBackground()
                .modifier(
                    SplitChrome(
                        isOn: isSplit, showsFields: $showsFields, draft: draft, pictures: pictures, choices: choices,
                        find: showsFind
                            ? FindPanel(
                                editor: editor, text: draft.text, title: file?.title ?? noun, showText: { isPreview = false },
                                onClose: { showsFind = false }) : nil
                    ) { status(draft) })
                .onChange(of: draft.savedAt) {
                    Task { await panel?.refresh(client: model.client) }
                    showInPreview()
                }
                .onDisappear { Task { await draft.flush() } }
                // Leaving the app saves what is waiting, so nothing typed is lost if it is closed.
                .onChange(of: scenePhase) { _, phase in
                    if phase != .active { Task { await draft.flush() } }
                }
            } else if let entry {
                VStack(spacing: 0) {
                // A read-only post: the title is the text's first heading (ADR 0178).
                if entry.pending == "delete" {
                    Text("This \(noun.lowercased()) is deleted from the site when you publish the deletion.")
                        .font(.callout).foregroundStyle(Palette.text)
                        .frame(maxWidth: .infinity).padding(10).background(Palette.sunk)
                } else if file != nil {
                    StatusNote(text: "Read-only: \(entry.readOnlyReason).").padding(.horizontal, 20).padding(.top, 12)
                }
                SitePostPreview(model: model, site: site, path: entry.ref.path, text: Self.withTitle(entry))
                .modifier(SoftEdges(isOn: isSplit))
                }
            } else if let problem {
                ContentUnavailableView(
                    "The \(noun.lowercased()) can't be opened", systemImage: "exclamationmark.triangle", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .pageBackground()
        // The post's own heading is the title; the bar shows none, so it is not said twice.
        .navigationTitle(isData ? file?.title ?? "" : "")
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
                bar
            } else if !isSplit {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        isFocusing = false
                    } label: {
                        BarActionLabel(title: "Exit Focus", symbol: "scope")
                    }
                    .help("Leave focus mode")
                }
            }
        }
        .offers(.post, menuActions)
        .alert(item: $asking) { ask in alert(ask) }
        .sheet(isPresented: $showsPost, onDismiss: { (conversation, asksConversation) = (asksConversation, nil) }) {
            if let panel {
                PostSidebar(panel: panel, onJump: { showsPost = false }, isSheet: true)
                    .padding(.top, 8)
                    .formSheet(title: noun, closeTitle: "Done", onClose: { showsPost = false })
            }
        }
        .sheet(item: $conversation, onDismiss: { Task { await panel?.conversation?.read() } }) { subject in
            MyPostPage(model: model, subject: subject, showsEdit: false)
                .formSheet(title: "Conversation", closeTitle: "Done")
        }
        .sheet(
            item: $crossPublish,
            onDismiss: {
                guard fixesFields else { return }
                fixesFields = false
                openFields()
            }
        ) { request in
            if let site {
                CrossPublishSheet(model: model, site: site, request: request, author: author(of: site)) { published in
                    crossPublish = nil
                    // Not over text that could not be saved, whose state says why (ADR 0221).
                    if published, draft?.hasUnsaved != true {
                        Task { await reopen(site, path: request.path) }
                    }
                } onFix: { fix in
                    // The text's own problems are fixed in the text.
                    fixesFields = draft != nil && fix.field != "body"
                    crossPublish = nil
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
        .sheet(isPresented: $copiesToSite, onDismiss: { if let copied { model.postToOpen = copied } }) {
            if let site, let entry, let draft {
                CopyToSiteSheet(model: model, site: site, entry: entry, draft: draft) { copied = $0 }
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
        // The Library changed, as when an idea became this post.
        .onChange(of: model.savedRevision) { Task { await readMaps() } }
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
        // On the phone the way out is in the bar: a pill here would be over the title.
        .overlay(alignment: .top) { if isFocusing, isSplit { focusPill } }
        .onChange(of: isFocusing) { _, on in
            editor.isFocusing = on
            if on || !editor.search.isOn { postSidebar.fold(on) }
            if on {
                (showsFields, showsFind) = (false, false)
                // The sidebar folds away, and its search with it.
                if panel?.view == .find { panel?.view = .outline }
                editor.search.close()
            }
            if on || !editor.search.isOn { editor.focus() }
        }
        .onAppear {
            editor.onEscape = { isFocusing = false }
            // Pictures pasted or dropped into the text, or chosen from the `/` menu (ADR 0189).
            editor.onPicture = { data in Task { await addPicture(data, name: "picture") } }
            editor.slashActions = [.picture, .file, .savedItem]
            editor.onSlashAction = { command in
                if command == .picture { choosingPicture = true }
                if command == .file { choosingFile = true }
                if command == .savedItem { choosingSaved = true }
            }
        }
        .sheet(isPresented: $choosingSaved) {
            SavedItemPicker(model: model) { chosen in
                switch chosen {
                case .link(let link): insertLink(link)
                case .quote(let quote): insert(quote.trimmed)
                }
            }
        }
        .sheet(isPresented: $choosingPicture) {
            if let pictures, let draft {
                PicturePicker(pictures: pictures, target: bodyMedia(draft)) { insert(PostPictures.markdown($0)) }
            }
        }
        .sheet(isPresented: $choosingFile) {
            if let pictures, let draft {
                PicturePicker(pictures: pictures, kind: .files, target: bodyMedia(draft)) {
                    insertLink(SavedCopy.link($0.alt, url: $0.url))
                }
            }
        }
        .task(id: path) {
            await load()
            if startsInFields, !hasShownFields, !Task.isCancelled, draft != nil {
                hasShownFields = true
                openFields()
            }
        }
    }

    /// The media folder the text's own pictures and files go to; empty for the site's first.
    private func bodyMedia(_ draft: PostDraft) -> String {
        draft.fields.first { $0.name == "body" && $0.type == "markdown" }?.media ?? ""
    }

    /// The fields, in the inspector or in the phone's sheet.
    private func openFields() {
        panel?.showFields()
        if !isSplit { showsPost = true }
    }

    /// The title among a new post's fields; empty when its collection has none.
    private static func title(inFields json: String) -> String {
        ((try? JSONSerialization.jsonObject(with: Data(json.utf8))) as? [String: Any])?["title"] as? String ?? ""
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
        if let idea, let made = model.startedPosts[idea] {
            await open(site, path: made)
        } else if path.isEmpty {
            await startNew(site)
        } else {
            await open(site, path: path)
        }
        connectPanel(site)
        await readMaps()
        // What the idea is connected to is what the post is written from.
        if idea != nil, panel?.maps.isEmpty == false { panel?.view = .map }
    }

    /// What the maps know the post by: its idea until its file is made. Nil for a new post without one.
    private var mapKey: String? {
        guard let site, let panel, file == nil else { return nil }
        if let idea, let made = model.startedPosts[idea] { return MapItem.key(site: site.id, path: made) }
        return panel.path.isEmpty ? idea?.key : MapItem.key(site: site.id, path: panel.path)
    }

    /// Reads the maps the post is on.
    private func readMaps() async {
        guard let key = mapKey else { return }
        let maps = await model.maps(showing: key)
        // The post can have been made while they were read; they are read again once its map has it.
        if key == mapKey { panel?.maps = maps }
    }

    /// The post was made from an idea, which becomes the post on its map. The post is saved whether or not that works.
    private func made(_ idea: IdeaDraft, at path: String, title: String) async {
        model.startedPosts[idea] = path
        do {
            try await model.turn(idea, into: path, title: title)
        } catch {
            let why = "The post is saved, but the map wasn't updated. \(AppModel.describe(error))"
            actionProblem = why
            // The page may be closed by now; the maps are listed with this.
            model.savedProblem = why
        }
    }

    /// The post's panel, with the post as it is now: the sidebar on the Mac and the iPad, a sheet on the phone (ADR 0205).
    private func connectPanel(_ site: Site) {
        showInPreview()
        // A data file has no text to outline, and its fields are the page.
        guard !isData else { return }
        let panel = self.panel ?? PostPanel(site: site, editor: editor)
        panel.draft = draft
        panel.pictures = pictures
        panel.choices = choices
        panel.entry = entry
        panel.model = model
        // A post that is no longer edited has no fields to show.
        if [.fields, .find].contains(panel.view), draft == nil { panel.view = .outline }
        panel.showText = { isPreview = false }
        panel.showFields = {
            if isSplit { showsFields = true } else { panel.view = .fields }
        }
        // On the phone these leave the post's sheet first.
        panel.openPost = { path in
            showsPost = false
            onOpenPost?(path)
        }
        panel.openConversation = { dest in
            guard let ref = panel.draft?.entry.ref ?? panel.entry?.ref else { return }
            let subject = MyPostSubject(site: site.id, collection: ref.collection, path: ref.path, dest: dest)
            Task {
                await panel.draft?.settle()
                if isSplit {
                    model.myPostToOpen = subject
                } else if showsPost {
                    (asksConversation, showsPost) = (subject, false)
                } else {
                    conversation = subject
                }
            }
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
            let out = try await model.usingBluesky { signIn in
                guard let signIn else {
                    throw OmasivError(
                        code: "signedOut",
                        message: "Sign in to Bluesky under Settings: Standard.site publishes from that account.")
                }
                let out = try await model.client.chooseStandardSite(
                    site, session: signIn.session, collection: entry.ref.collection, path: entry.ref.path, change: change,
                    author: author(of: site))
                if let v = out.value {
                    await model.keepBlueskySession(signIn.account, metadata: v.metadata, credentials: v.credentials)
                }
                return out
            }
            if let v = out.value {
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
        // A single file is opened from the site's sidebar, which stays, so the next one is a click away.
        if isSplit, file == nil { postSidebar.show(panel) }
        Task { await panel.refresh(client: model.client) }
    }

    /// The preview's window follows the open post, and each save of it (ADR 0267).
    private func showInPreview() {
        #if os(macOS)
            guard let site, let entry else { return }
            model.sitePreview?.show(
                SitePreview.Post(
                    site: site, collection: file == nil ? entry.ref.collection : "", path: draft?.path ?? entry.ref.path))
        #endif
    }

    /// Opens the live preview's window; nil where the app has none.
    private var openPreview: (@MainActor () -> Void)? {
        #if os(macOS)
            guard model.sitePreview != nil, entry != nil else { return nil }
            return {
                showInPreview()
                openWindow(id: SitePreviewWindow.id)
            }
        #else
            return nil
        #endif
    }

    private func opened(_ draft: PostDraft, of site: Site) {
        model.postOpened(draft, of: site)
        pictures = PostMedia(model: model, site: site, draft: draft)
        choices = PostChoices(
            client: model.client, site: site, collection: draft.file == nil ? entry?.ref.collection ?? "" : "")
    }

    private func open(_ site: Site, path: String) async {
        draft = nil
        if let file { return await open(file, of: site) }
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
            if let draft { opened(draft, of: site) }
        } catch {
            // Gone, as a discarded copy is: its old text is not shown as if it were there.
            entry = nil
            problem = AppModel.describe(error)
        }
    }

    private func open(_ file: SiteFile, of site: Site) async {
        do {
            let found = try await model.client.siteFile(site, name: file.name)
            let entry = found.entry
            self.entry = entry
            notes = (entry.readOnly ? ["Read-only: \(entry.readOnlyReason)."] : []) + found.notes
            // A data file that can't be changed still shows its fields.
            guard file.isData || !entry.readOnly else { return }
            let author = author(of: site)
            let client = model.client
            draft = PostDraft(entry: entry, fields: found.definitions, file: file) { _, base, fieldsJSON, deleteJSON, body in
                try await client.saveSiteFile(
                    site, name: file.name, base: base, fieldsJSON: fieldsJSON, deleteJSON: deleteJSON, body: body,
                    author: author)
            }
            if let draft { opened(draft, of: site) }
        } catch {
            entry = nil
            problem = AppModel.describe(error)
        }
    }

    private func read(_ site: Site, path: String) async throws -> Entry {
        if let file { return try await model.client.siteFile(site, name: file.name).entry }
        return try await model.client.entry(site, path: path)
    }

    /// Reads the post again when a sync changed it. One that is being typed in is left alone.
    private func readAfterSync() async {
        guard let site, let entry, !(draft?.isNew ?? false), draft.map({ $0.state == .saved }) ?? true else { return }
        let path = draft?.path ?? entry.ref.path
        guard let now = try? await read(site, path: path), now.base != draft?.base ?? entry.base,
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
            format: "yaml-frontmatter", source: "draft", base: "", readOnly: false, readOnlyReason: "", pending: "", locked: [])
        let author = author(of: site)
        let client = model.client
        let collection = collection
        entry = blank
        draft = PostDraft(
            entry: blank, fields: fields, startingTitle: idea?.title ?? "",
            create: { slug, fieldsJSON, body in
                let saved = try await client.newEntry(
                    site, collection: collection, slug: slug, fieldsJSON: fieldsJSON, body: body, author: author)
                if let idea { await made(idea, at: saved.path, title: Self.title(inFields: fieldsJSON)) }
                return saved
            },
            save: { path, base, fieldsJSON, deleteJSON, body in
                try await client.saveEntry(
                    site, collection: collection, path: path, base: base, fieldsJSON: fieldsJSON,
                    deleteJSON: deleteJSON, body: body, author: author)
            })
        if let draft { opened(draft, of: site) }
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
        .disabled(isPreview)
        .padding(.top, isSplit ? 36 : 12)
        .padding(.bottom, isSplit ? 10 : 0)
        // A hairline under the title, as Craft's page has (ADR 0185).
        .overlay(alignment: .bottom) { if isSplit { Divider() } }
        .padding(.horizontal, MarkdownEditor.sideMargin)
        // The same column as the text, so the title starts where the text does.
        .frame(maxWidth: theme.column + 2 * MarkdownEditor.sideMargin, alignment: .leading)
        .frame(maxWidth: .infinity)
    }

    private func writing(_ draft: PostDraft) -> some View {
        MarkdownEditor(
            text: Binding(get: { draft.text }, set: { draft.text = $0 }), prompt: "Start writing…",
            theme: theme, controller: editor,
            bar: isSplit ? .window : .keyboard,
            actions: isSplit
                ? []
                : [
                    EditorAction("Add a picture", symbol: "photo", needsSelection: false) { choosingPicture = true },
                    EditorAction("Add a file", symbol: "paperclip", needsSelection: false) { choosingFile = true },
                    EditorAction("Insert a saved item", symbol: "bookmark", needsSelection: false) {
                        choosingSaved = true
                    },
                ],
            // Clear of the soft edge's fade, so the first line is read in full.
            inset: isSplit ? SoftEdges.fade : 8)
    }

    /// The finished page in place of the text, as a note has it, and back.
    private var previewButton: some View {
        Button(isPreview ? "Edit" : "Preview", systemImage: isPreview ? "pencil" : "eye") { isPreview.toggle() }
            .help(isPreview ? "Go back to writing" : "See the finished page")
    }

    /// Focus mode is for the text, so it waits while the finished page is shown.
    private var focusButton: some View {
        Button("Focus Mode", systemImage: "scope") { isFocusing = true }
            .help("Focus Mode (⇧⌘F)")
            .disabled(isPreview)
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
            if !isData { Text(PostOutline.stats(draft.text)) }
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
                    // A single file that the site does not have has no source (ADR 0256).
                    Text(
                        draft.entry.source == "draft" ? "Draft" : draft.entry.source.isEmpty ? "Not on the site yet" : "Published")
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
        guard let draft, let pictures else { return }
        let placeholder = NotePictures.placeholder()
        insert(placeholder)
        var line = ""
        do {
            line = PostPictures.markdown(try await pictures.add(data, name: name))
        } catch {
            actionProblem = AppModel.describe(error)
        }
        if !editor.replace(placeholder, with: line) {
            draft.text = NotePictures.swap(placeholder, with: line, in: draft.text)
        }
    }

    /// Puts a line of its own where the cursor is, or at the end when the text is not on the screen.
    private func insert(_ line: String) {
        guard let draft, !editor.insertBlock(line) else { return }
        draft.text += (draft.text.hasSuffix("\n") ? "" : "\n\n") + line + "\n"
    }

    /// Puts a link in the line at the cursor, or at the end when the text is not on the screen.
    private func insertLink(_ link: String) {
        guard let draft, !editor.insertInline(link) else { return }
        draft.text += (draft.text.isEmpty || draft.text.hasSuffix("\n") ? "" : " ") + link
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
                BarActionLabel(title: "Publish", symbol: "arrow.up").onFill()
            }
            .prominentActionStyle()
            .disabled(isWorking)
            .help("Publish this \(noun.lowercased()) (⇧⌘P)")
        case .publishDeletion:
            Button(role: .destructive) {
                startPublish()
            } label: {
                BarActionLabel(title: "Publish Deletion", symbol: "trash").onFill()
            }
            .prominentActionStyle()
            .tint(Palette.red)
            .disabled(isWorking)
        }
    }

    /// A post that has been saved.
    private var hasHistory: Bool {
        guard file == nil, let entry, !(draft?.isNew ?? false) else { return false }
        return !entry.ref.path.isEmpty || draft != nil
    }

    /// A single file is part of the site's workings, so it is not deleted here.
    private var canDelete: Bool {
        file == nil && PostActions.canDelete(hasDraft: hasDraft, pending: pending, isNew: draft?.isNew ?? false)
    }

    /// Whether the ⋯ menu has anything in it: for a data file only what a draft gives it.
    private var hasMore: Bool {
        !isData || openPreview != nil || PostActions.canDiscard(hasDraft: hasDraft, pending: pending) || !isSplit && pending == "delete"
    }

    /// A new post on the Mac and the iPad has nothing for its menu until it is saved. History is dimmed in it then, so the bar
    /// keeps still.
    private var isMoreEmpty: Bool {
        isSplit && !hasFindRow && !hasHistory && !canDelete && web == nil && openPreview == nil
            && !PostActions.canDiscard(hasDraft: hasDraft, pending: pending)
    }

    /// The text can be searched. Data files have only fields.
    private var canFind: Bool { draft != nil && !isData }

    /// On the Mac it is in the Edit menu.
    private var hasFindRow: Bool {
        #if os(iOS)
            canFind
        #else
            false
        #endif
    }

    /// Opens find and replace (ADR 0281). It is for the text, so the finished page gives way to it.
    private func find() {
        isPreview = false
        #if os(iOS)
            guard isSplit else { return editor.findByKeyboard() }
        #endif
        editor.search.open()
        isFocusing = false
        if file != nil {
            (showsFields, showsFind) = (false, true)
        } else {
            panel?.view = .find
            postSidebar.reveal()
        }
    }

    /// The Post and Format menus, Find, and Focus Mode (ADR 0236): what the bar and its ⋯ menu can do now.
    private var menuActions: MenuBoard.Actions {
        guard !isWorking, entry != nil else { return [:] }
        var actions = isData || isPreview ? [:] : MenuBoard.formatting(editor)
        if draft != nil, !isData, !isPreview { actions[.focusMode] = { isFocusing.toggle() } }
        if canFind { actions[.find] = { find() } }
        if hasMainAction { actions[.publish] = { startPublish() } }
        if hasHistory {
            actions[.history] = { showsHistory = true }
            if draft != nil {
                if !hasDraft { actions[.rename] = { naming = .rename } }
                actions[.duplicate] = { naming = .duplicate }
                if model.sites.count > 1 { actions[.copyToSite] = { copiesToSite = true } }
            }
        }
        if PostActions.canDiscard(hasDraft: hasDraft, pending: pending) { actions[.discard] = { asking = .discard } }
        if canDelete {
            actions[.delete] = { asking = .delete }
        }
        if let web { actions[.openOnWeb] = { openURL(web) } }
        if let openPreview { actions[.sitePreview] = openPreview }
        return actions
    }

    /// The ⋯ menu. On the phone it also has the reading options.
    private var moreActions: some View {
        Group {
            if isMoreEmpty {
                Button("History…", systemImage: "clock.arrow.circlepath") {}.disabled(true)
            }
            if !isSplit, !isData {
                ReadingButton(model: model, onProblem: { actionProblem = $0 })
                Divider()
            }
            if hasFindRow {
                Button("Find…", systemImage: "text.magnifyingglass") { find() }
                Divider()
            }
            if hasHistory {
                Button("History…", systemImage: "clock.arrow.circlepath") { showsHistory = true }
                if draft != nil {
                    // The core renames the published post, so its draft goes first.
                    Button("Rename or Move…", systemImage: "pencil") { naming = .rename }.disabled(hasDraft)
                    Button("Duplicate…", systemImage: "plus.square.on.square") { naming = .duplicate }
                    if model.sites.count > 1 {
                        Button("Copy to Another Site…", systemImage: "square.on.square.dashed") { copiesToSite = true }
                    }
                }
                Divider()
            }
            if !isSplit, pending == "delete" {
                Button("Keep the \(noun)", systemImage: "arrow.uturn.backward") { asking = .keep }
            }
            if PostActions.canDiscard(hasDraft: hasDraft, pending: pending) {
                Button("Discard Draft", systemImage: "arrow.uturn.backward", role: .destructive) { asking = .discard }
            }
            if canDelete {
                Button("Delete…", systemImage: "trash", role: .destructive) { asking = .delete }
            }
            if let openPreview {
                Button("Site Preview", systemImage: "macwindow", action: openPreview)
            }
            if let web {
                Button("Open on the Web", systemImage: "safari") { openURL(web) }
            }
        }
        .disabled(isWorking)
    }

    /// The post's bar (ADR 0265): the main action while there is something to publish, Preview and Focus Mode, then the post's
    /// sheet on the phone, or the reading options and the fields on the Mac and the iPad, and ⋯.
    private var bar: some ToolbarContent {
        PageBar(hasMore: hasMore) {
            if hasMainAction {
                ToolbarItem(placement: .primaryAction) {
                    if isSplit {
                        HStack {
                            if pending == "delete" {
                                Button("Keep the \(noun)") { asking = .keep }.disabled(isWorking)
                            }
                            mainAction
                        }
                    } else {
                        mainAction
                    }
                }
            }
        } tools: {
            if !isData {
                if draft != nil {
                    ToolbarItem(placement: .primaryAction) { previewButton }.barPriority(.high)
                    ToolbarItem(placement: .primaryAction) { focusButton }.barPriority(.normal)
                }
                if isSplit {
                    ToolbarItem(placement: .primaryAction) { ReadingButton(model: model) }.barPriority(.low)
                    if let draft {
                        ToolbarItem(placement: .primaryAction) {
                            Button("Fields", systemImage: "slider.horizontal.3") { showsFields.toggle() }
                                .help("Fields")
                                .disabled(draft.fields.isEmpty)
                        }
                        .barPriority(.low)
                    }
                } else {
                    ToolbarItem(placement: .primaryAction) {
                        Button("\(noun) Details", systemImage: "list.bullet.rectangle") { showsPost = true }
                            .help(file == nil ? "Outline, Checklist, Links, Posts and Fields" : "Outline and Fields")
                            .disabled(panel == nil || isWorking)
                    }
                    .barPriority(.low)
                }
            }
        } more: {
            moreActions
        }
    }

    private func alert(_ ask: Ask) -> Alert {
        let title = file?.title ?? panel?.title ?? entry.map(Self.title) ?? "this post"
        switch ask {
        case .discard, .keep:
            return Alert(
                title: Text(ask == .keep ? "Keep “\(title)”?" : "Discard this draft?"),
                message: Text(
                    ask == .keep
                        ? "The draft that deletes it is discarded." : "Its changes are deleted for every device."),
                primaryButton: .destructive(Text(ask == .keep ? "Keep the \(noun)" : "Discard Draft")) {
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
    private func act(_ run: @escaping (Site) async throws -> Void) {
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
            if isLeaving { return }
            await reopen(site, path: draft?.path.isEmpty == false ? draft!.path : path)
        }
    }

    /// Reads the post again after an action. One that is gone, as a new post is with its draft and a post once its deletion
    /// is published, closes.
    private func reopen(_ site: Site, path: String) async {
        do {
            _ = try await read(site, path: path)
        } catch let error as OmasivError where error.code == "notFound" && (onClose != nil || isPushed) {
            isLeaving = true
            if let onClose { onClose() } else { dismiss() }
            return
        } catch {
            // Opening it says why.
        }
        await open(site, path: path)
        connectPanel(site)
    }

    /// The draft that holds this post's changes.
    private func ownDraft(_ site: Site) async throws -> Draft {
        let target = draft?.path.isEmpty == false ? draft!.path : path
        guard let found = try await model.draft(touching: target, of: site) else {
            throw OmasivError(code: "notFound", message: "This \(noun.lowercased()) has no draft to change.")
        }
        return found
    }

    /// Publish: the sheet with what the draft changes and the entry's cross-posts (ADR 0199, 0225). A deletion is not
    /// posted anywhere.
    private func startPublish() {
        guard let site, let entry else { return }
        let deletes = pending == "delete"
        Task {
            isWorking = true
            defer { isWorking = false }
            await draft?.settle()
            let target = draft?.path.isEmpty == false ? draft!.path : entry.ref.path
            do {
                let d = try await ownDraft(site)
                var previews: [CrossPostPreview] = []
                var previewProblem: String?
                if !deletes, file == nil {
                    do {
                        previews = try await model.client.crossPostPreviews(
                            site, draft: d.name, collection: entry.ref.collection, path: target)
                    } catch {
                        previewProblem = "The cross-posts could not be read: \(AppModel.describe(error))"
                    }
                }
                crossPublish = CrossPublishRequest(
                    draft: d, collection: entry.ref.collection, path: target,
                    title: file?.title ?? panel?.title ?? Self.title(entry), previews: previews, isDeletion: deletes,
                    previewProblem: previewProblem)
            } catch {
                actionProblem = AppModel.describe(error)
            }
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

    nonisolated static func fields(_ entry: Entry) -> [String: Any] {
        (try? JSONSerialization.jsonObject(with: Data(entry.fieldsJSON.utf8)) as? [String: Any]) ?? [:]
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
    let pictures: PostMedia?
    let choices: PostChoices?
    /// Takes the fields' place while it is open.
    let find: FindPanel?
    @ViewBuilder let foot: () -> Foot

    private var isOpen: Binding<Bool> {
        Binding(get: { showsFields || find != nil }) { open in
            guard !open else { return }
            showsFields = false
            find?.onClose?()
        }
    }

    @ViewBuilder
    func body(content: Content) -> some View {
        if isOn, draft.isData {
            // Its fields are the page.
            content.safeAreaInset(edge: .bottom, spacing: 0) { foot() }
        } else if isOn {
            content
                .inspector(isPresented: isOpen) {
                    Group {
                        if let find {
                            find.padding(.top, 8)
                        } else {
                            PostFieldsView(draft: draft, pictures: pictures, choices: choices)
                        }
                    }
                    .inspectorColumnWidth(min: 260, ideal: 320, max: 420)
                }
                .onChange(of: showsFields) { if showsFields { find?.onClose?() } }
                .safeAreaInset(edge: .bottom, spacing: 0) { foot() }
        } else {
            content
        }
    }
}
