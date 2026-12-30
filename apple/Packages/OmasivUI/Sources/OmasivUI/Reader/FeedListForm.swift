import OmasivKit
import SwiftUI

/// A curated list that is open.
struct FeedListChoice: Hashable, Identifiable {
    let list: ExploreSource
    var id: String { list.id }

    /// The Standard.site directory, shown as one more list (ADR 0159). It is read page by page from the relay.
    static let directory = ExploreSource(
        id: "standard-site-directory", title: "Standard.site publications",
        description: "Publications that asked to be listed.", group: "", url: "https://standard.site", license: "",
        builtIn: true)

    static func isDirectory(_ list: ExploreSource) -> Bool { list.id == directory.id }

    static func == (old: Self, new: Self) -> Bool { old.id == new.id }
    func hash(into hasher: inout Hasher) { hasher.combine(id) }
}

/// Finding and selecting feeds in a list, which can have thousands.
struct FeedPick {
    static let limit = 200

    struct Row: Identifiable {
        let feed: ExploreFeed
        let name: String
        let address: String
        /// What the search looks in.
        let words: String
        var id: String { feed.url }
    }

    private(set) var rows: [Row]
    var chosen: Set<String> = []
    private var search = ""
    private(set) var shown: [Row] = []
    /// How many the search found, also those that are not shown.
    private(set) var count = 0

    init(_ feeds: [ExploreFeed]) {
        var seen: Set<String> = []
        rows = feeds.compactMap { feed in
            guard let url = SavedRow.webURL(feed.url), seen.insert(feed.url).inserted else { return nil }
            let address = url.host() ?? feed.url
            let name = feed.title.trimmed.isEmpty ? address : feed.title.trimmed
            return Row(feed: feed, name: name, address: address, words: "\(name) \(feed.url)".lowercased())
        }
        find("")
    }

    /// Adds a page of the directory. A publication already here is left out.
    mutating func add(_ publications: [ExplorePublication]) {
        var seen = Set(rows.map(\.id))
        for p in publications where seen.insert(p.address).inserted {
            let name = p.name.trimmed
            let address = SavedRow.webURL(p.siteURL)?.host() ?? p.siteURL
            let feed = ExploreFeed(url: p.address, title: name, folder: "", kind: "standard-site")
            rows.append(
                Row(feed: feed, name: name, address: address, words: "\(name) \(address) \(p.description)".lowercased()))
        }
        find(search)
    }

    mutating func find(_ text: String) {
        search = text
        let text = text.trimmed.lowercased()
        let found = text.isEmpty ? rows : rows.filter { $0.words.contains(text) }
        (shown, count) = (Array(found.prefix(Self.limit)), found.count)
    }

    mutating func toggle(_ row: Row) {
        if chosen.remove(row.id) == nil { chosen.insert(row.id) }
    }

    /// The selected feeds, also those that a search hides now.
    var feeds: [ExploreFeed] { rows.filter { chosen.contains($0.id) }.map(\.feed) }
}

/// The feeds of a curated list, to follow several at once (ADR 0151).
struct FeedListForm: View {
    let reader: ReaderModel
    let list: ExploreSource
    let onBack: () -> Void
    let onFollowed: () -> Void

    @State private var pick: FeedPick?
    @State private var isStale = false
    @State private var search = ""
    @State private var folder: String
    @State private var isNaming = false
    @State private var folderName = ""
    @State private var problem: String?
    @State private var busy = false
    /// The directory's next page; "" when there is none. Lists have none.
    @State private var cursor = ""
    @State private var isLoadingMore = false

    init(
        reader: ReaderModel, list: ExploreSource, onBack: @escaping () -> Void, onFollowed: @escaping () -> Void
    ) {
        (self.reader, self.list, self.onBack, self.onFollowed) = (reader, list, onBack, onFollowed)
        _folder = State(initialValue: list.title)
    }

    private var chosen: Int { pick?.chosen.count ?? 0 }
    private var followed: Set<String> { Set((reader.feeds ?? []).map(\.url)) }

    var body: some View {
        chrome(
            // The bar is below the page, not over it: on glass the rows would show through.
            VStack(spacing: 0) {
                page
                bar
            }
            .pageBackground()
        )
        .task { if pick == nil { await load() } }
        .onChange(of: search) { pick?.find(search) }
        .alert("New folder", isPresented: $isNaming) {
            TextField("Name", text: $folderName)
            Button("OK") { folder = folderName.trimmed }.disabled(folderName.trimmed.isEmpty)
            Button("Cancel", role: .cancel) {}
        }
    }

    #if os(macOS)
        private func chrome(_ content: some View) -> some View {
            content
                .frame(height: 460)
                .formSheet(
                    title: list.title, state: FormSheetState(hasInput: chosen > 0, isSaving: busy), closeTitle: "Back",
                    onClose: onBack,
                    action: FormSheetAction(title: "Follow", isEnabled: chosen > 0, isRunning: busy) {
                        Task { await follow() }
                    })
        }
    #else
        private func chrome(_ content: some View) -> some View {
            content
                .navigationTitle(list.title)
                .navigationBarTitleDisplayMode(.inline)
                .navigationBarBackButtonHidden(busy)
                .interactiveDismissDisabled()
                .toolbar {
                    ToolbarItem(placement: .confirmationAction) {
                        if busy {
                            ProgressView().controlSize(.small).accessibilityLabel("Following")
                        } else {
                            Button("Follow") { Task { await follow() } }.disabled(chosen == 0)
                        }
                    }
                }
        }
    #endif

    @ViewBuilder
    private var page: some View {
        if let pick {
            VStack(spacing: 0) {
                searchField
                if pick.shown.isEmpty {
                    ContentUnavailableView("No feeds found", systemImage: "magnifyingglass")
                        .frame(maxHeight: .infinity)
                } else {
                    feeds(pick)
                }
            }
            .disabled(busy)
        } else if let problem {
            ContentUnavailableView {
                Label("This list can't be opened", systemImage: "exclamationmark.triangle")
            } description: {
                Text(problem)
            } actions: {
                Button("Try again") { Task { await load() } }.pillStyle()
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
        } else {
            ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
        }
    }

    private var searchField: some View {
        HStack(spacing: 8) {
            Image(systemName: "magnifyingglass").foregroundStyle(Palette.muted).accessibilityHidden(true)
            TextField("Search", text: $search, prompt: Text("Search these feeds").foregroundStyle(.secondary))
                .textFieldStyle(.plain)
                .plainEntry()
        }
        .padding(.horizontal, 12)
        .padding(.vertical, 8)
        .background(Palette.sunk, in: Capsule())
        .padding(.horizontal, 20)
        .padding(.vertical, 8)
    }

    private func feeds(_ pick: FeedPick) -> some View {
        let followed = followed
        return List {
            Group {
                if let problem { Text(problem).foregroundStyle(Palette.red) }
                if isStale {
                    Text("The list can't be reached now. This is an older copy.").font(.footnote)
                        .foregroundStyle(Palette.muted)
                }
                ForEach(pick.shown) { row($0, isFollowed: followed.contains($0.id)) }
                if !cursor.isEmpty {
                    Button {
                        Task { await loadMore() }
                    } label: {
                        if isLoadingMore {
                            ProgressView().controlSize(.small).accessibilityLabel("Loading")
                        } else {
                            Text("Load more").foregroundStyle(Palette.accent)
                        }
                    }
                    .buttonStyle(.plain)
                    .disabled(isLoadingMore)
                }
                if pick.count > pick.shown.count {
                    Text("These are \(pick.shown.count) of \(pick.count) feeds. Search to find others.")
                        .font(.footnote).foregroundStyle(Palette.muted)
                }
            }
            .listRowBackground(Color.clear)
        }
        #if os(iOS)
            .listStyle(.plain)
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
    }

    private func row(_ row: FeedPick.Row, isFollowed: Bool) -> some View {
        let isChosen = pick?.chosen.contains(row.id) == true
        return Button {
            pick?.toggle(row)
        } label: {
            HStack(spacing: 10) {
                Image(systemName: isFollowed ? "checkmark" : isChosen ? "checkmark.circle.fill" : "circle")
                    .font(.title3)
                    .foregroundStyle(isChosen ? Palette.accent : Palette.muted)
                    .frame(width: 22)
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 2) {
                    Text(row.name).foregroundStyle(isFollowed ? Palette.muted : Palette.text).lineLimit(1)
                    Text(isFollowed ? "You follow this" : row.address).font(.footnote).foregroundStyle(Palette.muted)
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
            }
            .padding(.vertical, 2)
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .disabled(isFollowed)
        .accessibilityAddTraits(isChosen ? .isSelected : [])
    }

    @ViewBuilder
    private var bar: some View {
        if chosen > 0 {
            HStack(spacing: 8) {
                Text("\(chosen) selected").foregroundStyle(Palette.muted).fixedSize()
                Spacer(minLength: 8)
                Menu {
                    ForEach(Set(reader.folders + [list.title]).sorted(), id: \.self) { name in
                        Button(name) { folder = name }
                    }
                    Button("No folder") { folder = "" }
                    Divider()
                    Button("New folder\u{2026}", systemImage: "folder.badge.plus") {
                        folderName = ""
                        isNaming = true
                    }
                } label: {
                    Label(folder.isEmpty ? "No folder" : folder, systemImage: "folder").lineLimit(1)
                }
                .menuStyle(.button)
                .menuIndicator(.hidden)
                .pillStyle()
                .accessibilityLabel("Folder: \(folder.isEmpty ? "none" : folder)")
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 10)
            .overlay(alignment: .top) { Palette.line.frame(height: 1) }
            .disabled(busy)
        }
    }

    private func load() async {
        problem = nil
        do {
            if FeedListChoice.isDirectory(list) {
                var first = FeedPick([])
                cursor = try await Self.pages(reader.keeper, from: "", into: &first)
                pick = first
                return
            }
            let got = try await reader.keeper.feedList(list.id)
            isStale = got.stale
            pick = await Task.detached { FeedPick(got.feeds) }.value
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func loadMore() async {
        guard var more = pick, !cursor.isEmpty else { return }
        isLoadingMore = true
        problem = nil
        defer { isLoadingMore = false }
        do {
            cursor = try await Self.pages(reader.keeper, from: cursor, into: &more)
            // What was selected meanwhile stays selected.
            more.chosen = pick?.chosen ?? more.chosen
            pick = more
        } catch {
            problem = AppModel.describe(error)
        }
    }

    /// Reads directory pages from cursor until some publications are found, as many relay accounts list none, or until the
    /// end. Returns the next cursor.
    static func pages(_ keeper: any ReaderKeeper, from cursor: String, into pick: inout FeedPick) async throws -> String {
        var cursor = cursor
        let before = pick.rows.count
        for _ in 0..<pagesAtOnce {
            let page = try await keeper.directoryPage(cursor)
            pick.add(page.publications)
            cursor = page.cursor
            if cursor.isEmpty || pick.rows.count - before >= enoughAtOnce { break }
        }
        return cursor
    }

    static let pagesAtOnce = 5
    static let enoughAtOnce = 20

    private func follow() async {
        guard let feeds = pick?.feeds, !feeds.isEmpty, !busy else { return }
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await reader.follow(feeds, folder: folder)
            onFollowed()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
