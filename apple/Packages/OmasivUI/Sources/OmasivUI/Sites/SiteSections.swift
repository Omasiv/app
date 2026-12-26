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
    /// The open post's path, when the page above does not keep it.
    @State private var ownOpen: String?
    private var open: String? {
        get { openPost?.wrappedValue ?? ownOpen }
        nonmutating set { if let openPost { openPost.wrappedValue = newValue } else { ownOpen = newValue } }
    }
    @FocusState private var isSearching: Bool
    @Environment(\.layoutTarget) private var layoutTarget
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
        .background(Palette.page.ignoresSafeArea())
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
                    ForEach(shown, id: \.ref.path) { row(EntryRow($0), line: EntryQuery.line($0, columns: columns)) }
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
        .background(Palette.page.ignoresSafeArea())
        .overlay { if list != nil, shown.isEmpty { empty } }
        .refreshable { await load() }
        // Back at the list, it shows what the post changed.
        .onChange(of: open) { _, now in
            if now == nil { Task { await load() } }
        }
        .safeAreaInset(edge: .bottom) {
            if !selection.isEmpty {
                bulkPill.padding(.bottom, 12).transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.snappy(duration: 0.2), value: selection.isEmpty)
        // Only posts in sight are changed.
        .onChange(of: filters) { selection = [] }
        .onChange(of: found) { selection = [] }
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

    /// What can be done to the selected posts, floating at the foot as on the iPad: in words where they fit, else as
    /// symbols.
    private var bulkPill: some View {
        ViewThatFits(in: .horizontal) {
            capsule.labelStyle(.titleOnly)
            capsule.labelStyle(.iconOnly)
        }
        .padding(.horizontal, 12)
    }

    private var capsule: some View {
        HStack(spacing: 2) {
            BulkButtons(bulk: $bulk, fields: fields, canMove: collections.count > 1, minSize: 32)
        }
        .buttonStyle(InCapsuleButtonStyle())
        .padding(4)
        .modifier(GlassCapsule())
        .shadow(color: .black.opacity(0.18), radius: 12, y: 4)
    }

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
        .keyboardShortcut("n")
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
                Button("New Post") { open = "" }.prominentPillStyle()
            }
        }
    }

    /// A post: a tap opens it, or picks it while selecting.
    private func row(_ row: EntryRow, line: String) -> some View {
        let isPicked = selection.contains(row.id)
        return Button {
            if isSelecting { toggle(row.id) } else { open = row.id }
        } label: {
            HStack(spacing: 12) {
                if isSelecting {
                    Image(systemName: isPicked ? "checkmark.circle.fill" : "circle")
                        .foregroundStyle(isPicked ? Palette.accent : Palette.muted)
                        .imageScale(.large)
                        .accessibilityHidden(true)
                }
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
            let page = try await model.client.search(site, text: text)
            found = Set(page.hits.filter { $0.collection == collection }.map(\.ref.path))
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// The last build on the publish branch, from the site's deploy host (ADR 0103).
struct DeploysView: View {
    @Environment(\.layoutTarget) private var layoutTarget
    /// Beside the sites list on the open Duo, whose Refresh checks this page too (ADR 0176).
    @Environment(\.isBesidePanel) private var isBesidePanel
    /// The iPad's sidebar layout (ADR 0107, 0108): the split view gives the page its column.
    private var inSidebarLayout: Bool { layoutTarget == .iPad }

    let model: AppModel
    let site: Site

    @State private var health: DeployHealth?
    @State private var busy = false

    var body: some View {
        Form {
            if site.deployHost == nil {
                Section {
                    Text("This site has no deploy host. Set one in Settings.").foregroundStyle(.secondary)
                }
                .listRowBackground(Palette.sunk)
            } else if let health {
                switch health {
                case .status(let s) where s.known:
                    Section("Last build of \(site.branch)") {
                        LabeledContent("Status", value: s.statusTitle).listRowBackground(Palette.sunk)
                        LabeledContent("Stage", value: s.stage).listRowBackground(Palette.sunk)
                        if !s.commitMessage.isEmpty {
                            LabeledContent("Commit", value: s.commitMessage).listRowBackground(Palette.sunk)
                        }
                        if !s.commitHash.isEmpty {
                            LabeledContent("Commit hash", value: String(s.commitHash.prefix(7))).listRowBackground(
                                Palette.sunk)
                        }
                        if !s.createdAt.isEmpty {
                            LabeledContent("Built", value: s.createdAt).listRowBackground(Palette.sunk)
                        }
                        if let url = URL(string: s.url), !s.url.isEmpty {
                            Link("Open the build", destination: url).listRowBackground(Palette.sunk)
                        }
                    }
                case .status(let s):
                    Section {
                        Text(s.message.isEmpty ? "No builds of \(site.branch) yet." : s.message).foregroundStyle(
                            .secondary)
                    }
                    .listRowBackground(Palette.sunk)
                case .unavailable(let reason):
                    Section { Text(reason).foregroundStyle(Palette.red) }
                        .listRowBackground(Palette.sunk)
                }
            } else {
                // The first check is still asking the host.
                Section {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Checking the last build…").foregroundStyle(.secondary)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
        }
        // The site's pages share the settings' look (ADR 0190).
        .settingsForm()
        .registryLayout(SiteLayoutScreen.deploys, in: SiteLayouts.registry)
        #if os(macOS)
            .navigationTitle("Deploys")
        #endif
        #if os(iOS)
            .modifier(SidebarPageTitle(title: "Deploys"))
        #endif
        .toolbar {
            if !isBesidePanel {
                ToolbarItem(placement: .primaryAction) {
                    Button(busy ? "Checking…" : "Check", systemImage: "arrow.clockwise") { Task { await check() } }
                        .disabled(busy || site.deployHost == nil)
                }
            }
        }
        .refreshable { await check() }
        .task { await check() }
        .onChange(of: model.healthRefreshes) { Task { await check() } }
    }

    private func check() async {
        busy = true
        defer { busy = false }
        health = await SiteHealthReader.readDeploy(site, client: model.client)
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
