import OmasivInbox
import OmasivKit
import SwiftUI

/// The posts of the feeds the user follows (ADR 0147, 0148). The list is beside the open post where there is room, and the post
/// opens over the list elsewhere.
struct ReaderView: View {
    let model: AppModel
    /// Whose posts are shown. The sidebar of the Mac and the iPad chooses it too.
    @Binding var place: ReaderPlace
    /// Whether its title chooses the list. Not when the phone's list of feeds does (ADR 0163).
    var choosesPlace = true
    /// Another list is about to open in place of this one, which then opens what a widget asked for.
    var waits = false

    /// The dot of an unread post, and the space after it.
    private static let mark: CGFloat = 16

    @State private var open: PostID?
    /// The post the user went on to from the open one, where a post covers the list (ADR 0280).
    @State private var reached: PostID?
    /// The reply that is written from a row.
    @State private var conversationSheets = ConversationSheets()
    @State private var words = ""
    @FocusState private var isSearching: Bool
    @State private var isAdding = false
    @State private var isManaging = false
    @State private var isExporting = false
    @State private var isMarkingAll = false
    @State private var isSelecting = false
    @State private var selection: Set<PostID> = []
    /// Picked posts are being saved to the Library, and how that ended.
    @State private var isSavingPicked = false
    @State private var savedPicked = ""
    @State private var settingsForm: SettingsForm?
    @State private var size = CGSize.zero
    /// Where the page starts in the window, for a split on the crease.
    @State private var minX: CGFloat = 0
    @Environment(\.creaseX) private var creaseX
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(OpenPane.self) private var openPane: OpenPane?
    @Environment(\.scenePhase) private var scenePhase
    @Environment(\.openURL) private var openURL

    private var reader: ReaderModel { model.reader }
    private var status: RepositoryStatus? { model.repositories[.reader] }
    private var shape: LayoutShape { LibraryLayouts.shape(target: layoutTarget, size: size) }
    private var isSplit: Bool {
        if case .split = shape { return true }
        return false
    }
    private var listWidth: CGFloat? { LibraryLayouts.listWidth(shape, total: size.width, minX: minX, crease: creaseX) }
    private var isOpenDuo: Bool { isSplit && [.duoBook, .duoFull].contains(layoutTarget) }

    /// The page, which asks again when an account may have signed in. Apart from `body`, which is too long for the compiler with it.
    private var signedInPage: some View {
        page
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .pageBackground()
            .onChange(of: settingsForm) { old, new in
                guard new == nil, reader.shownFollowing != nil else { return }
                switch old {
                case .editService, .addService: Task { await reader.refresh() }
                default: break
                }
            }
            .task(id: Wanted(post: reader.postToOpen?.post, isHere: !waits && reader.postToOpen?.place == place)) { openWanted() }
    }

    private struct Wanted: Equatable {
        let post: PostID?
        let isHere: Bool
    }

    /// Opens the post that a widget leads to (ADR 0285). A task and not a change handler: going to another list closes the open
    /// post, and this has to come after it.
    private func openWanted() {
        guard !waits, let wanted = reader.postToOpen, wanted.place == place else { return }
        reader.postToOpen = nil
        (open, reached) = (wanted.post, nil)
    }

    var body: some View {
        signedInPage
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
                target: layoutTarget, listWidth: status?.isSet == true && hasFeeds ? listWidth : nil,
                textEdge: PaneRow.textEdge(mark: reader.shownFollowing == nil ? Self.mark : 0), subtitle: unreadCount, showsButtons: status?.isSet == true,
                showsStatus: status?.isLinked == true && !isSelecting, hasMore: hasFeeds && !isSelecting
            ) {
                // The Mac chooses in the sidebar.
                if layoutTarget == .mac || isSelecting { Text(pageTitle) } else { titleMenu }
            } status: {
                RepositorySyncButton(model: model, kind: .reader)
            } buttons: {
                barButtons
            } more: {
                moreActions
            }
            #if os(iOS)
                .modifier(TitleMenu(isOn: choosesPlace && !isSplit && hasFeeds) { places })
            #endif
            .navigationDestination(
                item: Binding(get: { isSplit ? nil : open }, set: { if !isSplit { open = $0 } })
            ) { post in
                PostPager(model: model, start: post) { reached = $0 }
                    .id(post)
                    .pageBackground()
                    #if os(iOS)
                        .navigationBarTitleDisplayMode(.inline)
                    #endif
            }
            .sheet(isPresented: $isAdding) {
                Task { await model.readRepository(.reader) }
            } content: {
                AddFeedForm(reader: reader, following: model.followingToAdd.map(\.feed)) { added($0) }
            }
            .sheet(isPresented: $isManaging) {
                // What changed is counted in the line about syncing.
                Task { await model.readRepository(.reader) }
            } content: {
                ManageFeedsView(reader: reader, isLinked: status?.isLinked == true)
            }
            .exportsFeeds(of: reader, isAsked: $isExporting)
            .offers(.page, hasFeeds && !reader.isRefreshing ? [.refresh: { Task { await reader.refresh() } }] : [:])
            .settingsFormSheet(model: model, form: $settingsForm)
            .sheet(item: $conversationSheets.replying) { draft in
                ReplySheet(conversation: model.listedPost(draft.place), draft: draft, model: model)
            }
            // A row asks for its sign-in here.
            .onChange(of: conversationSheets.signingIn) { _, form in
                guard let form else { return }
                (settingsForm, conversationSheets.signingIn) = (form, nil)
            }
            .confirmationDialog(
                "Mark everything in \u{201C}\(reader.title)\u{201D} read?", isPresented: $isMarkingAll,
                titleVisibility: .visible
            ) {
                Button("Mark all read") { Task { await reader.markAllRead() } }
                Button("Cancel", role: .cancel) {}
            }
            .task { await model.readRepository(.reader) }
            .task(id: Shown(place: place, isSet: status?.isSet == true)) {
                guard status?.isSet == true else { return }
                if reached != nil, reader.place == place, reader.posts != nil {
                    // Back from a post after others: the list is as it was, with the user at the last one.
                    reached = nil
                    await reader.read(keepingRead: true)
                } else {
                    await reader.show(place)
                }
                await reader.refreshIfOld()
            }
            .task(id: words) {
                // Waits for the next letter.
                if !words.isEmpty { try? await Task.sleep(for: .milliseconds(200)) }
                if !Task.isCancelled { await reader.search(words) }
            }
            .onChange(of: isSplit) { _, isSplit in
                // The list comes beside the post that is shown now.
                if isSplit, open != nil, let reached { open = reached }
            }
            .onChange(of: place) {
                (open, reached) = (nil, nil)
                endSelecting()
            }
            .onChange(of: scenePhase) { _, phase in
                if phase == .active, status?.isSet == true { Task { await reader.refreshIfOld() } }
            }
            // Unfollowing, or a sync from another device, can take the shown feed away.
            .onChange(of: reader.feeds) { _, feeds in
                if let post = open, let feeds, !feeds.contains(where: { $0.id == post.feed }) { open = nil }
                if case .feed(let id) = place, let feeds, !feeds.contains(where: { $0.id == id }) {
                    place = .everything
                }
                if case .folder(let name) = place, feeds != nil, !reader.folders.contains(name) { place = .everything }
            }
    }

    private struct Shown: Equatable {
        let place: ReaderPlace
        let isSet: Bool
    }

    private var hasFeeds: Bool { reader.feeds?.isEmpty == false }

    @ViewBuilder
    private var page: some View {
        if let status {
            if !status.isSet {
                RepositorySetupView(
                    model: model, kind: .reader, status: status, symbol: "newspaper",
                    text: "Follow blogs and news sites, and read their posts here."
                ) { settingsForm = $0 }
            } else if reader.feeds?.isEmpty == true {
                noFeeds
            } else {
                panes.paneDivider(at: listWidth)
            }
        } else if let problem = model.repositoryProblems[.reader] {
            ContentUnavailableView(
                "The Reader can't be read", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else {
            ProgressView()
        }
    }

    private var noFeeds: some View {
        ContentUnavailableView {
            Label("Follow your first feed", systemImage: "newspaper")
        } description: {
            Text(
                "Enter the address of a blog or a news site, choose from lists, or bring your feeds from another reader."
            )
            if let problem = reader.problem { Text(problem).foregroundStyle(Palette.red) }
        } actions: {
            Button("Add a feed") { isAdding = true }.pillStyle()
        }
    }

    private var panes: some View {
        AdaptiveScreen(shape: shape, gap: 0) {
            if isSplit {
                ListPanel(isAtScreenEdge: isOpenDuo, isSearching: isSearching) {
                    if isOpenDuo {
                        HStack(spacing: 10) {
                            VStack(alignment: .leading, spacing: 0) {
                                Group { if isSelecting { Text(pageTitle) } else { titleMenu } }
                                    .font(.title2.weight(.bold))
                                    .foregroundStyle(Palette.text)
                                    .accessibilityAddTraits(.isHeader)
                                if !unreadCount.isEmpty {
                                    Text(unreadCount).font(.caption).foregroundStyle(Palette.muted)
                                }
                            }
                            .lineLimit(1)
                            Spacer(minLength: 0)
                        }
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
                if let open {
                    detail(open)
                } else {
                    ContentUnavailableView(
                        "Choose a post", systemImage: "newspaper", description: Text("The one you open shows here."))
                }
            }
            .openPaneEdges(target: layoutTarget, isOpen: open != nil)
        }
    }

    /// A search of unread posts finds the read ones too.
    private var searchPrompt: String {
        place == .everything ? "Search all posts" : "Search \(reader.title)"
    }

    private func detail(_ post: PostID) -> some View {
        PostView(model: model, post: post).id(post)
    }

    // MARK: The list

    private var list: some View {
        ScrollViewReader { proxy in
            posts
                .onChange(of: reached) { _, post in
                    if let post { proxy.scrollTo(post.id, anchor: .center) }
                }
                .onChange(of: open) { _, now in
                    // A list that is covered may not have scrolled.
                    if now != nil { reached = nil } else if let reached { proxy.scrollTo(reached.id, anchor: .center) }
                }
        }
    }

    private var posts: some View {
        List {
            notices
                .listRowInsets(PaneRow.insets())
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            if let posts = reader.posts {
                ForEach(posts, id: \.id) { post in
                    let feed = reader.feed(post.sourceId)
                    if let feed, feed.isFollowing {
                        socialRow(post, in: feed)
                    } else {
                        row(PostRow(post, feed: feed.map(ReaderModel.name) ?? ""), feed: feed)
                    }
                }
                if posts.isEmpty {
                    nothing
                        .listRowBackground(Color.clear)
                        .listRowSeparator(.hidden)
                } else if reader.total > posts.count {
                    Text("These are the newest \(posts.count) of \(reader.total) posts.")
                        .font(.subheadline)
                        .foregroundStyle(Palette.muted)
                        .listRowBackground(Color.clear)
                        .listRowSeparator(.hidden)
                }
            } else if reader.problem == nil {
                ProgressView()
                    .frame(maxWidth: .infinity)
                    .listRowBackground(Color.clear)
                    .listRowSeparator(.hidden)
            }
        }
        #if os(iOS)
            .listStyle(.plain)
            .refreshable { await reader.refresh() }
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
        .syncBubble(model: model, kind: .reader)
        .syncBubble(isWorking: isSavingPicked, working: "Saving to your Library…") { savedPicked }
        // Outside the bubble, which is then above it.
        .selectionCapsule(isShown: !selection.isEmpty) { selectionButtons }
        .onChange(of: reader.posts) { _, posts in model.updateListedPosts(posts ?? []) }
        // Only posts in sight are changed.
        .onChange(of: reader.posts?.map { PostID($0) }) { _, shown in selection.formIntersection(shown ?? []) }
    }

    // MARK: Selecting

    private var pageTitle: String {
        guard isSelecting else { return hasFeeds ? reader.title : "Reader" }
        return selection.isEmpty ? "Select posts" : "\(selection.count) selected"
    }

    /// Those of people the user follows have no read marks.
    private var canSelect: Bool { reader.shownFollowing == nil && reader.posts?.isEmpty == false }

    @ViewBuilder
    private var selectionButtons: some View {
        let picked = (reader.posts ?? []).filter { selection.contains(PostID($0)) }
        Button("Mark as read", systemImage: "checkmark") { markSelected(true) }
            .disabled(picked.allSatisfy(\.read))
        Button("Mark as unread", systemImage: "circle.fill") { markSelected(false) }
            .disabled(!picked.contains(where: \.read))
        if model.canSaveSeveral {
            let pages = LibraryPages.toSave(picked, saved: model.savedItems ?? [])
            Button("Save to Library", systemImage: "bookmark") { savePicked(pages) }
                .disabled(pages.isEmpty || isSavingPicked)
        }
    }

    private func savePicked(_ pages: [SharedContent]) {
        endSelecting()
        isSavingPicked = true
        Task {
            do {
                savedPicked = LibraryPages.ending(pages.count, waiting: try await model.saveToLibrary(pages))
            } catch {
                savedPicked = "Couldn't save: \(AppModel.describe(error))"
            }
            isSavingPicked = false
        }
    }

    private func markSelected(_ read: Bool) {
        let posts = Array(selection)
        endSelecting()
        Task { await reader.setRead(posts, read) }
    }

    private func startSelecting(_ posts: Set<PostID> = []) {
        isSelecting = true
        selection = posts
        // To know which are saved already.
        if model.savedItems == nil { Task { await model.readLibrary() } }
    }

    private func toggle(_ post: PostID) {
        if selection.contains(post) { selection.remove(post) } else { selection.insert(post) }
    }

    private func endSelecting() {
        isSelecting = false
        selection = []
    }

    @ViewBuilder
    private var notices: some View {
        if let problem = reader.problem { Text(problem).foregroundStyle(Palette.red) }
        if let problem = model.repositoryProblems[.reader] { Text(problem).foregroundStyle(Palette.red) }
        if model.repositoryConflicts[.reader] != nil {
            Button("Some files changed on two devices. Choose versions") {
                settingsForm = .repositoryConflicts(.reader)
            }
            .rowActionStyle()
        }
        if reader.shownFollowing != nil, let problem = reader.followingProblem {
            Text(problem).foregroundStyle(Palette.red)
        }
        if let feed = signedOut, reader.posts?.isEmpty == false, let form = model.signInForm(for: feed) {
            Button("Sign in to \(Following.place(feed)) to see new posts") { settingsForm = form }.rowActionStyle()
        }
        if reader.isRefreshing {
            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text("Looking for new posts").foregroundStyle(Palette.muted)
            }
            .font(.subheadline)
            .accessibilityElement(children: .combine)
        } else if let note = failure {
            Text(note).font(.subheadline).foregroundStyle(Palette.muted)
        }
    }

    /// The feed of the list, when its account has to sign in first.
    private var signedOut: ReaderSource? {
        reader.shownFollowing.flatMap { reader.needsSignIn.contains($0.id) ? $0 : nil }
    }

    private var failure: String? {
        let failing = reader.failing
        guard let first = failing.first else { return nil }
        if failing.count > 1 { return "\(failing.count) feeds could not be read the last time." }
        return "\(ReaderModel.name(first)) could not be read: \(first.lastError)"
    }

    @ViewBuilder
    private var nothing: some View {
        if !reader.words.isEmpty {
            ContentUnavailableView.search(text: reader.words)
        } else if let feed = signedOut {
            ContentUnavailableView {
                Label("Sign in to \(Following.place(feed))", systemImage: "person.crop.circle")
            } description: {
                Text(
                    "This list is read with your account \(ReaderModel.name(feed)), which isn't signed in on this device."
                )
            } actions: {
                if let form = model.signInForm(for: feed) {
                    Button("Sign in") { settingsForm = form }.pillStyle()
                }
            }
        } else if case .feed(let id) = place, reader.feed(id)?.supported == false {
            ContentUnavailableView(
                "Not read yet", systemImage: "newspaper",
                description: Text("The Reader keeps this feed, but can't read this kind yet."))
        } else if reader.showsRead || reader.shownFollowing != nil {
            ContentUnavailableView("No posts yet", systemImage: "newspaper")
        } else {
            ContentUnavailableView {
                Label("All caught up", systemImage: "checkmark.circle")
            } actions: {
                Button("Show read posts") { show(place, showsRead: true) }.pillStyle()
            }
        }
    }

    /// A post of someone the user follows: it is read, liked and answered in the list (ADR 0279).
    private func socialRow(_ post: ReaderItem, in feed: ReaderSource) -> some View {
        let id = PostID(post)
        return SocialRow(
            row: PostRow(post, feed: post.author), shape: post.imageShape, conversation: model.listedPost(post, in: feed),
            isOpen: open != nil && (reached ?? open) == id, isSplit: isSplit, signIn: model.signInForm(for: feed), sheets: $conversationSheets,
            onOpen: { open = id }, fullPicture: { await reader.picture(of: id) }
        ) {
            linkButtons(post)
        }
    }

    @ViewBuilder
    private func linkButtons(_ post: ReaderItem) -> some View {
        if let url = SavedRow.webURL(post.url) {
            Button("Open the page", systemImage: "safari") { openURL(url) }
            Button("Copy link", systemImage: "link") { copyToPasteboard(post.url) }
        }
    }

    private func row(_ row: PostRow, feed: ReaderSource?) -> some View {
        let isPicked = selection.contains(row.post)
        // The open post can be picked too, so it is not the open row meanwhile.
        return OpeningRow(
            isOpen: open == row.post && !isSelecting, isSplit: isSplit, mark: Self.mark,
            onOpen: { if isSelecting { toggle(row.post) } else { open = row.post } }
        ) {
            HStack(alignment: .top, spacing: 8) {
                if isSelecting { SelectionMark(isPicked: isPicked) }
                Circle()
                    .fill(row.isRead ? Color.clear : Palette.accent)
                    .frame(width: 8, height: 8)
                    .padding(.top, 4)
                    .accessibilityLabel("Unread")
                    .accessibilityHidden(row.isRead)
                VStack(alignment: .leading, spacing: 3) {
                    PostByline(row: row, feed: feed)
                    HStack(alignment: .top, spacing: 10) {
                        VStack(alignment: .leading, spacing: 3) {
                            Text(row.title)
                                .fontWeight(row.isRead ? .regular : .semibold)
                                .foregroundStyle(row.isRead ? Palette.muted : Palette.text)
                                .lineLimit(3)
                            if !row.excerpt.isEmpty {
                                Text(row.excerpt).font(.subheadline).foregroundStyle(Palette.muted).lineLimit(2)
                            }
                            if let episode = row.episode {
                                HStack(spacing: 4) {
                                    Image(systemName: "headphones").accessibilityLabel("Podcast")
                                    Text(episode)
                                }
                                .font(.footnote)
                                .foregroundStyle(Palette.muted)
                            }
                        }
                        Spacer(minLength: 0)
                        if let picture = row.picture { PostThumbnail(url: picture).opacity(row.isRead ? 0.6 : 1) }
                    }
                }
            }
        }
        .accessibilityAddTraits(isPicked ? .isSelected : [])
        .contextMenu {
            if !isSelecting {
                markButton(row)
                if let post = reader.posts?.first(where: { $0.id == row.id }) { linkButtons(post) }
                Button("Select", systemImage: "checkmark.circle") { startSelecting([row.post]) }
            }
        }
        .swipeActions(edge: .leading) {
            if !isSelecting { markButton(row).tint(Palette.neutralFill) }
        }
    }

    private func markButton(_ row: PostRow) -> some View {
        Button(
            row.isRead ? "Mark as unread" : "Mark as read", systemImage: row.isRead ? "circle.fill" : "checkmark"
        ) {
            Task { await reader.setRead(row.post, !row.isRead) }
        }
    }

    // MARK: Choosing

    private func show(_ place: ReaderPlace, showsRead: Bool) {
        open = nil
        // The change of place reads the list by itself, with what is set here.
        Task { await reader.show(place, showsRead: showsRead) }
        self.place = place
    }

    private var titleMenu: some View {
        ReaderTitleMenu(title: hasFeeds ? reader.title : "Reader", isOn: hasFeeds || !model.myPosts.accounts.isEmpty) { places }
    }

    private var places: some View {
        ReaderPlaceChoices(model: model, place: place) { shown, showsRead in
            if let showsRead { show(shown, showsRead: showsRead) } else { place = shown }
        }
    }

    // MARK: Buttons

    private var unreadCount: String {
        if let feed = reader.shownFollowing { return "Following on \(Following.place(feed))" }
        let unread = reader.unread(place)
        return unread == 0 ? "" : "\(unread) unread"
    }

    @ViewBuilder
    private var barButtons: some View {
        if isSelecting {
            let all = Set((reader.posts ?? []).map { PostID($0) })
            let title = selection == all ? "Deselect all" : "Select all"
            Button(title, systemImage: "checklist") { selection = selection == all ? [] : all }
                .help(title)
                .disabled(all.isEmpty)
            Button("Done", systemImage: "checkmark") { endSelecting() }.help("Done")
        } else {
            addButton
        }
    }

    private var addButton: some View {
        Button {
            isAdding = true
        } label: {
            Label("Add a feed", systemImage: "plus")
        }
        .help("Add a feed")
    }

    @ViewBuilder
    private var moreActions: some View {
        Button("Refresh", systemImage: "arrow.clockwise") { Task { await reader.refresh() } }
            .disabled(reader.isRefreshing)
        if reader.shownFollowing == nil {
            Toggle(
                "Show read posts", systemImage: "eye",
                isOn: Binding(get: { reader.showsRead }, set: { show(place, showsRead: $0) }))
            Divider()
            Button("Select posts", systemImage: "checkmark.circle") { startSelecting() }
                .disabled(!canSelect)
            Button("Mark all read", systemImage: "checkmark") { isMarkingAll = true }
                .disabled(reader.unread(place) == 0)
        }
        Divider()
        Button("Manage feeds", systemImage: "slider.horizontal.3") { isManaging = true }
        Button("Export feeds", systemImage: "square.and.arrow.up") { isExporting = true }
    }

    /// A new feed shows its posts with the others, and one of people the user follows in its own list.
    private func added(_ shown: ReaderPlace) { if place != shown { place = shown } }
}

#if os(iOS)
    /// The system's menu on the title in the bar, where the page has one column.
    struct TitleMenu<Items: View>: ViewModifier {
        let isOn: Bool
        @ViewBuilder let items: Items

        @ViewBuilder
        func body(content: Content) -> some View {
            if isOn {
                content.toolbarTitleDisplayMode(.inline).toolbarTitleMenu { items }
            } else {
                content
            }
        }
    }
#endif

/// The box of a small picture, empty until it is there.
struct ThumbnailBox: View {
    let image: CGImage?

    var body: some View {
        RoundedRectangle(cornerRadius: 8)
            .fill(Palette.line)
            .overlay {
                if let image { Image(decorative: image, scale: 1).resizable().scaledToFill() }
            }
            .frame(width: 56, height: 56)
            .clipShape(RoundedRectangle(cornerRadius: 8))
            .accessibilityHidden(true)
    }
}

/// The first picture of a post. Nothing takes its place when it cannot be loaded.
struct PostThumbnail: View {
    let url: URL
    @State private var image: CGImage?
    @State private var isGone = false

    var body: some View {
        if !isGone {
            ThumbnailBox(image: image)
                .task(id: url) {
                    let found = try? await CopyPictures.shared.thumbnail(url)
                    guard !Task.isCancelled else { return }
                    image = found
                    // One that is a pixel or two counts visits.
                    isGone = found.map { min($0.width, $0.height) <= 2 } ?? true
                }
        }
    }
}

/// The folders and feeds in the sidebar of the Mac and the iPad, while the Reader is open.
struct ReaderSidebar<Tag: Hashable>: View {
    let reader: ReaderModel
    /// How many of the user's posts have new replies. Nil without an account that posts.
    let myPosts: Int?
    let selected: Tag?
    let tag: (ReaderPlace) -> Tag

    var body: some View {
        if let myPosts {
            Section {
                Label("My Posts", systemImage: "person.crop.rectangle.stack").badge(myPosts).sidebarTag(tag(.myPosts), selected: selected)
            }
        }
        if !reader.following.isEmpty {
            Section("Following") { rows(reader.following) }
        }
        ForEach(reader.folders, id: \.self) { folder in
            Section {
                Label("All of \(folder)", systemImage: "folder")
                    .badge(reader.unread(.folder(folder)))
                    .sidebarTag(tag(.folder(folder)), selected: selected)
                rows(reader.feeds(in: folder))
            } header: {
                Text(folder)
            }
        }
        if !reader.feeds(in: "").isEmpty {
            Section("Feeds") { rows(reader.feeds(in: "")) }
        }
    }

    private func rows(_ feeds: [ReaderSource]) -> some View {
        ForEach(feeds, id: \.id) { feed in
            Label {
                Text(ReaderModel.name(feed)).lineLimit(1)
            } icon: {
                FeedBadge(feed: feed, size: 20)
            }
            .badge(Int(feed.unread))
            .sidebarTag(tag(.feed(feed.id)), selected: selected)
        }
    }
}
