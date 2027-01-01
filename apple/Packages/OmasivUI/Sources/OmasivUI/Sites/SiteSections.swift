import OmasivKit
import OmasivSync
import SwiftUI

/// One collection's posts: searched, sorted, filtered, and opened to read (ADR 0043, 0178). The Mac and the iPad show the
/// collection as a table with the post opening over it (ADR 0181, 0182); elsewhere it is this list, with the same rules and
/// bulk changes (ADR 0216), and a post is pushed.
struct EntriesView: View {
    let model: AppModel
    let site: Site
    /// The collection's name in the schema, and the title a person sees.
    let collection: String
    let title: String
    /// The open post's path, empty for a new post, kept by the open Duo's page, which has the one back button (ADR 0178).
    var openPost: Binding<String?>?

    @State private var list: EntryList?
    @State private var problem: String?
    @State private var words = ""
    /// The paths a search found in this collection; nil without a search.
    @State private var found: Set<String>?
    @State private var info: Collection?
    @State private var collections: [Collection] = []
    @State private var fields: [FieldDefinition] = []
    @State private var filters = EntryQuery.Filters()
    @State private var order = Self.newest
    @State private var isSelecting = false
    @State private var selection: Set<String> = []
    @State private var bulk: BulkKind?
    @State private var removing: EntryToRemove?
    /// The selection's cross-posts are being reviewed (ADR 0253).
    @State private var isCrossPosting = false
    @State private var showsTerms = false
    /// The open post's path, when the page above does not keep it.
    @State private var ownOpen: String?
    private var open: String? {
        get { openPost?.wrappedValue ?? ownOpen }
        nonmutating set { if let openPost { openPost.wrappedValue = newValue } else { ownOpen = newValue } }
    }
    @FocusState private var isSearching: Bool
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(MenuBoard.self) private var menus: MenuBoard?
    /// Beside a panel on the open Duo: the title and search are in the page, and a post opens in its place.
    @Environment(\.isBesidePanel) private var isBesidePanel

    var body: some View {
        if isBesidePanel {
            besidePanel
        } else if [.mac, .iPad].contains(layoutTarget), #available(macOS 14.4, iOS 17.4, *) {
            EntriesTable(model: model, site: site, collection: collection, title: title)
                // Its own table for each collection: going straight from one to another loads the new one's posts, and
                // starts with no filters or selection of the last one's.
                .id(collection)
        } else {
            alone
        }
    }

    /// The open Duo's pane. A post it opens is pushed over both panes by the page above (ADR 0178).
    private var besidePanel: some View {
        VStack(spacing: 0) {
            // On the page's edge, as its title and rows are.
            PanelSearchField(prompt: "Search \(title)", text: $words, isFocused: $isSearching)
                .padding(.horizontal, 20)
                .padding(.bottom, 6)
            entries
        }
        .pageTitle(pageTitle)
        .toolbar { bar }
        .pageBackground()
        .task { await load() }
        .task(id: words) { await search() }
    }

    /// The phone's list; a post is pushed over it.
    private var alone: some View {
        entries
        .navigationTitle(pageTitle)
        .navigationDestination(item: Binding(get: { open }, set: { open = $0 })) {
            post($0)
        }
        .searchable(text: $words, prompt: "Search \(title)")
        .toolbar { bar }
        .task { await load() }
        .task(id: words) { await search() }
    }

    /// The order without one in the collection's settings.
    private static let newest = EntryQuery.Order(key: "date", descending: true)
    private var view: ListView { info?.view ?? ListView(fields: [], sort: [], search: [], defaultSort: "", defaultOrder: "") }
    private var columns: [String] { EntryQuery.columns(view: view, fields: fields) }
    private var rows: [EntrySummary] { list?.entries ?? [] }
    private var isFiltered: Bool { EntryFilterMenu.isFiltered(filters) }
    /// The posts the search found, or all of them, filtered and in order.
    private var shown: [EntrySummary] {
        EntryQuery.apply(rows.filter { found?.contains($0.ref.path) ?? true }, filters: filters, order: order)
    }
    private var pageTitle: String {
        guard isSelecting else { return title }
        return selection.isEmpty ? "Select Posts" : "\(selection.count) Selected"
    }

    private var entries: some View {
        let shown = shown
        let columns = columns
        return List {
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
            if isFiltered { filterLine }
            if let list {
                Section {
                    ForEach(shown, id: \.ref.path) {
                        row(EntryRow($0), ref: $0.ref, line: EntryQuery.line($0, columns: columns))
                    }
                } footer: {
                    if list.truncated, found == nil {
                        Text("Showing the first \(list.entries.count) posts. Search finds any of them.")
                    }
                }
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity).listRowBackground(Color.clear)
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        .pageBackground()
        .overlay { if list != nil, shown.isEmpty { empty } }
        .refreshable { await load() }
        .offers(.page, isSelecting || open == "" ? [:] : [.newPost: { open = "" }])
        // A shortcut asked for a new post (ADR 0283). Once the posts are listed, as in the table.
        .task(id: TakesRequest(request: menus?.request, isReady: list != nil || problem != nil)) {
            guard list != nil || problem != nil, menus?.request == .newPost(site: site.id, collection: collection) else { return }
            menus?.request = nil
            open = ""
        }
        // Back at the list, it shows what the post changed.
        .onChange(of: open) { _, now in
            if now == nil { Task { await load() } }
        }
        .selectionCapsule(isShown: !selection.isEmpty) {
            BulkButtons(bulk: $bulk, fields: fields, canMove: collections.count > 1) { isCrossPosting = true }
        }
        // Only posts in sight are changed.
        .onChange(of: filters) { selection = [] }
        .onChange(of: found) { selection = [] }
        .confirmsRemovingEntry($removing, model: model, site: site) { Task { await load() } }
        .sheet(isPresented: $isCrossPosting) {
            OutboxReviewSheet(model: model, site: site, refs: selectedRefs) { endSelecting() }
        }
        .sheet(item: $bulk) { kind in
            BulkSheet(
                kind: kind, refs: selectedRefs, fields: fields,
                collections: collections.filter { $0.name != collection }
            ) { action in
                try await model.client.bulkEntries(
                    site, action: action, refs: selectedRefs, author: SitePostView.author(of: site, in: model))
            } onDone: {
                endSelecting()
                Task { await load() }
            }
        }
        .sheet(isPresented: $showsTerms, onDismiss: { Task { await load() } }) {
            TermsSheet(model: model, site: site, collection: collection, fields: fields)
        }
    }

    /// The filters in use, above the posts, with Clear.
    private var filterLine: some View {
        HStack(spacing: 8) {
            Text(EntryQuery.summary(filters, fields: fields)).foregroundStyle(Palette.text)
            Spacer(minLength: 0)
            Button("Clear") { filters = EntryQuery.Filters() }
                .buttonStyle(.borderless)
                .foregroundStyle(Palette.accent)
        }
        .font(.footnote)
        .listRowInsets(PaneRow.insets())
        .listRowBackground(Color.clear)
    }

    // MARK: Selecting

    private var selectedRefs: [EntryRef] { rows.filter { selection.contains($0.ref.path) }.map(\.ref) }

    private func toggle(_ id: String) {
        if selection.contains(id) { selection.remove(id) } else { selection.insert(id) }
    }

    private func endSelecting() {
        isSelecting = false
        selection = []
    }

    // MARK: The bar

    @ToolbarContentBuilder
    private var bar: some ToolbarContent {
        if isSelecting {
            ToolbarItem(placement: .primaryAction) {
                let all = Set(shown.map(\.ref.path))
                Button(selection == all ? "Deselect All" : "Select All", systemImage: "checklist") {
                    selection = selection == all ? [] : all
                }
                .help(selection == all ? "Deselect All" : "Select All")
                .disabled(all.isEmpty)
            }
            ToolbarItem(placement: .primaryAction) {
                Button("Done", systemImage: "checkmark") { endSelecting() }.help("Done")
            }
        } else {
            ToolbarItem(placement: .primaryAction) { listMenu }
            ToolbarItem(placement: .primaryAction) { newPost }
        }
    }

    /// Starts a blank post of the collection (ADR 0184, 0215).
    private var newPost: some View {
        Button {
            open = ""
        } label: {
            Label("New Post", systemImage: "plus")
        }
        .help("New Post")
    }

    /// In the middle of the page, as the Library's empty lists are.
    @ViewBuilder
    private var empty: some View {
        if isFiltered {
            ContentUnavailableView {
                Label("No posts match", systemImage: "line.3.horizontal.decrease")
            } actions: {
                Button("Clear Filters") { filters = EntryQuery.Filters() }.pillStyle()
            }
        } else if found != nil {
            ContentUnavailableView.search(text: words.trimmed)
        } else {
            ContentUnavailableView {
                Label("No posts yet", systemImage: "doc.text")
            } description: {
                Text("Posts in \(title) show here.")
            } actions: {
                Button { open = "" } label: { FilledPillLabel(title: "New Post") }.prominentPillStyle()
            }
        }
    }

    /// A post: a tap opens it, or picks it while selecting.
    private func row(_ row: EntryRow, ref: EntryRef, line: String) -> some View {
        let isPicked = selection.contains(row.id)
        return Button {
            if isSelecting { toggle(row.id) } else { open = row.id }
        } label: {
            HStack(spacing: 12) {
                if isSelecting { SelectionMark(isPicked: isPicked) }
                rowText(row, line: line)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .contextMenu {
            if !isSelecting {
                Button("Open", systemImage: "doc.text") { open = row.id }
                Button("Select", systemImage: "checkmark.circle") {
                    isSelecting = true
                    selection = [row.id]
                }
                Divider()
                EntryRemovalButton(row: row) { removing = EntryToRemove(row: row, ref: ref) }
            }
        }
        .swipeActions(edge: .trailing) {
            if !isSelecting {
                // It asks first, so it has no destructive role: the list would take the row away at once.
                let removal = EntryRemoval(row)
                Button {
                    removing = EntryToRemove(row: row, ref: ref)
                } label: {
                    Label(removal.shortTitle, systemImage: removal.symbol)
                }
                .tint(removal == .keep ? Palette.accentFill : Palette.dangerFill)
            }
        }
        .accessibilityAddTraits(isPicked ? .isSelected : [])
        .listRowInsets(PaneRow.insets())
        .listRowBackground(Color.clear)
    }

    private func rowText(_ row: EntryRow, line: String) -> some View {
        VStack(alignment: .leading, spacing: 3) {
            HStack(alignment: .firstTextBaseline, spacing: 8) {
                Text(row.title).fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(2)
                EntryBadge(badge: row.badge)
                Spacer(minLength: 0)
                Text(row.day).font(.footnote).foregroundStyle(Palette.muted).fixedSize()
            }
            if !line.isEmpty {
                Text(line).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
            }
            if !row.edited.isEmpty {
                Text(row.edited).font(.footnote).foregroundStyle(Palette.muted)
            }
        }
    }

    /// The list's one menu: Select Posts, the order, and the table's filters (ADR 0216).
    private var listMenu: some View {
        Menu {
            Button("Select Posts", systemImage: "checkmark.circle") { isSelecting = true }
            if !TermFields.of(fields).isEmpty {
                Button(TermFields.title(fields), systemImage: "tag") { showsTerms = true }
            }
            Menu("Sort By", systemImage: "arrow.up.arrow.down") {
                ForEach(EntryQuery.sortKeys(view: view, columns: columns), id: \.self) { key in
                    Toggle(isOn: Binding(get: { order.key == key }, set: { _ in order = EntryQuery.choosing(key, from: order) })) {
                        Text(EntryQuery.heading(key, fields: fields))
                        if order.key == key { Text(orderWords) }
                    }
                }
            }
            EntryFilterItems(filters: $filters, rows: rows, fields: fields, columns: columns)
        } label: {
            Label("Sort, Filter and Select", systemImage: "line.3.horizontal.decrease")
                .symbolVariant(isFiltered ? .circle.fill : .none)
        }
        .help("Sort, Filter and Select")
        .accessibilityValue(isFiltered ? EntryQuery.summary(filters, fields: fields) : "All posts")
        .disabled(rows.isEmpty)
    }

    private var orderWords: String {
        if ["date", "saved"].contains(order.key) { return order.descending ? "Newest First" : "Oldest First" }
        return order.descending ? "Descending" : "Ascending"
    }

    private func post(_ path: String) -> some View {
        SitePostView(
            model: model, siteID: site.id.uuidString, path: path, address: "", collection: collection,
            onOpenPost: { open = $0 }
        ).id(path)
    }

    private func load() async {
        problem = nil
        do {
            async let entries = model.client.entries(site, collection: collection)
            async let all = model.client.collections(site)
            async let definitions = model.client.definitions(site)
            let (loaded, cs, defs) = try await (entries, all, definitions)
            let first = info == nil
            collections = cs
            info = cs.first { $0.name == collection }
            fields = defs.first { $0.name == collection }?.fields ?? []
            if first { order = EntryQuery.opening(view: view, otherwise: Self.newest) }
            list = loaded
            selection = selection.intersection(loaded.entries.map(\.ref.path))
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// A short pause first, so that typing does not search at every letter.
    private func search() async {
        let text = words.trimmed
        guard !text.isEmpty else {
            found = nil
            return
        }
        try? await Task.sleep(for: .milliseconds(250))
        guard !Task.isCancelled else { return }
        do {
            let page = try await model.client.search(site, collection: collection, text: text)
            found = Set(page.hits.map(\.ref.path))
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

#if os(iOS)
    /// The title of a page that the iPad's sidebar layout shows on its own: large and left-aligned (ADR 0107). Elsewhere
    /// the page keeps the site's title, which the overview sets.
    struct SidebarPageTitle: ViewModifier {
        let title: String
        @Environment(\.layoutTarget) private var layoutTarget

        @ViewBuilder
        func body(content: Content) -> some View {
            if layoutTarget == .iPad {
                content
                    .navigationTitle(title)
                    .navigationBarTitleDisplayMode(.large)
            } else {
                content
            }
        }
    }
#endif
