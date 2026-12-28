import OmasivInbox
import OmasivKit
import SwiftUI

enum LibrarySection: String, CaseIterable, Identifiable {
    case links, notes, maps, media

    var id: String { rawValue }
    var title: String { rawValue.capitalized }

    var symbol: String {
        switch self {
        case .links: "books.vertical"
        case .notes: "note.text"
        case .maps: "point.3.connected.trianglepath.dotted"
        case .media: "photo.on.rectangle"
        }
    }
    var addTitle: String {
        switch self {
        case .links: "Save a link"
        case .notes: "New note"
        case .maps: "New map"
        case .media: "Add a picture"
        }
    }
    /// Beside the list when nothing is open.
    var chooseTitle: String {
        switch self {
        case .links: "Choose a link"
        case .notes: "Choose a note"
        case .maps: "Choose a map"
        case .media: "Choose a picture"
        }
    }
}

/// The links, the notes and the maps in the Library (ADR 0132, 0135, 0142). The list is beside the open item where there is
/// room, and the item opens over the list elsewhere.
struct LibraryView: View {
    let model: AppModel

    /// Links, notes, maps or media. The sidebar or the phone's list of them chooses it (ADR 0168).
    @Binding var section: LibrarySection
    @State private var open: LibraryPlace?
    /// What was opened from a map, over it. Beside a list it takes the map's place instead, but for a post started from
    /// an idea.
    @State private var overMap: LibraryPlace?
    @Environment(\.postSidebar) private var postSidebar
    @State private var deletingMap: MapToDelete?
    @State private var deletingNote: NoteToDelete?
    @State private var words = ""
    @FocusState private var isSearching: Bool
    @State private var form: LibraryForm?
    @State private var settingsForm: SettingsForm?
    @State private var deleting: SavedItemSummary?
    @State private var pictureSource: PictureSource?
    @State private var pictureProblem: String?
    /// Pictures picked to be deleted together (ADR 0171). The Mac selects as Finder does, with Command and Shift; the
    /// iPhone and the iPad have a Select button, as Photos does.
    @State private var isSelectingPictures = false
    /// Where a Shift-click range starts on the Mac.
    @State private var pictureAnchor: String?
    /// The grid takes the keys after a click, so that Escape, Delete and Command-A act on it.
    @FocusState private var isGridFocused: Bool
    /// The list's frame and where the grid starts, so that the grid reaches the list's foot and a click below the
    /// pictures clears the selection.
    @State private var listFrame = CGRect.zero
    @State private var gridTop: CGFloat = 0
    @State private var selectedPictures: Set<String> = []
    @State private var deletingPictures: PicturesToDelete?
    @State private var size = CGSize.zero
    /// Where the page starts in the window, for a split on the crease.
    @State private var minX: CGFloat = 0
    @Environment(\.creaseX) private var creaseX
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(OpenPane.self) private var openPane: OpenPane?
    @Environment(MenuBoard.self) private var menus: MenuBoard?
    @Environment(\.openURL) private var openURL

    private var status: RepositoryStatus? { model.repositories[.library] }
    private var shape: LayoutShape { LibraryLayouts.shape(target: layoutTarget, size: size) }
    private var isSplit: Bool {
        if case .split = shape { return true }
        return false
    }
    /// The open Duo shows the toolbar in its side rail. It has the open item's buttons, and the panel has the list's (ADR 0137).
    private var isOpenDuo: Bool { isSplit && [.duoBook, .duoFull].contains(layoutTarget) }

    private var listWidth: CGFloat? { LibraryLayouts.listWidth(shape, total: size.width, minX: minX, crease: creaseX) }
    /// On the iPad and the open Duo a map goes on behind the bar (ADR 0144).
    private var isMapBeside: Bool {
        guard isSplit, layoutTarget != .mac, case .map = open else { return false }
        return true
    }

    var body: some View {
        page
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page.ignoresSafeArea())
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.frame(in: .global)) {
                        (size, minX) = (proxy.size, proxy.frame(in: .global).minX)
                    }
                }
            }
            .onChange(of: listWidth, initial: true) { _, width in openPane?.lead = width ?? 0 }
            .navigationTitle(pageTitle)
            .twoPaneBar(
                target: layoutTarget, listWidth: status?.isSet == true ? listWidth : nil,
                textEdge: PaneRow.textEdge(), showsButtons: status?.isSet == true
            ) {
                Text(pageTitle)
            } buttons: {
                if isSelectingPictures {
                    // The open Duo has no bar at the foot, so the trash is here.
                    if isOpenDuo {
                        Button("Delete", systemImage: "trash", role: .destructive) { deleteSelectedPictures() }
                            .disabled(selectedPictures.isEmpty)
                    }
                    Button("Done", systemImage: "checkmark") { endSelecting() }
                        .help("Done")
                } else {
                    RepositorySyncButton(model: model, kind: .library)
                    // On the open Duo, Select is at the top of the list.
                    if section == .media { if isOpenDuo { moreMenu } else { mediaButtons } }
                    addButton
                }
            }
            #if os(iOS)
                .toolbar {
                    if isSelectingPictures, !isOpenDuo {
                        ToolbarItem(placement: .bottomBar) {
                            Button("Delete", systemImage: "trash", role: .destructive) { deleteSelectedPictures() }
                                .disabled(selectedPictures.isEmpty)
                        }
                    }
                }
            #endif
            .navigationDestination(
                item: Binding(get: { isSplit ? nil : open }, set: { if !isSplit { open = $0 } })
            ) { place in
                pushed(place, in: $open)
                    .navigationDestination(item: $overMap) { pushed($0, in: $overMap) }
            }
            .navigationDestination(
                item: Binding(get: { isSplit ? overMap : nil }, set: { if isSplit { overMap = $0 } })
            ) { pushed($0, in: $overMap) }
            .onChange(of: open) { overMap = nil }
            .libraryFormSheet(model: model, form: $form) { open = .map($0) }
            .settingsFormSheet(model: model, form: $settingsForm)
            .confirmsDeleting($deleting, model: model) { if open == .link($0) { open = nil } }
            .confirmsDeletingNote($deletingNote, model: model) { if open == .note($0) { open = nil } }
            .confirmsDeletingMap($deletingMap, model: model) { if open == .map($0) { open = nil } }
            .confirmsDeletingPictures($deletingPictures, model: model) { links in
                if case .picture(let link) = open, links.contains(link) { open = nil }
                endSelecting()
            } onFailed: { pictureProblem = $0 }
            .notePicturePicker(source: $pictureSource) { data in
                Task {
                    do {
                        if let link = try await model.addLibraryPicture(data) { open = .picture(link) }
                    } catch {
                        pictureProblem = (error as? OmasivError)?.message ?? error.localizedDescription
                    }
                }
            }
            .alert(
                "Something went wrong with the pictures",
                isPresented: Binding(get: { pictureProblem != nil }, set: { if !$0 { pictureProblem = nil } })
            ) {
                Button("OK", role: .cancel) {}
            } message: {
                Text(pictureProblem ?? "")
            }
            .task(id: Asked(request: menus?.request, section: section, isSet: status?.isSet)) { takeRequest() }
            .task(id: section) { if section == .media { await model.readLibraryPictures() } }
            #if os(macOS)
                // The Mac's selection and the open picture are one: opening something else, or closing it, clears it.
                .onChange(of: open) { _, now in
                    if case .picture(let link) = now {
                        if !selectedPictures.contains(link) { selectedPictures = [link] }
                    } else if now != nil || selectedPictures.count == 1 {
                        selectedPictures = []
                    }
                }
            #endif
            .onChange(of: model.libraryPictures?.map(\.link)) { _, links in
                selectedPictures.formIntersection(links ?? [])
            }
            .onChange(of: section) {
                endSelecting()
                words = ""
                open = nil
            }
            .task {
                await model.readLibrary()
                await model.takeSharedItems()
            }
            .onChange(of: status?.isSet) { _, isSet in
                if isSet == true { Task { await model.takeSharedItems() } }
            }
    }

    /// What a menu item asked for, and what it waits for: its list, and the Library's status.
    private struct Asked: Equatable {
        let request: MenuBoard.Request?
        let section: LibrarySection
        let isSet: Bool?
    }

    /// Starts what a menu item asked for (ADR 0236). A task and not a change handler: opening another list closes what is
    /// open, and this has to come after it.
    private func takeRequest() {
        guard let menus, let request = menus.request, request.section == section, let isSet = status?.isSet else { return }
        menus.request = nil
        // The page says how to set the Library up.
        guard isSet else { return }
        switch request {
        case .newNote: newNote()
        case .scratchpad: open = .note(NoteSession.scratchpad)
        case .saveLink: form = .save
        case .newMap: form = .newMap
        case .open(let place): open = place
        case .newPost: break
        }
    }

    @ViewBuilder
    private var page: some View {
        if let status {
            if !status.isSet {
                RepositorySetupView(
                    model: model, kind: .library, status: status, symbol: "books.vertical",
                    text: "Save links with a copy of their text, and write notes."
                ) { settingsForm = $0 }
            } else {
                panes.paneDivider(at: listWidth)
            }
        } else if let problem = model.repositoryProblems[.library] {
            ContentUnavailableView(
                "The Library can't be read", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else {
            ProgressView()
        }
    }

    private var panes: some View {
        AdaptiveScreen(shape: shape, gap: 0) {
            if isSplit {
                ListPanel(isAtScreenEdge: isOpenDuo, isSearching: isSearching) {
                    if isOpenDuo {
                        // The list's buttons are in the rail; Select is at the top of the list, as on the closed Duo.
                        PanelTitle(title: pageTitle, word: selectWord) { EmptyView() }
                    }
                    PanelSearchField(prompt: searchPrompt, text: $words, isFocused: $isSearching)
                } content: {
                    list
                }
            } else {
                list.searchable(text: $words, prompt: searchPrompt)
            }
        } secondary: {
            Group {
                if section == .media, selectedPictures.count > 1 {
                    PictureStack(
                        model: model, links: Array(selectedPictures).sorted(), onDelete: deleteSelectedPictures)
                } else if let open {
                    detail(open, in: $open)
                } else {
                    ContentUnavailableView(
                        section.chooseTitle, systemImage: section.symbol,
                        description: Text("The one you open shows here."))
                }
            }
            .openPaneEdges(target: layoutTarget, isOpen: open != nil, isBehindBar: isMapBeside)
        }
    }

    private func pushed(_ place: LibraryPlace, in shown: Binding<LibraryPlace?>) -> some View {
        detail(place, in: shown)
            // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
            .environment(\.postSidebar, postSidebar)
            .background(Palette.page.ignoresSafeArea())
            #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
            #endif
    }

    /// A new identity for each, so that a note is saved when another one takes its place.
    @ViewBuilder
    private func detail(_ place: LibraryPlace, in shown: Binding<LibraryPlace?>) -> some View {
        switch place {
        case .link(let id): SavedItemView(model: model, id: id) { shown.wrappedValue = nil }.id(place)
        case .note(let key):
            NoteView(
                model: model, key: key, onOpen: { shown.wrappedValue = $0 }, onClose: { shown.wrappedValue = nil }
            ).id(place)
        case .map(let id):
            MapPage(
                model: model, id: id,
                fillsEdges: isMapBeside,
                onOpen: {
                    // A post started from an idea opens over the map on every device, so Back is the map (ADR 0251).
                    if case .draft = $0 { overMap = $0 } else if isSplit { open = $0 } else { overMap = $0 }
                },
                onClose: { shown.wrappedValue = nil }
            ).id(place)
        case .picture(let link):
            LibraryPictureView(
                model: model, link: link, onOpen: { shown.wrappedValue = $0 }, onClose: { shown.wrappedValue = nil }
            ).id(place)
        case .draft(let idea):
            SitePostView(
                model: model, siteID: idea.siteID.uuidString, path: "", address: "", collection: idea.collection,
                onOpenPost: { shown.wrappedValue = .post(site: idea.siteID.uuidString, path: $0, address: "") },
                onClose: { shown.wrappedValue = nil }, idea: idea
            ).id(place)
        case .post(let site, let path, let address):
            SitePostView(
                model: model, siteID: site, path: path, address: address,
                onOpenPost: { shown.wrappedValue = .post(site: site, path: $0, address: "") },
                onClose: { shown.wrappedValue = nil }
            ).id(place)
        }
    }

    /// The Library's pictures, as a grid (ADR 0167).
    @ViewBuilder
    private var media: some View {
        if let all = model.libraryPictures {
            if all.isEmpty {
                ContentUnavailableView {
                    Label("No pictures yet", systemImage: LibrarySection.media.symbol)
                } description: {
                    Text("Pictures you add to notes are kept here, in the Library.")
                } actions: {
                    PictureSourceMenu(source: $pictureSource) { Text("Add a picture") }
                        .menuIndicator(.hidden)
                        .fixedSize()
                        .pillStyle()
                }
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            } else {
                LazyVGrid(columns: [GridItem(.adaptive(minimum: 96), spacing: 8)], spacing: 8) {
                    ForEach(all, id: \.link) { picture in
                        let isPicked = selectedPictures.contains(picture.link)
                        Button {
                            tapPicture(picture.link, in: all)
                        } label: {
                            PictureThumb(store: model.notePictures, link: picture.link, isUnused: picture.usedBy.isEmpty)
                                .overlay {
                                    if isPicked || (selectedPictures.isEmpty && open == .picture(picture.link)) {
                                        RoundedRectangle(cornerRadius: 10).stroke(Palette.accent, lineWidth: 3)
                                    }
                                }
                                .overlay(alignment: .bottomTrailing) {
                                    if isSelectingPictures {
                                        Image(systemName: isPicked ? "checkmark.circle.fill" : "circle")
                                            .font(.title3)
                                            .symbolRenderingMode(.palette)
                                            .foregroundStyle(.white, isPicked ? Palette.accent : .black.opacity(0.35))
                                            .padding(6)
                                    }
                                }
                        }
                        .buttonStyle(.plain)
                        .contextMenu {
                            if !isSelectingPictures {
                                // On a picked picture it acts on all the picked ones, as Finder does.
                                let links = isPicked && selectedPictures.count > 1 ? Array(selectedPictures).sorted() : [picture.link]
                                Button(
                                    links.count > 1 ? "Delete \(links.count) Pictures" : "Delete", systemImage: "trash",
                                    role: .destructive
                                ) {
                                    deletingPictures = PicturesToDelete(links, in: all)
                                }
                            }
                        }
                        .accessibilityLabel(LibraryPictureView.describe(picture))
                        .accessibilityAddTraits(isPicked ? .isSelected : [])
                    }
                }
                #if os(macOS)
                    // A click on the space around the pictures clears the selection, as in Finder.
                    .frame(maxWidth: .infinity, minHeight: max(0, listFrame.maxY - gridTop - 12), alignment: .top)
                    .onGeometryChange(for: CGFloat.self) { $0.frame(in: .global).minY } action: { top in
                        // Only where the grid starts unscrolled: scrolling must not grow it.
                        if top >= listFrame.minY { gridTop = top }
                    }
                    .contentShape(Rectangle())
                    .onTapGesture { selectPictures([]) }
                    .focusable()
                    .focused($isGridFocused)
                    .focusEffectDisabled()
                    .onDeleteCommand { deleteSelectedPictures() }
                    .onCommand(#selector(NSResponder.selectAll(_:))) { selectPictures(Set(all.map(\.link))) }
                    .onExitCommand { selectPictures([]) }
                #endif
                .listRowInsets(PaneRow.insets())
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            }
        } else {
            ProgressView().frame(maxWidth: .infinity).listRowBackground(Color.clear)
        }
    }

    private var unusedPictures: [String] {
        (model.libraryPictures ?? []).filter(\.usedBy.isEmpty).map(\.link)
    }

    private var pageTitle: String {
        isSelectingPictures
            ? (selectedPictures.isEmpty ? "Select Pictures" : "\(selectedPictures.count) Selected") : section.title
    }

    /// The Mac selects with clicks; the iPhone and the iPad have Select. Both have a menu to delete unused pictures.
    @ViewBuilder
    private var mediaButtons: some View {
        moreMenu
        #if os(iOS)
            Button {
                startSelecting()
            } label: {
                Text("Select").padding(.horizontal, 8)
            }
            .disabled(model.libraryPictures?.isEmpty != false)
        #endif
    }

    /// Select as its own capsule in the open Duo's panel, where the list's buttons are.
    private var selectWord: (title: String, isEnabled: Bool, run: () -> Void)? {
        guard section == .media, !isSelectingPictures else { return nil }
        return ("Select", model.libraryPictures?.isEmpty == false, startSelecting)
    }

    private func startSelecting() {
        selectedPictures = []
        isSelectingPictures = true
    }

    private var moreMenu: some View {
        Menu {
            Button("Delete Unused Pictures", systemImage: "trash", role: .destructive) {
                deletingPictures = PicturesToDelete(unusedPictures, in: model.libraryPictures)
            }
            .disabled(unusedPictures.isEmpty)
        } label: {
            Label("More", systemImage: "ellipsis")
        }
        .menuIndicator(.hidden)
        .help("More")
    }

    /// A tap picks a picture while selecting. On the Mac, Command adds or takes one away and Shift picks a run, as in
    /// Finder; a plain click picks one and opens it.
    private func tapPicture(_ link: String, in all: [LibraryPicture]) {
        if isSelectingPictures {
            if selectedPictures.contains(link) { selectedPictures.remove(link) } else { selectedPictures.insert(link) }
            return
        }
        #if os(macOS)
            isGridFocused = true
            let keys = NSEvent.modifierFlags
            var picked = selectedPictures
            if keys.contains(.command) {
                if picked.contains(link) { picked.remove(link) } else { picked.insert(link) }
                pictureAnchor = link
            } else if keys.contains(.shift), let anchor = pictureAnchor,
                let from = all.firstIndex(where: { $0.link == anchor }), let to = all.firstIndex(where: { $0.link == link })
            {
                picked = Set(all[min(from, to)...max(from, to)].map(\.link))
            } else {
                picked = [link]
                pictureAnchor = link
            }
            selectPictures(picked)
        #else
            open = .picture(link)
        #endif
    }

    /// One picked picture is open; several show as a stack; none shows nothing.
    private func selectPictures(_ picked: Set<String>) {
        selectedPictures = picked
        if picked.isEmpty { pictureAnchor = nil }
        open = picked.count == 1 ? .picture(picked.first!) : nil
    }

    private func deleteSelectedPictures() {
        let links = selectedPictures
        guard !links.isEmpty else { return }
        deletingPictures = PicturesToDelete(Array(links).sorted(), in: model.libraryPictures)
    }

    private func endSelecting() {
        isSelectingPictures = false
        selectedPictures = []
        pictureAnchor = nil
    }

    private var searchPrompt: String { "Search \(section.rawValue)" }

    @ViewBuilder
    private var addButton: some View {
        if section == .media {
            // Where a picture comes from is the first choice, as in Apple's apps.
            PictureSourceMenu(source: $pictureSource) {
                Label(section.addTitle, systemImage: "plus")
            }
            .help(section.addTitle)
        } else {
            addAction
        }
    }

    private var addAction: some View {
        Button {
            switch section {
            case .links: form = .save
            case .notes: newNote()
            case .maps: form = .newMap
            case .media: break
            }
        } label: {
            Label(section.addTitle, systemImage: "plus")
        }
        .help(section.addTitle)
    }

    private var list: some View {
        List {
            notices
                .listRowInsets(PaneRow.insets())
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            switch section {
            case .links: links
            case .notes: notes
            case .maps: maps
            case .media: media
            }
        }
        #if os(iOS)
            .listStyle(.plain)
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
        .onGeometryChange(for: CGRect.self) { $0.frame(in: .global) } action: { listFrame = $0 }
        .syncBubble(model: model, kind: .library)
    }

    @ViewBuilder
    private var links: some View {
        let waiting = SavedRow.matching(model.waitingItems, words)
        let found = SavedRow.matching(model.savedItems ?? [], words)
        ForEach(waiting) { waitingRow($0) }
        ForEach(found, id: \.id) { item in
            row(item)
        }
        if let all = model.savedItems, found.isEmpty, waiting.isEmpty {
            if all.isEmpty, model.waitingItems.isEmpty {
                ContentUnavailableView {
                    Label("Nothing saved yet", systemImage: "books.vertical")
                } description: {
                    Text("Save a link to keep a copy of its text, with your note.")
                } actions: {
                    Button("Save a link") { form = .save }.pillStyle()
                }
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            } else {
                ContentUnavailableView.search(text: words).listRowBackground(Color.clear)
            }
        }
    }

    @ViewBuilder
    private var notes: some View {
        if let all = model.notes {
            let found = NoteRow.all(all, sessions: model.noteSessions, words: words)
            if words.trimmed.isEmpty { scratchpadRow }
            ForEach(found) { noteRow($0) }
            if found.isEmpty {
                if words.trimmed.isEmpty {
                    ContentUnavailableView {
                        Label("No notes yet", systemImage: "note.text")
                    } actions: {
                        Button("New note") { newNote() }.pillStyle()
                    }
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                } else {
                    ContentUnavailableView.search(text: words).listRowBackground(Color.clear)
                }
            }
            ForEach(model.noteProblems, id: \.path) { problem in
                Text("\(problem.path) can't be read: \(problem.message)")
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                    .listRowBackground(Color.clear)
            }
        }
    }

    @ViewBuilder
    private var maps: some View {
        if let all = model.maps {
            let found = MapRow.all(all, words: words)
            ForEach(found) { mapRow($0) }
            if found.isEmpty {
                if words.trimmed.isEmpty {
                    ContentUnavailableView {
                        Label("No maps yet", systemImage: LibrarySection.maps.symbol)
                    } description: {
                        Text("A map shows how your notes and links are connected.")
                    } actions: {
                        Button("New map") { form = .newMap }.pillStyle()
                    }
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
                } else {
                    ContentUnavailableView.search(text: words).listRowBackground(Color.clear)
                }
            }
            ForEach(model.mapProblems, id: \.path) { problem in
                Text("\(problem.path) can't be read: \(problem.message)")
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
                    .listRowBackground(Color.clear)
            }
        }
    }

    private func mapRow(_ row: MapRow) -> some View {
        placeRow(.map(row.id)) {
            Text(row.title).fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(2)
            Text(row.details).font(.subheadline).foregroundStyle(Palette.muted)
        }
        .contextMenu {
            Button("Delete", systemImage: "trash", role: .destructive) {
                deletingMap = MapToDelete(id: row.id, title: row.title)
            }
        }
        .swipeActions(edge: .trailing) {
            // It asks first, so it has no destructive role: the list would take the row away at once.
            Button {
                deletingMap = MapToDelete(id: row.id, title: row.title)
            } label: {
                Label("Delete", systemImage: "trash")
            }
            .tint(Palette.dangerFill)
        }
    }

    private var scratchpadRow: some View {
        let key = NoteSession.scratchpad
        let session = model.noteSession(key)
        let text = NoteRow.excerpt(session?.content.body ?? model.scratchpad?.body ?? "")
        return placeRow(.note(key), isCard: true) {
            Label("Scratchpad", systemImage: "pencil.and.scribble").fontWeight(.semibold).foregroundStyle(Palette.text)
            Text(text.isEmpty ? "A place to think as you go" : text)
                .font(.subheadline)
                .foregroundStyle(Palette.muted)
                .lineLimit(2)
            if session?.conflict != nil || session?.problem != nil {
                Text("Not saved").font(.subheadline).foregroundStyle(Palette.red)
            }
        }
    }

    private func noteRow(_ row: NoteRow) -> some View {
        placeRow(.note(row.id)) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(row.title).fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(1)
                Spacer(minLength: 0)
                Text(row.day).font(.footnote).foregroundStyle(Palette.muted).fixedSize()
            }
            if !row.excerpt.isEmpty {
                Text(row.excerpt).font(.subheadline).foregroundStyle(Palette.muted).lineLimit(2)
            }
            if row.needsAttention { Text("Not saved").font(.footnote).foregroundStyle(Palette.red) }
            if !row.tags.isEmpty {
                Text(row.tags).font(.footnote).foregroundStyle(Palette.accent).lineLimit(1)
            }
        }
        .contextMenu {
            Button("Copy the text", systemImage: "doc.on.doc") {
                let body = model.noteSession(row.id)?.content.body ?? model.notes?.first { $0.id == row.id }?.body
                copyToPasteboard(body ?? "")
            }
            Divider()
            Button("Delete", systemImage: "trash", role: .destructive) {
                deletingNote = NoteToDelete(key: row.id, title: row.title)
            }
        }
        .swipeActions(edge: .trailing) {
            // It asks first, so it has no destructive role: the list would take the row away at once.
            Button {
                deletingNote = NoteToDelete(key: row.id, title: row.title)
            } label: {
                Label("Delete", systemImage: "trash")
            }
            .tint(Palette.dangerFill)
        }
    }

    private func placeRow(
        _ place: LibraryPlace, isCard: Bool = false, @ViewBuilder content: () -> some View
    ) -> some View {
        OpeningRow(isOpen: isShown(place), isSplit: isSplit, isCard: isCard, onOpen: { open = place }, content: content)
    }

    /// A note that was made while it is open has two names: the key it was opened with, and its id.
    private func isShown(_ place: LibraryPlace) -> Bool {
        if open == place { return true }
        guard case .note(let shown) = open, case .note(let key) = place, let session = model.noteSession(shown) else {
            return false
        }
        return session.key == key || session.noteID == key
    }

    private func newNote() { open = .note(NoteSession.newKey()) }

    /// What is waiting or went wrong, above the links.
    @ViewBuilder
    private var notices: some View {
        if let problem = model.savedProblem { Text(problem).foregroundStyle(Palette.red) }
        if let problem = model.repositoryProblems[.library] { Text(problem).foregroundStyle(Palette.red) }
        if model.savingLinks > 0 { working("Saving") }
        if model.repositoryConflicts[.library] != nil {
            Button("Some files changed on two devices. Choose versions") {
                settingsForm = .repositoryConflicts(.library)
            }
            .rowActionStyle()
        }
    }

    private func working(_ text: String) -> some View {
        HStack(spacing: 8) {
            ProgressView().controlSize(.small)
            Text(text).foregroundStyle(Palette.muted)
        }
        .accessibilityElement(children: .combine)
    }

    /// There is nothing to open yet, so it is not a button.
    private func waitingRow(_ item: SharedItem) -> some View {
        let row = SavedRow(item)
        return VStack(alignment: .leading, spacing: 3) {
            Text(row.title).fontWeight(.semibold).foregroundStyle(Palette.muted).lineLimit(3)
            Text(row.details).font(.subheadline).foregroundStyle(Palette.muted)
            if !row.note.isEmpty {
                Text(row.note).font(.subheadline).foregroundStyle(Palette.muted).lineLimit(2)
            }
        }
        .padding(.vertical, 4)
        .frame(maxWidth: .infinity, alignment: .leading)
        .contentShape(Rectangle())
        .accessibilityElement(children: .combine)
        .listRowInsets(PaneRow.insets())
        .listRowBackground(Color.clear)
        .contextMenu {
            if !item.url.isEmpty {
                Button("Copy link", systemImage: "link") { copyToPasteboard(item.url) }
            }
            if !item.text.isEmpty {
                Button("Copy text", systemImage: "doc.on.doc") { copyToPasteboard(item.text) }
            }
            Divider()
            Button("Don't save it", systemImage: "xmark", role: .destructive) { model.dropSharedItem(item.id) }
        }
    }

    private func row(_ item: SavedItemSummary) -> some View {
        let row = SavedRow(item)
        return placeRow(.link(item.id)) {
            Text(row.title)
                .fontWeight(.semibold)
                .foregroundStyle(Palette.text)
                .lineLimit(3)
            Text(row.details).font(.subheadline).foregroundStyle(Palette.muted)
            if !row.note.isEmpty {
                Text(row.note).font(.subheadline).foregroundStyle(Palette.text).lineLimit(2)
            }
        }
        .contextMenu { menu(item) }
        .swipeActions(edge: .trailing) {
            // It asks first, so it has no destructive role: the list would take the row away at once.
            Button {
                deleting = item
            } label: {
                Label("Delete", systemImage: "trash")
            }
            .tint(Palette.dangerFill)
        }
    }

    @ViewBuilder
    private func menu(_ item: SavedItemSummary) -> some View {
        if let url = SavedRow.webURL(item.url) {
            Button("Open the page", systemImage: "safari") { openURL(url) }
        }
        if let url = SavedRow.webURL(item.discussion), item.discussion != item.url {
            Button("Open the discussion", systemImage: "bubble.left.and.bubble.right") { openURL(url) }
        }
        Button("Copy link", systemImage: "link") { copyToPasteboard(item.url) }
        Button(item.note.isEmpty ? "Add a note" : "Edit the note", systemImage: "square.and.pencil") {
            form = .note(id: item.id, text: item.note)
        }
        Button("Fetch the copy again", systemImage: "arrow.clockwise") {
            Task { try? await model.refetchSavedItem(item.id) }
        }
        Divider()
        Button("Delete", systemImage: "trash", role: .destructive) { deleting = item }
    }
}
