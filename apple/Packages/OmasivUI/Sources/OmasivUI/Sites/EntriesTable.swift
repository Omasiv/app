import OmasivKit
import SwiftUI

#if os(macOS)
    import AppKit
#endif

/// A collection on the Mac and the iPad, as Pressroom's desktop entry list had it (ADR 0181, 0182, 0183, 0184): the
/// collection's name and count, New Post, a filter bar, and a table with a column for each listed field. A post opens
/// over the table, with the sidebar folded; rows can be selected and changed together. The app runs on OS 27; the
/// packages' older floor falls back to the list.
@available(macOS 14.4, iOS 17.4, *)
struct EntriesTable: View {
    let model: AppModel
    let site: Site
    let collection: String
    let title: String

    @State private var list: EntryList?
    @State private var problem: String?
    @State private var info: Collection?
    @State private var collections: [Collection] = []
    @State private var fields: [FieldDefinition] = []
    @State private var filters = EntryQuery.Filters()
    @State private var order = EntryQuery.Order(key: "title", descending: false)
    @State private var sortOrder: [EntryColumn] = []
    @State private var selection: Set<String> = []
    /// The row whose checkbox was clicked last, where a shift-click range starts.
    @State private var anchor: String?
    @State private var open: OpenPost?
    @State private var bulk: BulkKind?
    @State private var removing: EntryToRemove?
    /// The selection's cross-posts are being reviewed (ADR 0253).
    @State private var isCrossPosting = false
    @State private var showsTerms = false
    @Environment(\.postSidebar) private var postSidebar
    @Environment(MenuBoard.self) private var menus: MenuBoard?

    /// What is open over the table: a post, or a new one. Each new one has its own id, so that New Post in a new post starts
    /// another.
    enum OpenPost: Hashable {
        case post(String)
        case new(UUID)
    }

    private var view: ListView { info?.view ?? ListView(fields: [], sort: [], search: [], defaultSort: "", defaultOrder: "") }
    private var columns: [String] { EntryQuery.columns(view: view, fields: fields) }
    private var rows: [EntrySummary] { list?.entries ?? [] }
    private var shown: [EntryTableRow] {
        EntryQuery.apply(rows, filters: filters, order: order, search: view.search).map(EntryTableRow.init)
    }

    var body: some View {
        let shown = shown
        VStack(spacing: 0) {
            table(shown)
                .overlay { empty(shown) }
                // Floats over the table, so nothing moves when rows are selected.
                .overlay(alignment: .bottom) {
                    if !selection.isEmpty {
                        selectionPill(shown).padding(.bottom, 12).transition(.move(edge: .bottom).combined(with: .opacity))
                    }
                }
                .animation(.snappy(duration: 0.2), value: selection.isEmpty)
            statusLine(shown)
        }
        .pageBackground()
        .navigationTitle(title)
        #if os(macOS)
            .navigationSubtitle(list.map { Self.count($0.entries.count) } ?? "")
        #endif
        .searchable(text: $filters.text, prompt: "Filter posts")
        .toolbar {
            PageBar(hasMore: false) {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        open = .new(UUID())
                    } label: {
                        Label("New Post", systemImage: "plus")
                            .labelStyle(.titleAndIcon)
                            .padding(.horizontal, 8)
                            .onFill()
                    }
                    .prominentActionStyle()
                    .help("New Post (⌘N)")
                }
            } tools: {
                // The filter and, while one is on, its clear button, grouped in one capsule by the system.
                ToolbarItemGroup(placement: .primaryAction) {
                    EntryFilterMenu(filters: $filters, rows: rows, fields: fields, columns: columns)
                    if EntryFilterMenu.isFiltered(filters) {
                        Button {
                            filters = EntryQuery.Filters(text: filters.text)
                        } label: {
                            Label("Clear Filters", systemImage: "xmark")
                        }
                        .help("Clear Filters")
                    }
                }
                if !TermFields.of(fields).isEmpty {
                    ToolbarItem(placement: .primaryAction) {
                        Button(TermFields.title(fields), systemImage: "tag") { showsTerms = true }
                            .help("Rename and Merge \(TermFields.name(fields))")
                    }
                }
            } more: {
                EmptyView()
            }
        }
        .navigationDestination(item: $open) { opened in
            postPage(opened)
                // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
                .environment(\.postSidebar, postSidebar)
                // The table may count as gone from the screen, and New Post still belongs to its collection.
                .offers(.page, newPostAction)
        }
        // Back at the table, it shows what the post changed.
        .onChange(of: open) { _, now in
            if now == nil { Task { await load() } }
        }
        .onChange(of: filters) { selection = [] }
        .confirmsRemovingEntry($removing, model: model, site: site) { Task { await load() } }
        .sheet(isPresented: $isCrossPosting) {
            OutboxReviewSheet(model: model, site: site, refs: selectedRefs) { selection = [] }
        }
        .sheet(item: $bulk) { kind in
            BulkSheet(
                kind: kind, refs: selectedRefs, fields: fields,
                collections: collections.filter { $0.name != collection }
            ) { action in
                try await model.client.bulkEntries(site, action: action, refs: selectedRefs, author: author)
            } onDone: {
                selection = []
                Task { await load() }
            }
        }
        .sheet(isPresented: $showsTerms, onDismiss: { Task { await load() } }) {
            TermsSheet(model: model, site: site, collection: collection, fields: fields)
        }
        .task { await load() }
        .offers(.page, newPostAction)
        // Once the posts are listed: a post that opens while its table is still being put on screen can be closed by it.
        .task(id: TakesRequest(request: menus?.request, isReady: list != nil || problem != nil)) {
            guard list != nil || problem != nil, menus?.request == .newPost(site: site.id, collection: collection) else { return }
            menus?.request = nil
            open = .new(UUID())
        }
    }

    /// New Post in the File menu, also in an open post, where it starts the next one (ADR 0236).
    private var newPostAction: MenuBoard.Actions { [.newPost: { open = .new(UUID()) }] }

    @ViewBuilder
    private func postPage(_ opened: OpenPost) -> some View {
        switch opened {
        case .post(let path):
            SitePostView(
                model: model, siteID: site.id.uuidString, path: path, address: "",
                onOpenPost: { open = .post($0) }
            ).id(path)
        case .new(let id):
            SitePostView(
                model: model, siteID: site.id.uuidString, path: "", address: "", collection: collection,
                onOpenPost: { open = .post($0) }
            ).id(id)
        }
    }

    // MARK: The table

    private func table(_ shown: [EntryTableRow]) -> some View {
        Table(of: EntryTableRow.self, sortOrder: $sortOrder) {
            TableColumn("") { row in
                checkbox(row, shown: shown)
            }
            .width(Self.checkboxWidth)
            TableColumn("Title", sortUsing: EntryColumn(key: "title")) { row in
                opens(row) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(row.entry.title.trimmed.isEmpty ? row.entry.slug : row.entry.title)
                            .fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(1)
                        Text(EntryQuery.fileName(row.entry)).font(.caption).foregroundStyle(Palette.muted).lineLimit(1)
                    }
                    .padding(.vertical, 3)
                }
            }
            .width(min: 180, ideal: 320)
            TableColumn("State", sortUsing: EntryColumn(key: "state")) { row in
                opens(row) { EntryBadge(badge: EntryRow(row.entry).badge) }
            }
            .width(min: 64, ideal: 80, max: 110)
            TableColumnForEach(columns, id: \.self) { name in
                TableColumn(EntryQuery.heading(name, fields: fields), sortUsing: EntryColumn(key: name)) { row in
                    opens(row) {
                        if name == "date" {
                            Text(EntryRow(row.entry).day).foregroundStyle(Palette.muted)
                        } else {
                            Text(EntryQuery.cell(row.entry, name)).foregroundStyle(Palette.text).lineLimit(1)
                        }
                    }
                }
                .width(min: 72, ideal: name == "date" ? 96 : 140)
            }
            TableColumn("Saved", sortUsing: EntryColumn(key: "saved")) { row in
                opens(row) {
                    if let at = EntryRow.date(row.entry.editedAt) {
                        Text(at, format: .relative(presentation: .named)).foregroundStyle(Palette.muted)
                    }
                }
            }
            .width(min: 72, ideal: 110, max: 160)
        } rows: {
            ForEach(shown) { TableRow($0) }
        }
        .scrollContentBackground(.hidden)
        #if os(macOS)
            .onExitCommand { selection = [] }
        #endif
        .onChange(of: sortOrder) { old, new in
            guard let first = new.first else { return }
            guard EntryQuery.isSortable(first.key, view: view) else {
                sortOrder = old
                return
            }
            order = EntryColumn.order(first, startingNew: old.first?.key != first.key)
            if old.first?.key != first.key, order.descending != (first.order == .reverse) {
                // A new column starts in its natural order: newest first for times, A to Z for the rest.
                sortOrder = [EntryColumn(key: first.key, order: order.descending ? .reverse : .forward)]
            }
        }
    }

    /// A cell that opens its post on a click, as Pressroom's rows did; the whole cell is the target.
    private func opens(_ row: EntryTableRow, @ViewBuilder _ content: () -> some View) -> some View {
        content()
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
            .onTapGesture { open = .post(row.id) }
            .contextMenu {
                Button("Open") { open = .post(row.id) }
                Button(selection.contains(row.id) ? "Deselect" : "Select") { toggle(row.id) }
                Divider()
                let entry = EntryRow(row.entry)
                EntryRemovalButton(row: entry) { removing = EntryToRemove(row: entry, ref: row.entry.ref) }
            }
    }

    /// The row's checkbox. Shift-click selects every row from the one clicked last, as in Pressroom.
    private func checkbox(_ row: EntryTableRow, shown: [EntryTableRow]) -> some View {
        let on = selection.contains(row.id)
        return Button {
            if Self.isShiftDown, let anchor, let from = shown.firstIndex(where: { $0.id == anchor }),
                let to = shown.firstIndex(where: { $0.id == row.id })
            {
                let range = shown[min(from, to)...max(from, to)].map(\.id)
                if selection.contains(anchor) { selection.formUnion(range) } else { selection.subtract(range) }
            } else {
                toggle(row.id)
            }
            anchor = row.id
        } label: {
            Image(systemName: on ? "checkmark.circle.fill" : "circle")
                .foregroundStyle(on ? Palette.accent : Palette.muted)
                .imageScale(.large)
                .frame(maxWidth: .infinity, minHeight: Self.checkboxHeight)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .accessibilityLabel("Select \(row.entry.title)")
        .accessibilityAddTraits(on ? .isSelected : [])
    }

    private func toggle(_ id: String) {
        if selection.contains(id) { selection.remove(id) } else { selection.insert(id) }
    }

    /// A finger needs 44 points (ADR 0218). The column has the cell's own margins in it.
    private static var checkboxWidth: CGFloat {
        #if os(macOS)
            28
        #else
            52
        #endif
    }

    private static var checkboxHeight: CGFloat? {
        #if os(macOS)
            nil
        #else
            44
        #endif
    }

    private static var isShiftDown: Bool {
        #if os(macOS)
            NSEvent.modifierFlags.contains(.shift)
        #else
            false
        #endif
    }

    @ViewBuilder
    private func empty(_ shown: [EntryTableRow]) -> some View {
        if let problem, list == nil {
            ContentUnavailableView(
                "The posts can't be listed", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else if list == nil {
            ProgressView()
        } else if rows.isEmpty {
            ContentUnavailableView {
                Label("No posts yet", systemImage: "doc.text")
            } description: {
                Text("Posts in \(title) show here.")
            } actions: {
                Button { open = .new(UUID()) } label: { FilledPillLabel(title: "New Post") }.prominentPillStyle()
            }
        } else if shown.isEmpty {
            ContentUnavailableView {
                Label("No posts match", systemImage: "line.3.horizontal.decrease")
            } actions: {
                Button("Clear Filters") { filters = EntryQuery.Filters() }.pillStyle()
            }
        }
    }

    /// "Sorted by date · content/posts" and how many of the posts are shown, under the table.
    private func statusLine(_ shown: [EntryTableRow]) -> some View {
        HStack(spacing: 6) {
            let filtered = EntryQuery.summary(filters, fields: fields)
            if filtered.isEmpty {
                Text("Sorted by \(sortName.lowercased()) · ").foregroundStyle(Palette.muted)
                    + Text(info?.path ?? "").font(.footnote.monospaced()).foregroundStyle(Palette.muted)
            } else {
                Text(filtered).foregroundStyle(Palette.text).lineLimit(1)
                Button("Clear") { filters = EntryQuery.Filters(text: filters.text) }
                    .buttonStyle(.plain)
                    .foregroundStyle(Palette.accent)
            }
            Spacer()
            if let list {
                if list.truncated {
                    Text("Showing the newest \(list.entries.count)").foregroundStyle(Palette.muted)
                }
                Text("\(shown.count) of \(list.entries.count)").foregroundStyle(Palette.muted).monospacedDigit()
            }
        }
        .font(.footnote)
        .padding(.horizontal, 16)
        .padding(.vertical, 6)
    }

    private var sortName: String {
        switch order.key {
        case "title", "state", "date", "saved": return order.key.capitalized
        default: return EntryQuery.heading(order.key, fields: fields)
        }
    }

    // MARK: Selection

    /// The floating pill at the foot of the table while rows are selected, with what can be done to them: in words where
    /// they fit, else as symbols (ADR 0218).
    private func selectionPill(_ shown: [EntryTableRow]) -> some View {
        ViewThatFits(in: .horizontal) {
            capsule(shown).labelStyle(.titleOnly)
            capsule(shown).labelStyle(.iconOnly)
        }
        .padding(.horizontal, 12)
    }

    private func capsule(_ shown: [EntryTableRow]) -> some View {
        HStack(spacing: 6) {
            Text("\(selection.count) selected")
                .fontWeight(.semibold).foregroundStyle(Palette.text).monospacedDigit().fixedSize()
                .padding(.leading, 10).padding(.trailing, 4)
            if selection.count < shown.count {
                Button("Select All") { selection = Set(shown.map(\.id)) }
            }
            BulkButtons(bulk: $bulk, fields: fields, canMove: collections.count > 1) { isCrossPosting = true }
            Button {
                selection = []
            } label: {
                Label("Clear Selection", systemImage: "xmark").labelStyle(.iconOnly)
            }
            .help("Clear Selection (Esc)")
        }
        // One glass capsule; the buttons in it are plain, as `PillSegments`' segments are, not pills on the glass.
        .buttonStyle(InCapsuleButtonStyle())
        .padding(4)
        .modifier(GlassCapsule())
        .shadow(color: .black.opacity(0.18), radius: 12, y: 4)
    }

    private var selectedRefs: [EntryRef] {
        rows.filter { selection.contains($0.ref.path) }.map(\.ref)
    }

    // MARK: Loading

    private func load() async {
        do {
            async let entries = model.client.entries(site, collection: collection)
            async let all = model.client.collections(site)
            async let definitions = model.client.definitions(site)
            let (loaded, cs, defs) = try await (entries, all, definitions)
            let first = info == nil
            list = loaded
            collections = cs
            info = cs.first { $0.name == collection }
            fields = defs.first { $0.name == collection }?.fields ?? []
            problem = nil
            if first {
                order = EntryQuery.opening(view: view)
                sortOrder = [EntryColumn(key: order.key, order: order.descending ? .reverse : .forward)]
            }
            selection = selection.intersection(loaded.entries.map(\.ref.path))
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private var author: (name: String, email: String) { SitePostView.author(of: site, in: model) }

    static func count(_ n: Int) -> String { n == 1 ? "1 post" : "\(n) posts" }
}

/// A button inside a glass capsule: its words alone, with the soft highlight `PillSegments` gives its selected segment
/// while it is pressed or under the pointer. A destructive one is red.
struct InCapsuleButtonStyle: ButtonStyle {
    func makeBody(configuration: Configuration) -> some View {
        Chrome(configuration: configuration)
    }

    private struct Chrome: View {
        let configuration: Configuration
        @State private var isHovered = false
        @Environment(\.isEnabled) private var isEnabled

        var body: some View {
            configuration.label
                .fontWeight(.semibold)
                .lineLimit(1)
                .fixedSize()
                .foregroundStyle(configuration.role == .destructive ? Palette.red : Palette.text)
                #if !os(macOS)
                    // 44 points with the padding, for a finger (ADR 0218).
                    .frame(minHeight: 32)
                #endif
                .padding(.horizontal, 12)
                .padding(.vertical, 6)
                .background {
                    Capsule().fill(Palette.text.opacity(configuration.isPressed ? 0.2 : isHovered ? 0.12 : 0))
                }
                .contentShape(Capsule())
                .opacity(isEnabled ? 1 : 0.4)
                .onHover { isHovered = $0 }
        }
    }
}

/// A table row: one post, known by its path.
struct EntryTableRow: Identifiable {
    let entry: EntrySummary
    var id: String { entry.ref.path }
}

/// A sortable column of the table. The table only reports which column and which way; `EntryQuery` does the sorting.
struct EntryColumn: SortComparator, Hashable {
    let key: String
    var order: SortOrder = .forward

    func compare(_ a: EntryTableRow, _ b: EntryTableRow) -> ComparisonResult { .orderedSame }

    /// The table's order for a header click. A column newly chosen starts in its natural order: newest first for times,
    /// A to Z for the rest; clicking it again turns it round.
    static func order(_ column: EntryColumn, startingNew: Bool) -> EntryQuery.Order {
        let isTime = ["date", "saved"].contains(column.key)
        if startingNew { return EntryQuery.Order(key: column.key, descending: isTime) }
        return EntryQuery.Order(key: column.key, descending: column.order == .reverse)
    }
}

/// A post's state as a small capsule: Draft, New or Deleting. A published post has none.
struct EntryBadge: View {
    let badge: EntryRow.Badge?

    var body: some View {
        if let badge {
            Text(badge.rawValue)
                .font(.caption2.weight(.semibold))
                .foregroundStyle(Palette.text)
                .padding(.horizontal, 6)
                .padding(.vertical, 1)
                .background((badge == .deleting ? Palette.red : Palette.accent).opacity(0.2), in: Capsule())
        }
    }
}

/// A new post that was asked for, and whether the collection's list is ready to open it.
struct TakesRequest: Equatable {
    let request: MenuBoard.Request?
    let isReady: Bool
}
