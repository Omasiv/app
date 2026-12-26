import OmasivKit
import OmasivSync
import SwiftUI

/// One collection's posts: searched, sorted, filtered, and opened to read (ADR 0043, 0178). The Mac and the iPad show the
/// collection as a table with the post opening over it (ADR 0181, 0182); elsewhere it is this list, and a post is pushed.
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
    @State private var sort = EntrySort.newest
    @State private var filter = EntryFilter.all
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
        .pageTitle(title)
        .toolbar {
            ToolbarItem(placement: .primaryAction) { sortMenu }
            ToolbarItem(placement: .primaryAction) { newPost }
        }
        .background(Palette.page.ignoresSafeArea())
        .task { await load() }
        .task(id: words) { await search() }
    }

    /// The phone's list; a post is pushed over it.
    private var alone: some View {
        entries
        .navigationTitle(title)
        .navigationDestination(item: Binding(get: { open }, set: { open = $0 })) {
            post($0)
        }
        .searchable(text: $words, prompt: "Search \(title)")
        .toolbar {
            ToolbarItem(placement: .primaryAction) { sortMenu }
            ToolbarItem(placement: .primaryAction) { newPost }
        }
        .task { await load() }
        .task(id: words) { await search() }
    }

    private var entries: some View {
        let shown = list.map { EntryListing.apply($0.entries, filter: filter, sort: sort, found: found) } ?? []
        return List {
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
            if let list {
                Section {
                    ForEach(shown, id: \.ref.path) { row(EntryRow($0)) }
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
        if found != nil {
            ContentUnavailableView.search(text: words.trimmed)
        } else if filter == .all {
            ContentUnavailableView {
                Label("No posts yet", systemImage: "doc.text")
            } description: {
                Text("Posts in \(title) show here.")
            } actions: {
                Button("New Post") { open = "" }.prominentPillStyle()
            }
        } else {
            ContentUnavailableView(
                filter == .drafts ? "No drafts" : "No published posts", systemImage: "line.3.horizontal.decrease",
                description: Text("Choose All in the menu to see every post."))
        }
    }

    private func row(_ row: EntryRow) -> some View {
        Button {
            open = row.id
        } label: {
            VStack(alignment: .leading, spacing: 3) {
                HStack(alignment: .firstTextBaseline, spacing: 8) {
                    Text(row.title).fontWeight(.semibold).foregroundStyle(Palette.text).lineLimit(2)
                    EntryBadge(badge: row.badge)
                    Spacer(minLength: 0)
                    Text(row.day).font(.footnote).foregroundStyle(Palette.muted).fixedSize()
                }
                if !row.edited.isEmpty {
                    Text(row.edited).font(.footnote).foregroundStyle(Palette.muted)
                }
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowInsets(PaneRow.insets())
        .listRowBackground(Color.clear)
    }

    private var sortMenu: some View {
        Menu {
            Picker("Sort", selection: $sort) {
                ForEach(EntrySort.allCases) { Text($0.rawValue).tag($0) }
            }
            Picker("Show", selection: $filter) {
                ForEach(EntryFilter.allCases) { Text($0.rawValue).tag($0) }
            }
        } label: {
            Label("Sort and Filter", systemImage: "line.3.horizontal.decrease")
        }
        .help("Sort and Filter")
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
            list = try await model.client.entries(site, collection: collection)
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
