import OmasivKit
import OmasivSync
import SwiftUI

/// What the user's own accounts posted, in the Reader (ADR 0255), laid out as the Reader's other lists are.
struct MyPostsView: View {
    let model: AppModel
    @Binding var place: ReaderPlace
    /// Whether its title chooses the list. Not when the phone's list of feeds does.
    var choosesPlace = true

    /// The dot of a post with new replies, and the space after it.
    private static let mark: CGFloat = 16

    @State private var open: MyPostSubject?
    @State private var signingIn: SettingsForm?
    @State private var size = CGSize.zero
    @State private var minX: CGFloat = 0
    @Environment(\.creaseX) private var creaseX
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(OpenPane.self) private var openPane: OpenPane?

    private var mine: MyPostsModel { model.myPosts }
    private var shape: LayoutShape { LibraryLayouts.shape(target: layoutTarget, size: size) }
    private var isSplit: Bool {
        if case .split = shape { return true }
        return false
    }
    private var listWidth: CGFloat? { LibraryLayouts.listWidth(shape, total: size.width, minX: minX, crease: creaseX) }
    private var isOpenDuo: Bool { isSplit && [.duoBook, .duoFull].contains(layoutTarget) }

    var body: some View {
        panes
            .paneDivider(at: listWidth)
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
            .navigationTitle(title)
            .twoPaneBar(
                target: layoutTarget, listWidth: listWidth, textEdge: PaneRow.textEdge(mark: Self.mark),
                subtitle: newPosts, showsButtons: true, showsStatus: true, hasMore: false
            ) {
                // The Mac chooses in the sidebar.
                if layoutTarget == .mac { Text(title) } else { titleMenu }
            } status: {
                refreshButton
            } buttons: {
                MyPostsFilterMenu(mine: mine)
            } more: {
                EmptyView()
            }
            #if os(iOS)
                .modifier(TitleMenu(isOn: choosesPlace && !isSplit) { places })
            #endif
            .navigationDestination(
                item: Binding(get: { isSplit ? nil : open }, set: { if !isSplit { open = $0 } })
            ) { subject in
                detail(subject)
                    #if os(iOS)
                        .navigationBarTitleDisplayMode(.inline)
                    #endif
            }
            .offers(.page, mine.isReading ? [:] : [.refresh: { Task { await mine.read() } }])
            .settingsFormSheet(model: model, form: $signingIn)
            .onChange(of: signingIn) { was, now in
                if was != nil, now == nil { Task { await mine.read() } }
            }
            .task {
                await mine.open()
                await model.notifications.askIfNeeded(for: .replies)
            }
            .answers(.myPosts, in: model)
            // The editor asks for a post (ADR 0255).
            .onChange(of: model.myPostToOpen, initial: true) { _, asked in
                guard let asked else { return }
                open = asked
                model.myPostToOpen = nil
            }
            .onChange(of: mine.accounts.isEmpty, initial: true) { _, none in
                if none, model.loaded { place = .everything }
            }
    }

    private var title: String { "My Posts" }

    private var newPosts: String {
        let new = mine.list?.new ?? 0
        return new == 0 ? "" : "\(new) with new replies"
    }

    private var places: some View {
        ReaderPlaceChoices(model: model, place: place) { shown, showsRead in
            if let showsRead { Task { await model.reader.show(shown, showsRead: showsRead) } }
            place = shown
        }
    }

    private var titleMenu: some View { ReaderTitleMenu(title: title) { places } }

    private var refreshButton: some View {
        Button("Refresh", systemImage: "arrow.clockwise") { Task { await mine.read() } }
            .help("Refresh")
            .disabled(mine.isReading)
    }

    private func detail(_ subject: MyPostSubject) -> some View {
        MyPostPage(model: model, subject: subject)
            .id(subject)
            .background(Palette.page.ignoresSafeArea())
    }

    // MARK: The list

    private var panes: some View {
        AdaptiveScreen(shape: shape, gap: 0) {
            if isSplit {
                ListPanel(isAtScreenEdge: isOpenDuo, isSearching: false) {
                    if isOpenDuo {
                        VStack(alignment: .leading, spacing: 0) {
                            titleMenu
                                .font(.title2.weight(.bold))
                                .foregroundStyle(Palette.text)
                                .accessibilityAddTraits(.isHeader)
                            if !newPosts.isEmpty { Text(newPosts).font(.caption).foregroundStyle(Palette.muted) }
                        }
                        .lineLimit(1)
                        .frame(maxWidth: .infinity, alignment: .leading)
                    }
                } content: {
                    list
                }
            } else {
                list
            }
        } secondary: {
            Group {
                if let open {
                    detail(open)
                } else {
                    ContentUnavailableView(
                        "Choose a post", systemImage: "person.crop.rectangle.stack",
                        description: Text("The one you open shows here with its replies."))
                }
            }
            .openPaneEdges(target: layoutTarget, isOpen: open != nil)
        }
    }

    private var list: some View {
        List {
            Group {
                if mine.isFiltered { filterLine }
                notices
            }
            .listRowInsets(PaneRow.insets())
            .listRowBackground(Color.clear)
            .listRowSeparator(.hidden)
            if let rows = mine.list?.rows {
                ForEach(rows, id: \.key) { row($0) }
                Group {
                    if rows.isEmpty, !(mine.isReading && !mine.isFiltered) { nothing }
                    if mine.hasOlder { older }
                }
                .listRowInsets(PaneRow.insets())
                .listRowBackground(Color.clear)
                .listRowSeparator(.hidden)
            }
        }
        #if os(iOS)
            .listStyle(.plain)
            .refreshable { await mine.read() }
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
        .syncBubble(isWorking: mine.isReading, working: "Reading your posts…") {
            mine.shownAccounts.contains { mine.problems[$0.id] != nil }
                ? "Couldn't read everything" : "Updated just now"
        }
    }

    /// The filters in use, above the posts, with Clear.
    private var filterLine: some View {
        HStack(spacing: 8) {
            Text(mine.filterText).foregroundStyle(Palette.text)
            Spacer(minLength: 0)
            Button("Clear") { Task { await mine.clearFilter() } }
                .buttonStyle(.borderless)
                .foregroundStyle(Palette.accent)
        }
        .font(.footnote)
    }

    @ViewBuilder
    private var notices: some View {
        if let problem = mine.problem { StatusNote(text: problem, isProblem: true) }
        ForEach(mine.shownAccounts) { account in
            if let error = mine.problems[account.id] {
                VStack(alignment: .leading, spacing: 8) {
                    if error.code == "signedOut" {
                        StatusNote(text: "\(account.label) isn't signed in on this device.")
                        Button("Sign In") { signingIn = .editService(account.id) }.pillStyle().controlSize(.small)
                    } else {
                        StatusNote(
                            text: "\(account.label) could not be read: \(AppModel.describe(error))", isProblem: true)
                        Button("Try Again") { Task { await mine.read() } }.pillStyle().controlSize(.small)
                            .disabled(mine.isReading)
                    }
                }
            }
        }
    }

    @ViewBuilder
    private var nothing: some View {
        if mine.isFiltered {
            ContentUnavailableView {
                Label("No posts match", systemImage: "line.3.horizontal.decrease")
            } actions: {
                Button("Clear Filters") { Task { await mine.clearFilter() } }.pillStyle()
            }
        } else if !mine.shownAccounts.contains(where: { mine.problems[$0.id] != nil }) {
            ContentUnavailableView("No posts yet", systemImage: "person.crop.rectangle.stack")
        }
    }

    private var older: some View {
        RowWithActions {
            Text("Posts back to \(SavedRow.day(mine.list?.until ?? "", now: Date()))")
                .font(.subheadline).foregroundStyle(Palette.muted)
        } actions: {
            Button("Load Older") { Task { await mine.readOlder() } }.disabled(mine.isReading)
        }
    }

    private func row(_ row: MyPostsRow) -> some View {
        OpeningRow(
            isOpen: open?.key == row.key, isSplit: isSplit, mark: Self.mark, onOpen: { open = MyPostSubject(row) }
        ) {
            HStack(alignment: .top, spacing: 8) {
                Circle()
                    .fill(row.new > 0 ? Palette.accent : Color.clear)
                    .frame(width: 8, height: 8)
                    .padding(.top, 4)
                    .accessibilityHidden(true)
                VStack(alignment: .leading, spacing: 3) {
                    HStack(spacing: 6) {
                        Text(mine.about(row)).lineLimit(1)
                        Spacer(minLength: 2)
                        Text(PostRow.date(row.at, now: Date())).fixedSize()
                    }
                    .font(.footnote)
                    .foregroundStyle(Palette.muted)
                    HStack(alignment: .top, spacing: 10) {
                        Text(mine.title(row)).foregroundStyle(Palette.text).lineLimit(3)
                        Spacer(minLength: 0)
                        if let picture = mine.posts(of: row).lazy.compactMap({ SavedRow.webURL($0.post.item.image) })
                            .first
                        {
                            PostThumbnail(url: picture)
                        }
                    }
                    MyPostCounts(row: row)
                }
            }
        }
        .contextMenu {
            ForEach(mine.places(row.key), id: \.self) { MyPostLink(place: $0) }
        }
    }
}

/// Opens a post on its network.
struct MyPostLink: View {
    let place: ConversationPlace
    @Environment(\.openURL) private var openURL

    var body: some View {
        if let url = SavedRow.webURL(place.url) {
            Button("Open on \(place.name)", systemImage: "safari") { openURL(url) }
        }
    }
}

/// A row's replies and likes, and how many of the replies are new.
struct MyPostCounts: View {
    let row: MyPostsRow

    var body: some View {
        HStack(spacing: 14) {
            count(row.replies, "arrowshape.turn.up.left")
            count(row.likes, "heart")
            Spacer(minLength: 0)
            if row.new > 0 { Text("\(row.new) new").fontWeight(.semibold).foregroundStyle(Palette.accent) }
        }
        .font(.footnote)
        .foregroundStyle(Palette.muted)
        .accessibilityElement(children: .ignore)
        .accessibilityLabel(Self.words(row))
    }

    private func count(_ n: Int64, _ symbol: String) -> some View {
        HStack(spacing: 4) {
            Image(systemName: symbol)
            Text(n.formatted()).monospacedDigit()
        }
    }

    static func words(_ row: MyPostsRow) -> String {
        [
            row.replies == 1 ? "1 reply" : "\(row.replies) replies", row.likes == 1 ? "1 like" : "\(row.likes) likes",
            row.new == 0 ? "" : "\(row.new) new",
        ].filter { !$0.isEmpty }.joined(separator: ", ")
    }
}

/// The filters of My Posts, as an icon button with a menu, as a collection's are.
struct MyPostsFilterMenu: View {
    let mine: MyPostsModel

    var body: some View {
        Menu {
            ForEach([CrossPostDestination.bluesky, .fediverse]) { network in
                let accounts = mine.accounts.filter { $0.service == network.rawValue }
                if !accounts.isEmpty {
                    Section(network.title) {
                        ForEach(accounts) { account in
                            Toggle(
                                account.label,
                                isOn: Binding(
                                    get: { mine.isChosen(account) },
                                    set: { on in Task { await mine.choose(account, on) } }))
                        }
                    }
                }
            }
            Picker(
                "Posted From", selection: Binding(get: { mine.from }, set: { from in Task { await mine.choose(from) } })
            ) {
                ForEach(MyPostsModel.From.allCases) { Text($0.title).tag($0) }
            }
            .pickerStyle(.inline)
            if mine.sites.count > 1 || mine.site != nil {
                Picker(
                    "Site",
                    selection: Binding(get: { mine.site?.id }, set: { id in Task { await mine.choose(site: id) } })
                ) {
                    Text("Every Site").tag(UUID?.none)
                    ForEach(mine.sites) { Text($0.name).tag(Optional($0.id)) }
                }
                .pickerStyle(.inline)
            }
        } label: {
            Label("Filter", systemImage: "line.3.horizontal.decrease")
                .symbolVariant(mine.isFiltered ? .circle.fill : .none)
        }
        .menuIndicator(.hidden)
        .help("Filter your posts")
        .accessibilityValue(mine.isFiltered ? mine.filterText : "All posts")
    }
}
