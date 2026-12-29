import OmasivKit
import SwiftUI
import UniformTypeIdentifiers

/// The site's media library (ADR 0224): the Library's grid, with folders. A file opens beside the grid on the Mac and a
/// wide iPad, also beside it on the open Duo, where `frame` gives each its pane (ADR 0238), and as a page of its own
/// elsewhere. It is the root of a stack, so that its destinations are too; `frame` puts the grid in the site's page.
struct SiteMediaPage<Framed: View>: View {
    @State private var media: SiteMedia
    private let model: AppModel
    /// The open Duo: `frame` puts the file beside the grid.
    private let pairs: Bool
    private let keptOpen: Binding<SiteMediaPageFile?>?
    private let frame: (SiteMediaGrid, AnyView?) -> Framed

    @State private var place = MediaShelf.Place()
    @State private var filter = MediaShelf.Filter.all
    @State private var ownOpen: SiteMediaPageFile?
    private var open: SiteMediaPageFile? {
        get { keptOpen?.wrappedValue ?? ownOpen }
        nonmutating set { if let keptOpen { keptOpen.wrappedValue = newValue } else { ownOpen = newValue } }
    }
    @State private var openPost: String?
    /// The width of the whole page.
    @State private var width: CGFloat = 0
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.postSidebar) private var postSidebar

    /// - Parameters:
    ///   - open: the open file, kept by the page above where that has the one back button (ADR 0178).
    ///   - pairs: `frame` puts the open file beside the grid.
    init(
        model: AppModel, site: Site, open: Binding<SiteMediaPageFile?>? = nil, pairs: Bool = false,
        @ViewBuilder frame: @escaping (SiteMediaGrid, AnyView?) -> Framed
    ) {
        self.model = model
        self.keptOpen = open
        self.pairs = pairs
        self.frame = frame
        _media = State(initialValue: SiteMedia(model: model, site: site))
    }

    /// The page has its own pane for the file.
    private var hasPane: Bool { DeployHistory.isLogBeside(layoutTarget, width: width) }
    private var isBeside: Bool { pairs || hasPane }

    var body: some View {
        HStack(spacing: 0) {
            frame(
                SiteMediaGrid(
                    model: model, media: media, place: $place, filter: $filter,
                    open: Binding(get: { open }, set: { open = $0 }), isBeside: isBeside,
                    isOnPanel: pairs && open != nil, isCovered: openPost != nil),
                pairs ? open.map { AnyView(file($0, onClose: nil).background(Palette.page.ignoresSafeArea())) } : nil)
            if hasPane, !pairs, let open {
                Divider().overlay(Palette.line)
                file(open) { withAnimation(.snappy) { self.open = nil } }
                    .frame(width: min(440, width * 0.45))
                    .transition(.move(edge: .trailing).combined(with: .opacity))
            }
        }
        .onGeometryChange(for: CGFloat.self) { $0.size.width } action: { width = $0 }
        .background(Palette.page.ignoresSafeArea())
        .navigationDestination(item: Binding(get: { isBeside ? nil : open }, set: { if !isBeside { open = $0 } })) { found in
            file(found, onClose: nil)
                .background(Palette.page.ignoresSafeArea())
                #if os(iOS)
                    .navigationBarTitleDisplayMode(.inline)
                #endif
                .navigationDestination(item: post(when: !isBeside)) { postPage($0) }
        }
        .navigationDestination(item: post(when: isBeside)) { postPage($0) }
        .alert(
            "Something went wrong",
            isPresented: Binding(get: { media.problem != nil }, set: { if !$0 { media.problem = nil } })
        ) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(media.problem ?? "")
        }
    }

    private func post(when isShown: Bool) -> Binding<String?> {
        Binding(get: { isShown ? openPost : nil }, set: { if isShown { openPost = $0 } })
    }

    private func file(_ found: SiteMediaPageFile, onClose: (() -> Void)?) -> some View {
        SiteMediaFileView(
            media: media, id: found.id, onOpenPost: { openPost = $0 }, onClose: onClose,
            onDeleted: { if open == found { open = nil } }
        )
        .id(found)
    }

    private func postPage(_ path: String) -> some View {
        SitePostView(
            model: model, siteID: media.site.id.uuidString, path: path, address: "", onOpenPost: { openPost = $0 }
        )
        .id(path)
        // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
        .environment(\.postSidebar, postSidebar)
        .background(Palette.page.ignoresSafeArea())
    }
}

extension SiteMediaPage where Framed == SiteMediaGrid {
    init(model: AppModel, site: Site) { self.init(model: model, site: site) { grid, _ in grid } }
}

/// The file that is open. A type of its own, so that its destination is not taken for a post's.
struct SiteMediaPageFile: Hashable {
    let id: String
}

/// The folders and files at one place, with the filter and + in the bar.
struct SiteMediaGrid: View {
    let model: AppModel
    let media: SiteMedia
    @Binding var place: MediaShelf.Place
    @Binding var filter: MediaShelf.Filter
    @Binding var open: SiteMediaPageFile?
    let isBeside: Bool
    /// On the open Duo beside the open file, whose buttons are in the rail. The panel has the title.
    let isOnPanel: Bool
    /// A post is open over the page. What it saves is read when the person comes back, not at each save.
    let isCovered: Bool

    @State private var source: PictureSource?
    /// A file chosen to be added, until the person confirms.
    @State private var picked: PickedFile?
    @Environment(\.layoutTarget) private var layoutTarget

    static let columns = [GridItem(.adaptive(minimum: 104, maximum: 180), spacing: 12, alignment: .top)]

    var body: some View {
        Group {
            if media.cloned {
                ScrollView { content.padding(SitePageMetrics.margin(for: layoutTarget)) }
                    .refreshable { await media.load() }
            } else {
                NotClonedView(model: model, site: media.site) { Task { await media.load() } }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        .background(Palette.page.ignoresSafeArea())
        .syncBubble(isWorking: media.adding != nil, working: "Adding \(media.adding ?? "the file")…") { [media] in
            media.problem == nil ? "Added" : "Couldn't add it"
        }
        .modifier(MediaTitle(isOn: !isOnPanel))
        .toolbar { if !isOnPanel { bar } }
        .filePicker(source: $source, types: [.image] + MediaShelf.attachmentTypes) { data, name in
            Task {
                // The camera and the photo picker are still closing, and a question asked meanwhile is not shown.
                #if os(iOS)
                    try? await Task.sleep(for: .milliseconds(600))
                #endif
                picked = await Task.detached { PickedFile(data: data, name: name) }.value
            }
        }
        .asksBeforeAdding($picked) { "Add \($0.name) to the site?" } message: {
            media.shelf?.destination(place).map {
                "It goes to \(MediaShelf.describe($0.target, folder: $0.folder)) and is on the published site at once."
            } ?? ""
        } add: { data, name in
            await add(data, name: name)
        }
        .task { await media.load() }
        .onChange(of: media.shelf) { _, shelf in if let shelf { place = shelf.nearest(place) } }
        .onChange(of: model.fetching.contains(media.site.id)) { _, isFetching in
            if !isFetching { Task { await media.load() } }
        }
        .onChange(of: isCovered) { _, isCovered in
            if !isCovered { Task { await media.load() } }
        }
        .onReceive(
            NotificationCenter.default.publisher(for: SiteClient.draftsChangedNotification).receive(on: RunLoop.main)
        ) { note in
            let id = note.object as? UUID
            if !isCovered, id == nil || id == media.site.id { Task { await media.load() } }
        }
    }

    @ToolbarContentBuilder
    private var bar: some ToolbarContent {
        ToolbarItem(placement: .primaryAction) {
            Menu {
                Picker("Show", selection: $filter) {
                    ForEach(MediaShelf.Filter.allCases) { Text($0.title).tag($0) }
                }
                .pickerStyle(.inline)
            } label: {
                Label("Filter", systemImage: "line.3.horizontal.decrease")
                    .labelStyle(.iconOnly)
                    .symbolVariant(filter == .all ? .none : .circle.fill)
            }
            .menuIndicator(.hidden)
            .help("Filter the files")
            .accessibilityLabel("Filter")
            .accessibilityValue(filter.title)
        }
        ToolbarItem(placement: .primaryAction) {
            PictureSourceMenu(source: $source) { Label("Add a file", systemImage: "plus") }
                .menuIndicator(.hidden)
                .help("Add a file")
                .disabled(media.adding != nil || media.shelf?.destination(place) == nil)
        }
    }

    @ViewBuilder
    private var content: some View {
        VStack(alignment: .leading, spacing: 16) {
            if let problem = media.loadProblem { StatusNote(text: problem, isProblem: true) }
            ForEach(media.notes, id: \.self) { StatusNote(text: $0) }
            if filter == .unused, media.isUsageIncomplete {
                StatusNote(text: "Some posts couldn't be read, so a file shown here may be in use.")
            }
            if let shelf = media.shelf {
                let crumbs = shelf.crumbs(place)
                if !crumbs.isEmpty { MediaTrail(crumbs: crumbs, place: $place) }
                items(shelf)
            } else if media.loadProblem == nil {
                ProgressView().frame(maxWidth: .infinity, minHeight: 200)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    @ViewBuilder
    private func items(_ shelf: MediaShelf) -> some View {
        let folders = shelf.folders(in: place, filter: filter)
        let files = shelf.files(in: place, filter: filter)
        if folders.isEmpty && files.isEmpty {
            ContentUnavailableView(
                filter == .all ? "No files yet" : "No \(filter == .unused ? "unused files" : filter.title.lowercased())",
                systemImage: "photo.on.rectangle",
                description: Text(
                    shelf.targets.isEmpty
                        ? "This site has no media folder. Set one up in Settings › Media."
                        : filter == .all ? "Files you add show here, with the posts that use them." : "Nothing here matches the filter.")
            )
            .frame(maxWidth: .infinity)
        } else {
            LazyVGrid(columns: Self.columns, spacing: 16) {
                ForEach(folders) { folder in MediaFolderTile(folder: folder) { place = folder.place } }
                ForEach(files, id: \.id) { file in tile(file) }
            }
        }
    }

    private func tile(_ file: MediaAsset) -> some View {
        let isOpen = isBeside && open?.id == file.id
        let isUnused = file.usage.isEmpty && !media.isUsageIncomplete
        return Button {
            withAnimation(.snappy) { open = .init(id: file.id) }
        } label: {
            MediaTile(name: MediaShelf.name(file), detail: file.onBranch ? "" : "In a draft") {
                MediaFileThumb(media: media, file: file, isUnused: isUnused)
                .overlay {
                    if isOpen { RoundedRectangle(cornerRadius: 10).stroke(Palette.accent, lineWidth: 3) }
                }
            }
        }
        .buttonStyle(.plain)
        .contextMenu {
            Button("Copy Address", systemImage: "link") { copyToPasteboard(file.url) }
        }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(isOpen ? .isSelected : [])
    }

    private func add(_ data: Data, name: String) async {
        guard let id = await media.add(data, name: name, to: place) else { return }
        // Shown where it went, which the site's settings can decide.
        filter = .all
        if let added = media.file(id), let shelf = media.shelf { place = shelf.place(of: added) }
        open = .init(id: id)
    }
}

private struct MediaTitle: ViewModifier {
    let isOn: Bool

    @ViewBuilder
    func body(content: Content) -> some View {
        if isOn { content.pageTitle("Media") } else { content.navigationTitle("Media") }
    }
}

/// The way back up through the folders: plain text, with what can be pressed in the accent colour (ADR 0265).
struct MediaTrail: View {
    let crumbs: [MediaShelf.Crumb]
    @Binding var place: MediaShelf.Place

    var body: some View {
        ScrollView(.horizontal) {
            HStack(spacing: 6) {
                ForEach(crumbs) { crumb in
                    if crumb != crumbs.first {
                        Image(systemName: "chevron.forward")
                            .font(.caption.weight(.semibold))
                            .foregroundStyle(Palette.muted)
                            .accessibilityHidden(true)
                    }
                    if crumb == crumbs.last {
                        Text(crumb.title).fontWeight(.semibold).foregroundStyle(Palette.text)
                            .accessibilityAddTraits(.isHeader)
                    } else {
                        Button {
                            place = crumb.place
                        } label: {
                            Text(crumb.title)
                                .foregroundStyle(Palette.accent)
                                #if os(iOS)
                                    .frame(minWidth: 32, minHeight: 44)
                                #endif
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                    }
                }
            }
            .padding(.vertical, 2)
        }
        .scrollIndicators(.hidden)
        .scrollClipDisabled()
    }
}

/// A folder in the grid.
struct MediaFolderTile: View {
    let folder: MediaShelf.Folder
    let open: () -> Void

    var body: some View {
        Button(action: open) {
            MediaTile(name: folder.name, detail: folder.count == 1 ? "1 file" : "\(folder.count) files") {
                MediaSymbolThumb(symbol: "folder.fill", word: "")
            }
        }
        .buttonStyle(.plain)
        .accessibilityElement(children: .combine)
        .accessibilityHint("Opens the folder")
    }
}

/// The square of a file: its picture, or a symbol for one the system can't draw.
struct MediaFileThumb: View {
    let media: SiteMedia
    let file: MediaAsset
    var isUnused = false

    var body: some View {
        if MediaShelf.canDraw(file) {
            PictureThumb(
                store: media.pictures, url: media.pictureURL(file), isUnused: isUnused, isPage: MediaShelf.isPDF(file))
        } else {
            MediaSymbolThumb(symbol: MediaShelf.isImage(file) ? "photo" : "doc", word: MediaShelf.format(file))
                .unusedMark(isUnused)
        }
    }
}

/// A square with a name under it.
struct MediaTile<Thumb: View>: View {
    let name: String
    let detail: String
    @ViewBuilder let thumb: Thumb

    var body: some View {
        VStack(alignment: .leading, spacing: 4) {
            thumb
            Text(name)
                .font(.caption)
                .foregroundStyle(Palette.text)
                .lineLimit(1)
                .truncationMode(.middle)
            if !detail.isEmpty {
                Text(detail).font(.caption2).foregroundStyle(Palette.muted).lineLimit(1)
            }
        }
        .contentShape(Rectangle())
    }
}

/// The square of a folder, or of a file that has no picture.
struct MediaSymbolThumb: View {
    let symbol: String
    let word: String

    var body: some View {
        RoundedRectangle(cornerRadius: 10)
            .fill(Palette.sunk)
            .aspectRatio(1, contentMode: .fit)
            .overlay {
                VStack(spacing: 6) {
                    Image(systemName: symbol).font(.largeTitle)
                        .foregroundStyle(word.isEmpty ? Palette.accent : Palette.muted)
                    if !word.isEmpty { Text(word).font(.caption.weight(.semibold)).foregroundStyle(Palette.muted) }
                }
            }
    }
}

/// One file: shown large, with its alt text, the posts that use it, Copy Address and Delete.
struct SiteMediaFileView: View {
    let media: SiteMedia
    let id: String
    let onOpenPost: (String) -> Void
    /// Closes the pane beside the grid. Nil on a page of its own, which has the system's back.
    let onClose: (() -> Void)?
    let onDeleted: () -> Void

    @State private var alt = ""
    /// Set once the field has the saved text, so that leaving at once does not save an empty one.
    @State private var hasAlt = false
    @FocusState private var isEditingAlt: Bool
    @State private var asking: Question?
    @State private var copied = false
    /// Where the picture that replaces this one comes from, and then the picture.
    @State private var source: PictureSource?
    @State private var replacement: PictureReplacement?
    @State private var isConverting = false
    @State private var isEditing = false

    /// What is asked before the file is deleted, with the posts that use it as last read.
    private struct Question {
        let file: MediaAsset
        let uses: [MediaUsage]?
        /// The person sees that posts use it, or that it is not known, so the core need not refuse.
        var force: Bool { uses?.isEmpty != true }
    }

    private var file: MediaAsset? { media.file(id) }

    var body: some View {
        ScrollView {
            if let file {
                details(file)
                    .padding(20)
                    .frame(maxWidth: 720, alignment: .leading)
                    .frame(maxWidth: .infinity)
            } else {
                ContentUnavailableView(
                    "The file is gone", systemImage: "photo", description: Text("It was deleted or moved."))
            }
        }
        .toolbar { if let file { bar(file) } }
        .alert(
            asking.map { "Delete \(MediaShelf.name($0.file))?" } ?? "",
            isPresented: Binding(get: { asking != nil }, set: { if !$0 { asking = nil } }), presenting: asking
        ) { question in
            Button("Delete", role: .destructive) { Task { await delete(question) } }
            Button("Cancel", role: .cancel) {}
        } message: { question in
            Text(MediaShelf.deleteMessage(question.file, uses: question.uses))
        }
        .filePicker(source: $source, types: [.image]) { data, _ in
            Task {
                let new = await Task.detached { PictureReplacement(data: data) }.value
                // The camera and the photo picker are still closing, and a sheet opened meanwhile is not shown.
                #if os(iOS)
                    try? await Task.sleep(for: .milliseconds(600))
                #endif
                replacement = new
            }
        }
        .sheet(item: $replacement) { new in
            if let file { ReplacePictureSheet(media: media, file: file, new: new) }
        }
        .sheet(isPresented: $isConverting) {
            if let file { ConvertPictureSheet(media: media, file: file) }
        }
        #if os(macOS)
            .sheet(isPresented: $isEditing) { editor }
        #else
            .fullScreenCover(isPresented: $isEditing) { editor }
        #endif
        .onChange(of: file?.alt, initial: true) { _, saved in
            guard let saved, !isEditingAlt else { return }
            alt = saved
            hasAlt = true
        }
        .onChange(of: isEditingAlt) { _, now in if !now { saveAlt() } }
        .onDisappear { saveAlt() }
    }

    @ViewBuilder
    private var editor: some View {
        if let file, let format = PictureChange.editFormat(of: file) {
            PictureEditor(media: media, file: file, format: format)
        }
    }

    private func details(_ file: MediaAsset) -> some View {
        VStack(alignment: .leading, spacing: 18) {
            HStack(alignment: .firstTextBaseline, spacing: 10) {
                VStack(alignment: .leading, spacing: 2) {
                    Text(MediaShelf.name(file)).font(.headline).foregroundStyle(Palette.text).textSelection(.enabled)
                    Text(media.shelf?.facts(file) ?? "").font(.subheadline).foregroundStyle(Palette.muted)
                }
                Spacer()
                if let onClose {
                    Button(action: onClose) { Image(systemName: "xmark") }
                        .buttonStyle(.borderless)
                        .help("Close the file")
                        .accessibilityLabel("Close the file")
                        .keyboardShortcut(.cancelAction)
                }
            }
            if MediaShelf.canDraw(file) {
                CopyPictureView(
                    picture: CopyPicture(url: media.pictureURL(file), name: MediaShelf.name(file), link: nil),
                    store: media.pictures, address: file.url, kind: MediaShelf.isPDF(file) ? "PDF" : "picture")
                    // A page is tall, and would push the rest of the file's details off the screen.
                    .frame(maxWidth: MediaShelf.isPDF(file) ? 320 : nil, alignment: .leading)
            } else {
                MediaSymbolThumb(symbol: MediaShelf.isImage(file) ? "photo" : "doc", word: MediaShelf.format(file))
                    .frame(maxWidth: 180)
            }
            if MediaShelf.isImage(file) { altText(file) }
            uses(file)
            if !file.onBranch {
                Text("This file is only in a draft. It goes to the published site with it, and can be deleted here after that.")
                    .font(.subheadline).foregroundStyle(Palette.muted)
            }
        }
    }

    /// Copy Address, Edit and Delete, and the ⋯ menu for a picture that can also be replaced and converted (ADR 0265).
    @ToolbarContentBuilder
    private func bar(_ file: MediaAsset) -> some ToolbarContent {
        let converts = !PictureChange.formats(for: file).isEmpty
        // Beside the grid the bar also has the grid's buttons.
        if #available(anyAppleOS 26, *) { ToolbarSpacer(.fixed, placement: .primaryAction) }
        PageBar(hasMore: converts) {
            ToolbarItem(placement: .primaryAction) {
                Button(copied ? "Copied" : "Copy Address", systemImage: copied ? "checkmark" : "link") {
                    copyToPasteboard(file.url)
                    copied = true
                }
                .help("Copy Address")
            }
            .barPriority(.high)
            if PictureChange.editFormat(of: file) != nil {
                ToolbarItem(placement: .primaryAction) {
                    Button("Edit…", systemImage: "slider.horizontal.3") { isEditing = true }
                        .help("Edit…")
                        .disabled(media.isDeleting)
                }
                .barPriority(.high)
            }
            // The only thing to do in the menu, so it is not in one.
            if PictureChange.canReplace(file), !converts {
                ToolbarItem(placement: .primaryAction) {
                    replaceMenu.menuIndicator(.hidden).help("Replace…")
                        .disabled(media.isDeleting)
                }
            }
            ToolbarItem(placement: .primaryAction) {
                Button(role: .destructive) {
                    asking = Question(file: file, uses: media.isUsageIncomplete && file.usage.isEmpty ? nil : file.usage)
                } label: {
                    Label(media.isDeleting ? "Deleting…" : "Delete…", systemImage: "trash")
                }
                .tint(Palette.red)
                .help("Delete…")
                .disabled(!file.onBranch || media.isDeleting)
            }
        } more: {
            Group {
                replaceMenu
                Button("Convert…", systemImage: "photo.badge.arrow.down") { isConverting = true }
            }
            .disabled(media.isDeleting)
        }
    }

    private var replaceMenu: some View {
        Menu("Replace…", systemImage: "rectangle.2.swap") {
            ForEach(PictureSource.available) { choice in
                Button(choice.title, systemImage: choice.symbol) { source = choice }
            }
        }
    }

    private func altText(_ file: MediaAsset) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            Text("Alt Text").font(.headline).foregroundStyle(Palette.text)
            TextField("Alt text", text: $alt, prompt: Text("What the picture shows"), axis: .vertical)
                .textFieldStyle(.plain)
                .lineLimit(1...4)
                .focused($isEditingAlt)
                .padding(10)
                .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
            Text(file.metaOwner.isEmpty ? "Saved as a draft when you leave the field." : "Saved as a draft, not published yet.")
                .font(.caption).foregroundStyle(Palette.muted)
        }
    }

    @ViewBuilder
    private func uses(_ file: MediaAsset) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(file.usage.isEmpty ? "Not in any post" : "In").font(.headline).foregroundStyle(Palette.text)
            if media.isUsageIncomplete {
                Text("Some posts couldn't be read.").font(.subheadline).foregroundStyle(Palette.muted)
            }
            ForEach(Array(file.usage.enumerated()), id: \.offset) { _, use in
                Button {
                    onOpenPost(use.path)
                } label: {
                    Label(
                        MediaShelf.postName(use) + (use.draft.isEmpty ? "" : " (draft)"), systemImage: "doc.text")
                }
                .pillStyle()
                .help(use.path)
            }
        }
    }

    private func saveAlt() {
        if hasAlt { media.saveAlt(id, alt) }
    }

    private func delete(_ question: Question) async {
        switch await media.delete(question.file, force: question.force) {
        case .deleted: onDeleted()
        case .refused(let uses): asking = Question(file: question.file, uses: uses)
        case .failed: break
        }
    }
}
