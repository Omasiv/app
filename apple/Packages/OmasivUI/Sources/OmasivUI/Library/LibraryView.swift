import OmasivInbox
import OmasivKit
import SwiftUI

enum LibrarySection: String, CaseIterable, Identifiable {
    case links, notes, maps

    var id: String { rawValue }
    var title: String { rawValue.capitalized }

    var symbol: String {
        switch self {
        case .links: "books.vertical"
        case .notes: "note.text"
        case .maps: "point.3.connected.trianglepath.dotted"
        }
    }
    var addTitle: String {
        switch self {
        case .links: "Save a link"
        case .notes: "New note"
        case .maps: "New map"
        }
    }
    /// Beside the list when nothing is open.
    var chooseTitle: String {
        switch self {
        case .links: "Choose a link"
        case .notes: "Choose a note"
        case .maps: "Choose a map"
        }
    }
}

/// The links, the notes and the maps in the Library (ADR 0132, 0135, 0142). The list is beside the open item where there is
/// room, and the item opens over the list elsewhere.
struct LibraryView: View {
    let model: AppModel

    @State private var section = LibrarySection.links
    @State private var open: LibraryPlace?
    /// What was opened from a map, over it. Beside a list it takes the map's place instead.
    @State private var overMap: LibraryPlace?
    @State private var deletingMap: MapToDelete?
    @State private var deletingNote: NoteToDelete?
    @State private var words = ""
    @FocusState private var isSearching: Bool
    @State private var form: LibraryForm?
    @State private var settingsForm: SettingsForm?
    @State private var deleting: SavedItemSummary?
    @State private var size = CGSize.zero
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL

    private var status: RepositoryStatus? { model.repositories[.library] }
    private var shape: LayoutShape { LibraryLayouts.shape(target: layoutTarget, size: size) }
    private var isSplit: Bool {
        if case .split = shape { return true }
        return false
    }
    /// The open Duo shows the toolbar in its side rail. It has the open item's buttons, and the panel has the list's (ADR 0137).
    private var isOpenDuo: Bool { isSplit && [.duoBook, .duoFull].contains(layoutTarget) }

    /// The map that is open beside the list. It is behind the whole page, so the panel does not cut it off. On the Mac it is in
    /// its own column (ADR 0144).
    private var mapBeside: LibraryPlace? {
        guard isSplit, layoutTarget != .mac, case .map = open else { return nil }
        return open
    }

    var body: some View {
        page
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page.ignoresSafeArea())
            .background {
                GeometryReader { proxy in Color.clear.task(id: proxy.size) { size = proxy.size } }
            }
            .navigationTitle("Library")
            .toolbar { tools }
            #if os(iOS)
                .modifier(
                    LibrarySplitHeader(
                        isEnabled: layoutTarget == .iPad && isSplit, isOpenDuo: isOpenDuo, isSplit: isSplit))
            #else
                .barBesidePanel(isOpenDuo, isTitleLarge: isSplit)
            #endif
            #if os(macOS)
                // The list scrolls in its panel and does not reach the bar, and then the system's bar is grey. A colour
                // for the bar would cover the sidebar's part of it too, so it has none, and the page shows.
                .toolbarBackground(isSplit ? .hidden : .automatic, for: .windowToolbar)
            #endif
            .navigationDestination(
                item: Binding(get: { isSplit ? nil : open }, set: { if !isSplit { open = $0 } })
            ) { place in
                pushed(place, in: $open)
                    .navigationDestination(item: $overMap) { pushed($0, in: $overMap) }
            }
            .onChange(of: open) { overMap = nil }
            .libraryFormSheet(model: model, form: $form) { open = .map($0) }
            .settingsFormSheet(model: model, form: $settingsForm)
            .confirmsDeleting($deleting, model: model) { if open == .link($0) { open = nil } }
            .confirmsDeletingNote($deletingNote, model: model) { if open == .note($0) { open = nil } }
            .confirmsDeletingMap($deletingMap, model: model) { if open == .map($0) { open = nil } }
            .task {
                await model.readLibrary()
                await model.takeSharedItems()
            }
            .onChange(of: status?.isSet) { _, isSet in
                if isSet == true { Task { await model.takeSharedItems() } }
            }
    }

    @ViewBuilder
    private var page: some View {
        if let status {
            if !status.isSet {
                LibrarySetupView(model: model, status: status) { settingsForm = $0 }
            } else {
                ZStack {
                    if let mapBeside { detail(mapBeside, in: $open) }
                    panes
                }
                #if os(macOS)
                    // Nothing hides what would scroll behind the title.
                    .clipShape(Rectangle().inset(by: isSplit ? 0 : -1000))
                #elseif os(iOS)
                    // The bar has no background on the iPad, so a page stops at its foot. The other sides are free, and a
                    // map goes on behind the bar.
                    .clipShape(
                        Rectangle().inset(by: -1000)
                            .offset(y: layoutTarget == .iPad && isSplit && mapBeside == nil ? 1000 : 0))
                #endif
            }
        } else if let problem = model.repositoryProblems[.library] {
            ContentUnavailableView(
                "The Library can't be read", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else {
            ProgressView()
        }
    }

    private var panes: some View {
        AdaptiveScreen(shape: shape) {
            if isSplit {
                ListPanel(isAtScreenEdge: isOpenDuo, isSearching: isSearching) {
                    if isOpenDuo { PanelTitle(title: "Library") { addButton } }
                    sections
                    PanelSearchField(prompt: searchPrompt, text: $words, isFocused: $isSearching)
                } content: {
                    list
                }
            } else {
                list.searchable(text: $words, prompt: searchPrompt)
            }
        } secondary: {
            if mapBeside != nil {
                // The map is behind the panes, and gets the presses.
                Color.clear.allowsHitTesting(false)
            } else if let open {
                detail(open, in: $open)
            } else {
                ContentUnavailableView(
                    section.chooseTitle, systemImage: section.symbol,
                    description: Text("The one you open shows here."))
            }
        }
    }

    private func pushed(_ place: LibraryPlace, in shown: Binding<LibraryPlace?>) -> some View {
        detail(place, in: shown)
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
                panel: mapBeside != nil ? LibraryLayouts.panelWidth(shape, total: size.width) : nil,
                onOpen: { if isSplit { open = $0 } else { overMap = $0 } },
                onClose: { shown.wrappedValue = nil }
            ).id(place)
        }
    }

    private var searchPrompt: String { "Search \(section.rawValue)" }

    private var sections: some View {
        PillSegments(
            title: "Show", options: LibrarySection.allCases, label: \.title,
            selection: Binding(
                get: { section },
                set: { new in
                    guard new != section else { return }
                    section = new
                    words = ""
                    open = nil
                }))
    }

    private var addButton: some View {
        Button {
            switch section {
            case .links: form = .save
            case .notes: newNote()
            case .maps: form = .newMap
            }
        } label: {
            Label(section.addTitle, systemImage: "plus")
        }
        .help(section.addTitle)
    }

    private var list: some View {
        List {
            if !isSplit {
                sections
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
            }
            notices
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            switch section {
            case .links: links
            case .notes: notes
            case .maps: maps
            }
        }
        #if os(iOS)
            .listStyle(.plain)
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
        .safeAreaInset(edge: .bottom, spacing: 0) {
            if let line = LibrarySync(status, work: model.repositoryWork[.library]) {
                LibrarySyncLine(sync: line) { Task { await sync() } }
                    // The rows end above it, and do not show through.
                    .background(isSplit ? Palette.sunk : Palette.page)
                    .overlay(alignment: .top) { Palette.line.frame(height: 1) }
            }
        }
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

    /// - Parameter isCard: it stands out from the rows under it.
    private func placeRow(
        _ place: LibraryPlace, isCard: Bool = false, @ViewBuilder content: () -> some View
    ) -> some View {
        let isOpen = isSplit && isShown(place)
        let card = isSplit ? Palette.page : Palette.sunk
        return Button {
            if !isShown(place) { open = place }
        } label: {
            VStack(alignment: .leading, spacing: 3) { content() }
                .padding(.vertical, isCard ? 8 : 4)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
                .accessibilityElement(children: .combine)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isOpen ? .isSelected : [])
        // The lines start at the same place, also under a row that starts with a symbol.
        .alignmentGuide(.listRowSeparatorLeading) { _ in 0 }
        .listRowSeparator(isSplit || isCard ? .hidden : .automatic)
        .listRowInsets(EdgeInsets(top: 6, leading: 20, bottom: 6, trailing: 20))
        .panelRowBackground(isOpen ? Palette.accent.opacity(0.18) : isCard ? card : Color.clear)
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
        .listRowSeparator(isSplit ? .hidden : .automatic)
        .listRowInsets(EdgeInsets(top: 6, leading: 20, bottom: 6, trailing: 20))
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

    @ToolbarContentBuilder
    private var tools: some ToolbarContent {
        if status?.isSet == true, !isOpenDuo {
            ToolbarItem(placement: .primaryAction) { addButton }
        }
    }

    private func sync() async {
        // A failure shows above the links.
        try? await model.syncRepository(.library)
        if model.repositoryConflicts[.library] != nil { settingsForm = .repositoryConflicts(.library) }
    }
}

#if os(iOS)
    /// Both panes share one toolbar, so its title must have a fixed position independent of either scroll edge.
    private struct LibrarySplitHeader: ViewModifier {
        let isEnabled: Bool
        let isOpenDuo: Bool
        let isSplit: Bool

        @ViewBuilder
        func body(content: Content) -> some View {
            if #available(anyAppleOS 26, *), isEnabled {
                content
                    .toolbarTitleDisplayMode(.inline)
                    .toolbar(removing: .title)
                    .toolbar {
                        ToolbarItem(placement: .topBarLeading) {
                            Text("Library")
                                .font(.title2.weight(.bold))
                                .foregroundStyle(Palette.text)
                                .accessibilityAddTraits(.isHeader)
                                // The bar makes a text narrower than its words.
                                .fixedSize()
                        }
                        .sharedBackgroundVisibility(.hidden)
                    }
                    .toolbarBackground(.hidden, for: .navigationBar)
                    .scrollEdgeEffectHidden(true, for: .top)
            } else {
                content.barBesidePanel(isOpenDuo, isTitleLarge: isSplit)
            }
        }
    }
#endif

/// Asks where to keep the Library before anything is saved in it. A copy started here could not take the place of a
/// repository the user has already (ADR 0131).
private struct LibrarySetupView: View {
    let model: AppModel
    let status: RepositoryStatus
    let open: (SettingsForm) -> Void

    var body: some View {
        let row = RepositoryRow(kind: .library, status: status, offer: model.offeredRepository(.library))
        ContentUnavailableView {
            Label("Set up your Library", systemImage: "books.vertical")
        } description: {
            Text("Save links with a copy of their text, and write notes.")
            Text(row.offer ?? row.note)
            if !model.waitingItems.isEmpty {
                Text(
                    model.waitingItems.count == 1
                        ? "1 shared item waits until then."
                        : "\(model.waitingItems.count) shared items wait until then.")
            }
            if let problem = model.repositoryProblems[.library] { Text(problem).foregroundStyle(Palette.red) }
        } actions: {
            if let work = model.repositoryWork[.library] {
                ProgressView(work)
            } else {
                VStack(spacing: 10) {
                    ForEach(row.actions, id: \.self) { action in
                        Button(action.title) { press(action) }.pillStyle()
                    }
                }
            }
        }
    }

    private func press(_ action: RepositoryRow.Action) {
        switch action {
        case .start: Task { try? await model.startRepository(.library) }
        case .useOffer:
            guard let offer = model.offeredRepository(.library) else { return }
            Task { try? await model.useRepository(.library, url: offer.url, account: offer.accountID) }
        default: open(.repository(.library, .use))
        }
    }
}
