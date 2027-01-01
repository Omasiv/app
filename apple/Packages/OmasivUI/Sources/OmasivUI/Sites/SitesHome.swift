import OmasivKit
import OmasivSync
import SwiftUI

/// The app's main screen, in Apple's split-view layout. The sidebar has the app's destinations, a row of site badges to
/// switch sites, and, for the selected site, its sections, as the old app lays them out. The selected section fills the
/// detail column. Adding a site and signing in are here, so they work from every destination (ADR 0102).
public struct SitesHome: View {
    /// The destinations in the sidebar.
    enum Destination: Hashable {
        case sites
        case activity
        case library(LibrarySection)
        case reader(ReaderPlace)
        case site(UUID, SiteSection)
        /// A settings page. With the settings open, the sidebar becomes the settings' nav (ADR 0114).
        case appSettings(SettingsRoute)
    }

    /// The sections a site has in the sidebar.
    enum SiteSection: Hashable {
        case overview
        case collection(String)
        /// A single file, by its name (ADR 0248).
        case file(String)
        case media
        case health
        case deploys
        case settings(SiteSettingsPage)
    }

    let model: AppModel

    @State private var selection: Destination? = .sites
    /// Where the sidebar was asked to go while a page had unsaved edits (ADR 0213), until the person chooses.
    @State private var leavingTo: Destination??
    /// The site open on the iPhone. While one is open the tab bar shows that site's tabs instead of the app's.
    @State private var openSiteID: UUID?
    @State private var adding = false
    /// What a sync from the menu left to do (ADR 0236): the site whose versions to choose, the Library's or the Reader's
    /// conflicts, or why it failed.
    @State private var clashing: Site?
    @State private var syncForm: SettingsForm?
    @State private var syncProblem: String?
    /// Which collection a new post from the menu goes to, while that is asked (ADR 0238).
    @State private var asksCollection = false
    /// The file open on the open Duo's Media tab, beside the grid.
    @State private var mediaFile: SiteMediaPageFile?
    /// How often a menu or the palette went to a site's page, which closes what is open over it.
    @State private var returns = 0
    @Environment(MenuBoard.self) private var menus: MenuBoard?
    /// Whose posts the Reader's tab shows. The split view has it in its selection.
    @State private var readerPlace = ReaderPlace.everything
    /// What the phone's Reader opens over its feeds (ADR 0264).
    @State private var readerToOpen: ReaderPlace?
    /// The Library's list that was open last: the sidebar's Library row and the phone's tab open it (ADR 0168).
    @SceneStorage("library.section") private var librarySection = LibrarySection.links
    /// The site's collections, for its sidebar sections.
    @State private var collections: [OmasivKit.Collection] = []
    /// The site's single files, below its collections (ADR 0248).
    @State private var files: [SiteFile] = []
    /// The file open on the open Duo, over both panes.
    @State private var openFile: SiteFile?
    /// The open Duo's way into a site's posts (ADR 0178): the collection whose posts are open, which slides the
    /// collections to the left, and the post open in their place. One back button undoes the last of these.
    @State private var openCollection: String?
    @State private var openPost: String?
    /// The post opened from the Health tab of the site's overview, on the phone and the Duo (ADR 0223).
    @State private var healthPost: HealthPost?
    /// The post opened from Changes to publish to fix it (ADR 0226).
    @State private var postToFix: PostToFix?
    /// The copy to open once its site's page is ready (ADR 0230).
    @State private var opening: PostToOpen?
    /// The pinned collection to open once its site's collections are read (ADR 0244).
    @State private var openingPin: CollectionPin?
    /// The pinned collection that is open on the phone, over its site's list of collections.
    @State private var openPin: String?
    /// The search over all sites, kept while a post it found is open (ADR 0233).
    @State private var search = SitesSearch()
    /// The open site's tab on the phone and the Duo.
    @State private var siteTab = SiteTab.overview
    /// The site whose collections are loaded, so a load for the same site keeps what is open.
    @State private var collectionsSiteID: UUID?
    /// The target the root view resolved, and whether the screen is wider than it is tall (ADR 0105).
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.creaseX) private var creaseX
    /// The app's tab that is open, kept when the Duo folds or opens and the tabs are drawn again.
    @SceneStorage("app.tab") private var appTab = AppTab.sites
    @State private var isLandscape = false
    @State private var openPane = OpenPane()
    /// The open post's sidebar, shown in place of the site's while a post is open (ADR 0185).
    @State private var postPanel: PostPanel?
    /// The sidebar, folded away while a post is in focus mode (ADR 0188).
    @State private var columns = NavigationSplitViewVisibility.automatic

    /// The width of the whole window, which the sidebar's percentages are taken from.
    @State private var windowWidth: CGFloat = 1000

    /// The sidebar's width: a share of the window, held between point limits.
    static let sidebarMinimum: CGFloat = 200
    static let sidebarMaximumPoints: CGFloat = 380
    static let sidebarIdealShare: CGFloat = 0.22
    static let sidebarIdealCap: CGFloat = 320
    static let sidebarMaximumShare: CGFloat = 0.35

    static func sidebarWidths(window: CGFloat) -> (ideal: CGFloat, max: CGFloat) {
        let ideal = min(max(window * sidebarIdealShare, sidebarMinimum), sidebarIdealCap)
        let maximum = min(window * sidebarMaximumShare, sidebarMaximumPoints)
        return (ideal, max(maximum, sidebarMinimum))
    }

    public init(model: AppModel) {
        self.model = model
    }

    /// The page can have a list beside what is open, and says how wide that is.
    private var hasList: Bool {
        switch selection {
        case .library?, .reader?: true
        default: false
        }
    }

    private var selectedSiteID: UUID? {
        if case .site(let id, _)? = selection { return id }
        return nil
    }

    private var selectedSite: Site? {
        selectedSiteID.flatMap { id in model.sites.first { $0.id == id } }
    }

    /// The iPad's sidebar layout (ADR 0107) is the regular-width iPad target (ADR 0108). Everything else keeps the tabs.
    public var body: some View {
        Group {
            #if os(iOS)
                if hasSidebar {
                    splitBody
                } else {
                    phoneBody
                }
            #else
                splitBody
            #endif
        }
        .onChange(of: model.sites.map(\.id)) { _, ids in closeRemovedSite(listed: ids) }
        // A site opened from the list starts at its overview; one opened beside the list keeps the tab.
        .onChange(of: openSiteID) { old, new in
            if old == nil { siteTab = openingPin == nil ? .overview : .collections }
            if new == nil { openPin = nil }
        }
        // The Duo was opened: a collection that covered the page is beside the list instead.
        .onChange(of: isSplit) { _, now in
            if now, let name = openPin { (openCollection, openPin) = (name, nil) }
        }
        .onChange(of: model.postToOpen) { _, post in
            if let post { goTo(post) }
        }
        .onChange(of: model.myPostToOpen) { _, post in
            if post != nil { goToMyPosts() }
        }
        .onChange(of: model.notifications.placeToOpen, initial: true) { _, place in
            if let place { goTo(place) }
        }
        .onChange(of: model.systemPlace, initial: true) { _, place in
            if let place { goTo(place) }
        }
        .environment(model.siteIcons)
        .offers(.app, menuActions)
        .onChange(of: menuPages, initial: true) { _, pages in menus?.pages = pages }
        .onDisappear { menus?.pages = [] }
    }

    /// Whether the screen is laid out with the sidebar, not with tabs.
    private var hasSidebar: Bool {
        #if os(iOS)
            layoutTarget == .iPad
        #else
            true
        #endif
    }

    /// Goes to a copy on another site (ADR 0230): its collection in the sidebar, or its site's Overview tab. The post
    /// opens over that page once the site has loaded, as loading another site closes what was open.
    private func goTo(_ post: PostToOpen) {
        model.postToOpen = nil
        opening = post
        if hasSidebar {
            show(.site(post.siteID, .collection(post.collection)))
        } else {
            // Beside the list on the open Duo the site may be open already, and then nothing loads it again.
            let isLoaded = openSiteID == post.siteID && collectionsSiteID == post.siteID
            openSiteID = post.siteID
            siteTab = .overview
            if isLoaded { openWaiting(on: post.siteID) }
        }
    }

    private func goToMyPosts() {
        if !hasSidebar { readerToOpen = .myPosts }
        go(to: .reader(.myPosts))
    }

    /// Goes where a tapped notification leads (ADR 0259). What is typed in an open post is saved first.
    private func goTo(_ place: NotificationPlace) {
        model.notifications.placeToOpen = nil
        Task {
            for post in model.openPosts { await post.draft?.settle() }
            switch place {
            case .activity: go(to: .activity)
            case .deploys(let id):
                guard model.sites.contains(where: { $0.id == id }) else { return go(to: .activity) }
                if !hasSidebar {
                    (healthPost, postToFix) = (nil, nil)
                    model.deploysToOpen = id
                }
                go(to: .site(id, .deploys))
            case .myPost:
                goToMyPosts()
                model.myPostToOpen = MyPostSubject(place)
            case .myPosts: goToMyPosts()
            }
        }
    }

    /// Goes where Spotlight, a shortcut or a widget leads (ADR 0283, 0284, 0285), as the palette does.
    private func goTo(_ place: SystemPlace) {
        model.systemPlace = nil
        func has(_ id: UUID) -> Bool { model.sites.contains { $0.id == id } }
        switch place {
        case .item(.site(let id)) where !has(id): go(to: .sites)
        case .item(.post(let id, _, _)) where !has(id): go(to: .sites)
        case .item(let choice): open(choice)
        case .newPost(let id, _) where !has(id): go(to: .sites)
        case .newPost(let id, let collection):
            // The tabs open the collection as a pinned one, and its list takes the request.
            if !hasSidebar { openingPin = CollectionPin(siteID: id, collection: collection, label: "", icon: "") }
            go(to: .site(id, .collection(collection)), for: .newPost(site: id, collection: collection))
        case .scratchpad:
            model.startsWriting = true
            start(.scratchpad)
        case .newNote: start(.newNote)
        case .reader(let place, let post):
            model.reader.postToOpen = post.map { (place, $0) }
            if !hasSidebar { readerToOpen = place }
            go(to: .reader(place))
        }
    }

    /// Opens a pinned collection from the phone's or the Duo's list of sites. The sidebar selects its page itself.
    private func open(_ pin: CollectionPin) {
        openingPin = pin
        let isLoaded = openSiteID == pin.siteID && collectionsSiteID == pin.siteID
        openSiteID = pin.siteID
        siteTab = .collections
        if isLoaded { openWaiting(on: pin.siteID) }
    }

    /// Opens the pinned collection or the copy that was waiting for its site.
    private func openWaiting(on site: UUID) {
        if let pin = openingPin, pin.siteID == site {
            openingPin = nil
            // One that is gone leaves the list of collections, which no longer has it.
            if collections.contains(where: { $0.name == pin.collection }) {
                openPost = nil
                if isSplit { openCollection = pin.collection } else { openPin = pin.collection }
            }
        }
        guard let post = opening, post.siteID == site else { return }
        opening = nil
        let page = hasSidebar ? String(describing: SiteSection.collection(post.collection)) : "overview"
        postToFix = PostToFix(siteID: site, page: page, path: post.path)
    }

    /// A site removed from the list (ADR 0119) closes its page: the phone goes back to the app's tabs, and the split view
    /// goes back to the sites list, rather than showing a page for a site that is no longer there.
    private func closeRemovedSite(listed ids: [UUID]) {
        if let open = openSiteID, !ids.contains(open) { openSiteID = nil }
        if case .site(let id, _)? = selection, !ids.contains(id) { selection = .sites }
    }

    /// The Mac: a sidebar beside the content.
    private var splitBody: some View {
        withSheets(
            NavigationSplitView(columnVisibility: $columns) {
                SidebarPages(post: postPanel) { siteSidebar } postPage: { PostSidebar(panel: $0) }
                    .navigationSplitViewColumnWidth(
                        min: Self.sidebarMinimum,
                        ideal: Self.sidebarWidths(window: windowWidth).ideal,
                        max: Self.sidebarWidths(window: windowWidth).max)
            } detail: {
                detail
                    .environment(openPane)
                    .playerPill(model.player, lead: hasList ? openPane.lead : 0)
                    .environment(\.inSplitColumn, true)
                    .environment(
                        \.postSidebar,
                        PostSidebarAction(
                            show: { postPanel = $0 }, hide: { if postPanel === $0 { postPanel = nil } },
                            fold: { folded in withAnimation { columns = folded ? .detailOnly : .automatic } },
                            reveal: { withAnimation { columns = .all } }))
                    .pageBackground()
            }
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.size.width) { windowWidth = proxy.size.width }
                }
            }
            .onChange(of: model.siteContents) { old, new in
                // The open site was read before this arrived, so its sections are read again.
                if let id = selectedSite?.id, old[id] != new[id] { Task { await loadCollections() } }
            }
            .fullPlayer(model.player)
            .commandPalette(model: model, onChoose: open)
        )
    }

    // MARK: The menus (ADR 0236)

    /// The site that is open, in the sidebar or in the tabs.
    private var openSite: Site? {
        hasSidebar ? selectedSite : openSiteID.flatMap { id in model.sites.first { $0.id == id } }
    }

    /// The Library or the Reader, while it is the page on screen.
    private var openRepository: AccountRepository? {
        if hasSidebar {
            switch selection {
            case .library?: return .library
            // The user's own posts are not in the Reader's repository.
            case .reader(.myPosts)?: return nil
            case .reader?: return .reader
            default: return nil
            }
        }
        guard openSiteID == nil else { return nil }
        switch appTab {
        case .library: return .library
        case .reader: return .reader
        default: return nil
        }
    }

    /// What the menus can do from any page.
    private var menuActions: MenuBoard.Actions {
        var actions: MenuBoard.Actions = [
            .settings: { go(to: .appSettings(.accounts)) },
            .addSite: { adding = true },
            .searchSites: { searchSites() },
            .sites: { go(to: .sites) },
            .activity: { go(to: .activity) },
            .library: { go(to: .library(librarySection)) },
            .reader: { go(to: .reader(hasSidebar ? .everything : readerPlace)) },
        ]
        // Before the Library has been read its page tells whether it is set up.
        if model.repositories[.library]?.isSet != false {
            actions[.newNote] = { start(.newNote) }
            actions[.scratchpad] = { start(.scratchpad) }
            actions[.saveLink] = { start(.saveLink) }
            actions[.newMap] = { start(.newMap) }
        }
        // A collection's own page starts a post in that collection.
        if hasSidebar, let site = selectedSite, !collections.isEmpty {
            actions[.newPost] = { if collections.count == 1 { startPost(on: site.id, in: collections[0]) } else { asksCollection = true } }
        }
        if hasSidebar { actions[.palette] = { menus?.togglePalette() } }
        if canSync { actions[.sync] = { sync() } }
        for page in menuPages { actions[.page(page.destination)] = { go(to: page.destination) } }
        return actions
    }

    /// The open site's pages, as in its sidebar.
    private var menuPages: [MenuBoard.Page] {
        guard let site = openSite else { return [] }
        func page(_ section: SiteSection, _ title: String, _ symbol: String) -> MenuBoard.Page {
            MenuBoard.Page(destination: .site(site.id, section), title: title, symbol: symbol)
        }
        // A phone's list of collections opens them; Health and Deploys are on its Overview.
        guard hasSidebar else {
            return [
                page(.overview, "Overview", "square.grid.2x2"),
                page(.collection(""), "Collections", "doc.text"),
                page(.media, "Media", "photo.on.rectangle"),
                page(.settings(.general), "Site Settings", "gearshape"),
            ]
        }
        return [page(.overview, "Overview", "square.grid.2x2")]
            + collections.map { page(.collection($0.name), Self.name($0), CollectionIcon.symbol($0.icon)) }
            + [
                page(.media, "Media", "photo.on.rectangle"),
                page(.health, "Health", "waveform.path.ecg"),
                page(.deploys, "Deploys", "arrow.triangle.2.circlepath"),
                page(.settings(.general), "Site Settings", "gearshape"),
            ]
    }

    /// Opens a collection with a new post over it.
    private func startPost(on site: UUID, in collection: OmasivKit.Collection) {
        go(to: .site(site, .collection(collection.name)), for: .newPost(site: site, collection: collection.name))
    }

    /// Goes to a page from a menu, once the person agrees to leave unsaved edits (ADR 0213). The request is started there.
    private func go(to destination: Destination, for request: MenuBoard.Request? = nil) {
        menus?.request = request
        guard hasSidebar else {
            if model.unsavedEdits { leavingTo = .some(destination) } else { show(destination) }
            return
        }
        if !model.unsavedEdits { show(destination) } else if destination != selection { leavingTo = .some(destination) }
    }

    /// Opens what the palette found (ADR 0237).
    private func open(_ choice: CommandPalette.Choice) {
        switch choice {
        case .command: break
        case .site(let id): go(to: .site(id, .overview))
        case .library(let place):
            let request = MenuBoard.Request.open(place)
            if let section = request.section { go(to: .library(section), for: request) }
        case .post(let site, let collection, let path):
            Task {
                // It may be the post that is open, which is read again: what is typed is in its draft first.
                for post in model.openPosts where post.siteID == site { await post.draft?.settle() }
                opening = PostToOpen(siteID: site, collection: collection, path: path)
                // The tabs open it over the site's Overview, as they do a copy on another site.
                go(to: .site(site, hasSidebar ? .collection(collection) : .overview))
            }
        }
    }

    /// Opens a page: the sidebar's selection, or the tab that has it.
    private func show(_ destination: Destination?) {
        guard !hasSidebar else {
            let isThere = destination == selection
            if case .site(let id, _)? = destination {
                // A new stack: nothing stays open over the page.
                postToFix = nil
                returns += 1
                selection = destination
                if isThere, collectionsSiteID == id { openWaiting(on: id) }
            } else {
                selection = destination
            }
            return
        }
        switch destination {
        case .sites?, nil: (openSiteID, appTab) = (nil, .sites)
        case .activity?: (openSiteID, appTab) = (nil, .activity)
        case .library(let section)?: (openSiteID, librarySection, appTab) = (nil, section, .library)
        case .reader(let place)?: (openSiteID, readerPlace, appTab) = (nil, place, .reader)
        case .appSettings?: (openSiteID, appTab) = (nil, .settings)
        case .site(let id, let section)?:
            // Nothing loads a site again that is open already, so what waits for it opens now.
            let isLoaded = openSiteID == id && collectionsSiteID == id
            defer { if isLoaded { openWaiting(on: id) } }
            openSiteID = id
            switch section {
            case .overview, .health, .deploys: siteTab = .overview
            case .collection, .file: siteTab = .collections
            case .media: siteTab = .media
            case .settings: siteTab = .settings
            }
        }
    }

    /// Starts something in the Library: its list opens, then takes the request.
    private func start(_ request: MenuBoard.Request) {
        guard let section = request.section else { return }
        go(to: .library(section), for: request)
    }

    private var isOnSites: Bool { hasSidebar ? selection == .sites : openSiteID == nil && appTab == .sites }

    /// Goes to the search over all sites (ADR 0233).
    private func searchSites() {
        let isThere = isOnSites
        go(to: .sites)
        Task {
            // The field takes the keyboard only once its page is there.
            if !isThere { try? await Task.sleep(for: .milliseconds(200)) }
            if isOnSites { search.isPresented = true }
        }
    }

    private var canSync: Bool {
        if let site = openSite { return model.siteSyncs[site.id]?.isWorking != true }
        if let kind = openRepository { return model.repositories[kind]?.isLinked == true && model.repositoryWork[kind] == nil }
        if isOnSites { return !model.isSyncingSites && !model.isSyncing }
        return model.iCloudSync && !model.isSyncing
    }

    /// Syncs what is on screen: the site, the Library or the Reader, or every site on the sites list; else the list itself. What went wrong is said here,
    /// as the page may not show it.
    private func sync() {
        if let site = openSite {
            // Its Overview says how to download it.
            guard model.client.hasClone(site) else { return go(to: .site(site.id, .overview)) }
            Task {
                await model.syncSite(site)
                let sync = model.siteSyncs[site.id] ?? SiteSync()
                if !sync.clashes.isEmpty { clashing = site }
                if let problem = sync.problem { syncProblem = problem }
            }
        } else if let kind = openRepository {
            Task {
                // A failure shows above the page's list.
                try? await model.syncRepository(kind)
                if model.repositoryConflicts[kind] != nil { syncForm = .repositoryConflicts(kind) }
            }
        } else if isOnSites {
            // The list's button says how it went.
            Task { await model.syncSites() }
        } else {
            Task { await model.refresh() }
        }
    }

    /// The sidebar's selection, held while the page on screen has unsaved edits until the person chooses (ADR 0213).
    private var guardedSelection: Binding<Destination?> {
        Binding(
            get: { selection },
            set: { new in
                if model.unsavedEdits, new != selection {
                    leavingTo = .some(new)
                } else {
                    selection = new
                }
            })
    }

    /// The sidebar's own content: the app's places, a site's, or the settings'.
    private var siteSidebar: some View {
                VStack(spacing: 0) {
                    List(selection: guardedSelection) {
                        if isSettingsOpen {
                            settingsNav
                        } else if let site = selectedSite, case .site(_, .settings)? = selection {
                            siteSettingsNav(site)
                        } else if let site = selectedSite {
                            Section {
                                SiteCard(
                                    site: site, sites: model.sites,
                                    onSelect: { id in selection = .site(id, .overview) })
                            }
                            Section {
                                Label("Overview", systemImage: "square.grid.2x2")
                                    .sidebarTag(Destination.site(site.id, .overview), selected: selection)
                                ForEach(model.pinnedFirst(collections, of: site.id), id: \.name) { c in
                                    HStack(spacing: 8) {
                                        Label(Self.name(c), systemImage: CollectionIcon.symbol(c.icon))
                                        Spacer(minLength: 0)
                                        PinMark(pin: CollectionPin(c, site: site.id), model: model)
                                    }
                                    .sidebarTag(Destination.site(site.id, .collection(c.name)), selected: selection)
                                    .pinActions(CollectionPin(c, site: site.id), in: model)
                                }
                            } header: {
                                Text(site.name)
                            }
                            if !files.isEmpty {
                                Section("Files") {
                                    ForEach(files) { file in
                                        Label(file.title, systemImage: Self.symbol(file))
                                            .sidebarTag(Destination.site(site.id, .file(file.name)), selected: selection)
                                    }
                                }
                            }
                            Section("Site") {
                                Label("Media", systemImage: "photo.on.rectangle")
                                    .sidebarTag(Destination.site(site.id, .media), selected: selection)
                                Label("Health", systemImage: "waveform.path.ecg")
                                    .sidebarTag(Destination.site(site.id, .health), selected: selection)
                                Label("Deploys", systemImage: "arrow.triangle.2.circlepath")
                                    .sidebarTag(Destination.site(site.id, .deploys), selected: selection)
                                Label("Settings", systemImage: "gearshape")
                                    .sidebarTag(Destination.site(site.id, .settings(.general)), selected: selection)
                            }
                        } else {
                            Section {
                                Label("All sites", systemImage: "square.stack")
                                    .sidebarTag(Destination.sites, selected: selection)
                                Label("Activity", systemImage: "clock.arrow.circlepath")
                                    .badge(model.outbox.needsUser.count)
                                    .sidebarTag(Destination.activity, selected: selection)
                                // Its lists are below while it is open; this opens the one that was open last.
                                Button {
                                    selection = .library(librarySection)
                                } label: {
                                    Label("Library", systemImage: "books.vertical")
                                        .foregroundStyle(.primary)
                                        .frame(maxWidth: .infinity, alignment: .leading)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                                Label("Reader", systemImage: "newspaper")
                                    .badge(model.reader.unread(.everything))
                                    .sidebarTag(Destination.reader(.everything), selected: selection)
                            }
                            if case .reader? = selection {
                                ReaderSidebar(
                                    reader: model.reader,
                                    myPosts: model.myPosts.accounts.isEmpty ? nil : Int(model.myPosts.list?.new ?? 0),
                                    selected: selection
                                ) { Destination.reader($0) }
                            } else if case .library? = selection {
                                Section("Library") {
                                    ForEach(LibrarySection.allCases) { section in
                                        Label(section.title, systemImage: section.symbol)
                                            .sidebarTag(Destination.library(section), selected: selection)
                                    }
                                }
                            } else {
                                if !model.pinnedCollections.isEmpty {
                                    Section("Pinned") {
                                        ForEach(model.pinnedCollections, id: \.pin) { pin, site in
                                            PinnedRow(pin: pin, site: site)
                                                .sidebarTag(Destination.site(site.id, .collection(pin.collection)), selected: selection)
                                                .pinActions(pin, in: model)
                                        }
                                    }
                                }
                                Section("Sites") {
                                    ForEach(model.sites) { site in
                                        Label {
                                            Text(site.name)
                                        } icon: {
                                            SiteBadge(name: site.name, size: 20, siteID: site.id)
                                        }
                                        .sidebarTag(Destination.site(site.id, .overview), selected: selection)
                                    }
                                }
                            }
                        }
                    }
                    .sidebarSymbols()
                    .navigationTitle("Omasiv")
                    .task(id: selectedSiteID) { await loadCollections() }
                    // The sidebar goes to the page itself, not to the post left open over it.
                    .onChange(of: selection) {
                        postToFix = nil
                        // Loading another site opens the waiting post. This site is loaded already.
                        if let id = selectedSiteID, id == collectionsSiteID { openWaiting(on: id) }
                    }
                    // The app's Settings sits at the foot of the sidebar, pinned below the list, on the app's own pages only
                    // (ADR 0114). A site's sidebar has that site's Settings.
                    if showsSettingsFoot {
                        Divider()
                        Button {
                            selection = .appSettings(.accounts)
                        } label: {
                            Label("Settings", systemImage: "gearshape")
                                .foregroundStyle(Palette.text)
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(.horizontal, 16)
                                .padding(.vertical, 12)
                                .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                    }
                }
                // Nothing is typed in the sidebar, so the keyboard does not lift its foot.
                .ignoresSafeArea(.keyboard, edges: .bottom)
    }

    /// The iPhone's bottom tabs are contextual. With no site open they are the app's: Sites, Activity, Library, Reader and
    /// Settings.
    /// Opening a site replaces them with that site's: Overview, Collections, Media and Settings.
    private var phoneBody: some View {
        withSheets(
            Group {
                if let id = openSiteID, let site = model.sites.first(where: { $0.id == id }) {
                    siteTabs(site)
                } else {
                    appTabs
                }
            }
        )
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size) {
                    isLandscape = proxy.size.width > proxy.size.height
                }
            }
        }
    }

    /// The shape the registry gives the sites list for this target and orientation.
    private var siteListShape: LayoutShape {
        SitesLayouts.registry.shape(for: .siteList, target: layoutTarget, isLandscape: isLandscape) ?? .single
    }

    private var isSplit: Bool {
        if case .split = siteListShape { return true }
        return false
    }

    /// The sites list beside the detail in a split. The list takes the registry's primary width and the detail the rest,
    /// with a line between them. The list's buttons and the open site's are in the bar
    /// (ADR 0137, 0176). Each side is clipped, so a wide row cannot push the other across the hinge.
    private func wideSplit<Detail: View>(@ViewBuilder _ detail: () -> Detail) -> some View {
        paneSplit {
            SiteListView(
                model: model, onAdd: { adding = true }, onOpen: { openSiteID = $0 }, search: search,
                panel: SiteListView.Panel(openID: openSiteID), onOpenPin: { open($0) })
        } detail: {
            detail()
        }
    }

    /// A panel and the page beside it, split as the registry says, with a line between them.
    private func paneSplit<Primary: View, Detail: View>(
        @ViewBuilder primary: () -> Primary, @ViewBuilder detail: () -> Detail
    ) -> some View {
        AdaptiveScreen(shape: siteListShape, gap: 0) {
            primary()
        } secondary: {
            detail().clipped()
        }
        .overlay {
            GeometryReader { proxy in
                Color.clear.paneDivider(
                    at: LibraryLayouts.listWidth(
                        siteListShape, total: proxy.size.width, minX: proxy.frame(in: .global).minX, crease: creaseX))
            }
            .allowsHitTesting(false)
        }
        .environment(\.isBesidePanel, true)
        .pageBackground()
        .barBesidePanel()
    }

    /// Closes the open site, which brings back the app's tabs. In the landscape split it is at the top of the rail, as the
    /// Library's back is (ADR 0176), and closing leaves the sites list with its placeholder.
    @ToolbarContentBuilder
    private var backToSites: some ToolbarContent {
        ToolbarItem(placement: .navigation) {
            Button {
                openSiteID = nil
            } label: {
                Label(isSplit ? "Close the site" : "Sites", systemImage: "chevron.backward")
            }
        }
    }

    /// A site's page: alone in portrait, beside the sites list in the landscape split.
    @ViewBuilder
    private func sitePage<Content: View>(@ViewBuilder _ content: () -> Content) -> some View {
        Group {
            if isSplit {
                wideSplit(content)
            } else {
                content()
            }
        }
        #if os(iOS)
            .toolbarBackground(Palette.page, for: .navigationBar)
        #endif
    }

    private var appTabs: some View {
        TabView(selection: $appTab) {
            NavigationStack {
                if isSplit {
                    wideSplit {
                        ContentUnavailableView(
                            "Choose a site", systemImage: "square.stack",
                            description: Text("The site you open shows here."))
                    }
                } else {
                    SiteListView(
                        model: model, onAdd: { adding = true }, onOpen: { openSiteID = $0 }, search: search,
                        onOpenPin: { open($0) })
                }
            }
            #if os(iOS)
                .toolbarBackground(Palette.page, for: .navigationBar)
            #endif
            .tabItem { Label("Sites", systemImage: "square.stack") }
            .tag(AppTab.sites)

            NavigationStack {
                ActivityView(
                    model: model, onOpen: { openSiteID = $0 }, onSignIn: { go(to: .appSettings(.accounts)) })
            }
            .tabItem { Label("Activity", systemImage: "clock.arrow.circlepath") }
            .badge(model.outbox.needsUser.count)
            .tag(AppTab.activity)

            PhoneLibrary(model: model, section: $librarySection)
            #if os(iOS)
                .toolbarBackground(Palette.page, for: .navigationBar)
            #endif
            .tabItem { Label("Library", systemImage: "books.vertical") }
            .tag(AppTab.library)

            PhoneReader(model: model, place: $readerPlace, asked: $readerToOpen)
            #if os(iOS)
                .toolbarBackground(Palette.page, for: .navigationBar)
            #endif
            .tabItem { Label("Reader", systemImage: "newspaper") }
            .tag(AppTab.reader)

            AppSettingsPage(model: model)
                .tabItem { Label("Settings", systemImage: "gearshape") }
                .tag(AppTab.settings)
        }
        #if os(iOS)
            .toolbarBackground(Palette.page, for: .tabBar)
            .playerAccessory(model.player)
        #endif
    }

    /// The open site's tabs. Overview leads back to the Sites tab. Health and Deploys are still reached from its rows.
    private func siteTabs(_ site: Site) -> some View {
        TabView(selection: $siteTab) {
            NavigationStack {
                sitePage {
                    SiteOverviewView(model: model, site: site, openPost: $healthPost)
                }
                // On the stack's root, as the collections' is below. On the open Duo it covers both panes.
                .navigationDestination(item: $healthPost) { post in
                    SitePostView(
                        model: model, siteID: site.id.uuidString, path: post.path, address: "",
                        onOpenPost: { healthPost = HealthPost(path: $0) }, startsInFields: post.inFields
                    )
                    .id(post.path)
                    .pageBackground()
                }
                .toolbar { backToSites }
                .changesToPublish(model: model, site: site, page: "overview", fixing: $postToFix)
            }
            .id(isSplit)
            .tabItem { Label("Overview", systemImage: "square.grid.2x2") }
            .tag(SiteTab.overview)

            NavigationStack {
                Group {
                    if isSplit, openCollection != nil {
                        collectionsSplit(site)
                            .transition(.move(edge: .trailing))
                    } else {
                        sitePage {
                            collectionsList(site)
                                .pageTitle("Collections")
                        }
                        .transition(.move(edge: .leading))
                    }
                }
                .animation(.smooth, value: openCollection)
                // On the stack's root, not inside the branch above: a destination declared in a branch that is put in
                // after the stack exists pops back on its first push.
                .navigationDestination(item: Binding(get: { isSplit ? openPost : nil }, set: { openPost = $0 })) { path in
                    SitePostView(
                        model: model, siteID: site.id.uuidString, path: path, address: "",
                        collection: openCollection ?? "", onOpenPost: { openPost = $0 }
                    )
                        .id(path)
                        .pageBackground()
                }
                .navigationDestination(item: Binding(get: { isSplit ? openFile : nil }, set: { openFile = $0 })) { file in
                    filePage(site, file)
                }
                .navigationDestination(item: Binding(get: { isSplit ? nil : openPin }, set: { openPin = $0 })) { name in
                    EntriesView(
                        model: model, site: site, collection: name,
                        title: collections.first { $0.name == name }.map { Self.name($0) } ?? name)
                }
                .toolbar {
                    if isSplit, openCollection != nil {
                        oneBack
                    } else {
                        backToSites
                    }
                }
                .changesToPublish(model: model, site: site, page: "collections", fixing: $postToFix)
            }
            .tabItem { Label("Collections", systemImage: "doc.text") }
            .tag(SiteTab.collections)

            NavigationStack {
                SiteMediaPage(model: model, site: site, open: $mediaFile, pairs: isSplit) { grid, file in
                    if let file { mediaSplit(grid, file) } else { sitePage { grid } }
                }
                .toolbar {
                    if isSplit, mediaFile != nil {
                        ToolbarItem(placement: .navigation) {
                            Button {
                                withAnimation(.smooth) { mediaFile = nil }
                            } label: {
                                Label("Media", systemImage: "chevron.backward")
                            }
                        }
                    } else {
                        backToSites
                    }
                }
                    .changesToPublish(model: model, site: site, page: "media", fixing: $postToFix)
            }
            // Its files are the site's, so another site beside the list starts a new page.
            .id(site.id)
            .tabItem { Label("Media", systemImage: "photo.on.rectangle") }
            .tag(SiteTab.media)

            NavigationStack {
                sitePage {
                    SiteSettingsList(model: model, site: site)
                }
                .toolbar { backToSites }
                .changesToPublish(model: model, site: site, page: "settings", fixing: $postToFix)
            }
            .tabItem { Label("Settings", systemImage: "gearshape") }
            .tag(SiteTab.settings)
        }
        #if os(iOS)
            .toolbarBackground(Palette.page, for: .tabBar)
            .playerAccessory(model.player)
        #endif
        .task(id: site.id) {
            selection = .site(site.id, .overview)
            await loadCollections()
        }
    }

    /// The one back button once a collection is open: it slides the collections back beside the sites. An open post is
    /// a page of its own with the system's back.
    @ToolbarContentBuilder
    private var oneBack: some ToolbarContent {
        ToolbarItem(placement: .navigation) {
            Button {
                openCollection = nil
            } label: {
                Label("Collections", systemImage: "chevron.backward")
            }
        }
    }

    /// The open Duo once a file is open: the grid slides to the left, as the collections do, and the file is beside it
    /// (ADR 0178, 0238).
    private func mediaSplit(_ grid: SiteMediaGrid, _ file: AnyView) -> some View {
        paneSplit {
            ListPanel(isAtScreenEdge: true) {
                PanelTitle(title: "Media") { EmptyView() }
            } content: {
                grid
            }
        } detail: {
            file
        }
        #if os(iOS)
            .toolbarBackground(Palette.page, for: .navigationBar)
        #endif
        .transition(.move(edge: .trailing))
    }

    /// The open Duo once a collection is open: the collections slide to the left, on a panel as the sites are, and the
    /// open one's posts are beside them (ADR 0178).
    private func collectionsSplit(_ site: Site) -> some View {
        let open = openCollection
        return paneSplit {
            ListPanel(isAtScreenEdge: true) {
                PanelTitle(title: "Collections") { EmptyView() }
            } content: {
                List {
                    ForEach(model.pinnedFirst(collections, of: site.id), id: \.name) { c in
                        let isOpen = c.name == open
                        Button {
                            openPost = nil
                            openCollection = c.name
                        } label: {
                            HStack {
                                Self.collectionLabel(c)
                                Spacer(minLength: 8)
                                PinMark(pin: CollectionPin(c, site: site.id), model: model)
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        // The open row is a rounded highlight, as the open site's is (ADR 0137).
                        .listRowInsets(EdgeInsets(top: 10, leading: 18, bottom: 10, trailing: 18))
                        .panelRowBackground(isOpen ? Palette.accent.opacity(0.18) : Color.clear)
                        .accessibilityAddTraits(isOpen ? .isSelected : [])
                        .pinActions(CollectionPin(c, site: site.id), in: model)
                    }
                    filesSection(site) { row in
                        row
                            .listRowInsets(EdgeInsets(top: 10, leading: 18, bottom: 10, trailing: 18))
                            .panelRowBackground(.clear)
                    }
                }
                .listStyle(.plain)
                .scrollContentBackground(.hidden)
                // The list fills the panel; its rows, lines and highlight keep the same space from both sides.
                .contentMargins(.trailing, 10, for: .scrollContent)
            }
        } detail: {
            if let open, let c = collections.first(where: { $0.name == open }) {
                // A post opens as a page of its own over both panes; its back returns here.
                EntriesView(model: model, site: site, collection: c.name, title: Self.name(c), openPost: $openPost)
                    .id(c.name)
            } else {
                ContentUnavailableView(
                    "No collections", systemImage: "doc.text", description: Text("This site has no collections yet."))
            }
        }
    }

    /// A collection's row label in the iPad and phone lists: its icon (ADR 0203) and its name.
    private static func collectionLabel(_ c: OmasivKit.Collection) -> some View {
        Label {
            Text(name(c)).foregroundStyle(Palette.text)
        } icon: {
            Image(systemName: CollectionIcon.symbol(c.icon)).foregroundStyle(Palette.accent)
        }
    }

    private static func symbol(_ file: SiteFile) -> String { file.isData ? "list.bullet.rectangle" : "doc.richtext" }

    /// The site's single files, below its collections in the phone's and the Duo's lists. On the open Duo one opens over
    /// both panes, as a post does.
    @ViewBuilder
    private func filesSection<Row: View>(_ site: Site, @ViewBuilder row: @escaping (AnyView) -> Row) -> some View {
        if !files.isEmpty {
            Section("Files") {
                ForEach(files) { file in
                    let label = Label {
                        Text(file.title).foregroundStyle(Palette.text)
                    } icon: {
                        Image(systemName: Self.symbol(file)).foregroundStyle(Palette.accent)
                    }
                    if isSplit {
                        row(
                            AnyView(
                                Button {
                                    openFile = file
                                } label: {
                                    HStack {
                                        label
                                        Spacer(minLength: 8)
                                        Image(systemName: "chevron.right").font(.footnote.weight(.semibold))
                                            .foregroundStyle(Palette.muted)
                                    }
                                    .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)))
                    } else {
                        row(AnyView(NavigationLink { filePage(site, file) } label: { label }))
                    }
                }
            }
        }
    }

    private func filePage(_ site: Site, _ file: SiteFile) -> some View {
        SitePostView(model: model, siteID: site.id.uuidString, path: file.path, address: "", file: file)
            .id(file.name)
            .pageBackground()
    }

    private static func name(_ c: OmasivKit.Collection) -> String { c.label.isEmpty ? c.name : c.label }

    @ViewBuilder
    private func collectionsList(_ site: Site) -> some View {
        if collections.isEmpty, files.isEmpty {
            ContentUnavailableView(
                "No collections", systemImage: "doc.text",
                description: Text("This site has no collections yet."))
        } else {
            List {
                ForEach(model.pinnedFirst(collections, of: site.id), id: \.name) { c in
                    Group {
                        if isSplit {
                            // Beside the sites, a collection slides the collections to the left.
                            Button {
                                openPost = nil
                                openCollection = c.name
                            } label: {
                                HStack {
                                    Self.collectionLabel(c)
                                    Spacer(minLength: 8)
                                    PinMark(pin: CollectionPin(c, site: site.id), model: model)
                                    Image(systemName: "chevron.right").font(.footnote.weight(.semibold))
                                        .foregroundStyle(Palette.muted)
                                }
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                        } else {
                            NavigationLink {
                                EntriesView(model: model, site: site, collection: c.name, title: Self.name(c))
                            } label: {
                                HStack {
                                    Self.collectionLabel(c)
                                    Spacer(minLength: 8)
                                    PinMark(pin: CollectionPin(c, site: site.id), model: model)
                                }
                            }
                        }
                    }
                    .listRowInsets(PaneRow.insets())
                    .listRowBackground(Color.clear)
                    .pinActions(CollectionPin(c, site: site.id), in: model)
                }
                filesSection(site) { row in
                    row.listRowInsets(PaneRow.insets()).listRowBackground(Color.clear)
                }
            }
            .listStyle(.plain)
            .scrollContentBackground(.hidden)
            .pageBackground()
        }
    }

    /// The sheets for adding a site and signing in. Both the Mac and the iPhone present them.
    private func withSheets<V: View>(_ content: V) -> some View {
        content
            .sheet(isPresented: $adding) {
                AddSiteView(model: model, onAdded: { adding = false }, isSheet: true)
            }
            .sheet(item: $clashing) { site in
                DraftVersionsSheet(model: model, site: site, draft: nil, found: model.siteSyncs[site.id]?.clashes ?? [])
            }
            .settingsFormSheet(model: model, form: $syncForm)
            .alert("New post in which collection?", isPresented: $asksCollection) {
                if let site = selectedSiteID {
                    ForEach(collections, id: \.name) { c in Button(Self.name(c)) { startPost(on: site, in: c) } }
                }
                Button("Cancel", role: .cancel) {}
            }
            .alert(
                "The site didn't sync", isPresented: Binding(get: { syncProblem != nil }, set: { if !$0 { syncProblem = nil } })
            ) {
                Button("OK", role: .cancel) {}
            } message: {
                Text(syncProblem ?? "")
            }
            .confirmationDialog(
                LeaveGuardText.title,
                isPresented: Binding(get: { leavingTo != nil }, set: { if !$0 { leavingTo = nil } }),
                titleVisibility: .visible
            ) {
                Button("Discard", role: .destructive) {
                    model.unsavedEdits = false
                    if let to = leavingTo { show(to) }
                    leavingTo = nil
                }
                Button("Keep Editing", role: .cancel) {
                    leavingTo = nil
                    menus?.request = nil
                    opening = nil
                    openingPin = nil
                    model.myPostToOpen = nil
                    readerToOpen = nil
                    model.reader.postToOpen = nil
                    model.startsWriting = false
                    model.deploysToOpen = nil
                }
            } message: {
                Text(LeaveGuardText.message)
            }
    }

    /// Reads the selected site's collections for its sidebar sections. Nothing is read when no site is selected.
    /// Loads the open site's collections. The open collection and post are closed only when another site opens: the
    /// load also runs when the site's tabs appear again, as they can when a post first opens, and that must not take
    /// the person back to the list.
    private func loadCollections() async {
        if selectedSite?.id != collectionsSiteID {
            openCollection = nil
            openPost = nil
            openPin = nil
            healthPost = nil
            mediaFile = nil
            postToFix = nil
            openFile = nil
            files = []
            collectionsSiteID = selectedSite?.id
        }
        guard let site = selectedSite else {
            collections = []
            return
        }
        do {
            let found = try await model.client.collections(site)
            // Another site was opened while this one was read.
            guard collectionsSiteID == site.id else { return }
            collections = found
            model.updatePins(of: site.id, with: found)
        } catch {
            guard collectionsSiteID == site.id else { return }
            collections = []
        }
        openWaiting(on: site.id)
        // After the collections: finding them may fetch the site's data files.
        let found = try? await model.client.siteFiles(site)
        if let found, collectionsSiteID == site.id { files = found }
    }

    @ViewBuilder
    private var detail: some View {
        switch selection ?? .sites {
        case .sites:
            NavigationStack {
                SiteListView(
                    model: model, onAdd: { adding = true },
                    onOpen: { id in selection = .site(id, .overview) }, search: search,
                    onOpenPin: { selection = .site($0.siteID, .collection($0.collection)) })
            }
        case .activity:
            NavigationStack {
                ActivityView(
                    model: model, onOpen: { id in selection = .site(id, .overview) },
                    onSignIn: { go(to: .appSettings(.accounts)) })
            }
        case .library(let section):
            NavigationStack {
                LibraryView(model: model, section: $selection[library: section])
            }
            .onChange(of: section, initial: true) { _, new in librarySection = new }
        case .reader(let place):
            NavigationStack {
                if place == .myPosts {
                    MyPostsView(model: model, place: $selection[reader: place])
                } else {
                    ReaderView(model: model, place: $selection[reader: place])
                }
            }
        case .appSettings(let route):
            NavigationStack {
                SettingsRouteView(model: model, route: route)
                    .navigationDestination(for: SettingsRoute.self) { SettingsRouteView(model: model, route: $0) }
            }
        case .site(let id, let section):
            if let site = model.sites.first(where: { $0.id == id }) {
                NavigationStack {
                    Group {
                        if case .file(let name) = section {
                            // Its own bar publishes it.
                            if let file = files.first(where: { $0.name == name }) { filePage(site, file) }
                        } else {
                            siteSection(site, section)
                                .changesToPublish(
                                    model: model, site: site, page: String(describing: section), fixing: $postToFix)
                        }
                    }
                        .toolbar {
                            // The split layout (the Mac and the iPad, ADR 0107) needs a way back to the list. The
                            // phone layout does not show this column.
                            ToolbarItem(placement: .navigation) {
                                Button {
                                    // Asks first when the page has unsaved edits, as the sidebar does (ADR 0213).
                                    guardedSelection.wrappedValue = .sites
                                } label: {
                                    Label("All sites", systemImage: "chevron.backward")
                                }
                                .help("Back to all sites")
                            }
                        }
                }
                // Rebuild the stack when the window crosses the split size, so a toolbar grouped at the small size
                // does not carry into the full-size window (ADR 0118).
                .id([isSplit ? 1 : 0, returns])
            }
        }
    }

    @ViewBuilder
    private func siteSection(_ site: Site, _ section: SiteSection) -> some View {
        switch section {
        case .overview:
            SiteOverviewView(model: model, site: site)
        case .collection(let name):
            EntriesView(
                model: model, site: site, collection: name,
                title: collections.first { $0.name == name }.map { $0.label.isEmpty ? $0.name : $0.label } ?? name)
        case .file:
            // Shown by `detail`, without the changes to publish.
            EmptyView()
        case .media:
            SiteMediaPage(model: model, site: site).id(site.id)
        case .health:
            HealthPage(model: model, site: site).id(site.id)
        case .deploys:
            DeployHistoryView(model: model, site: site)
        case .settings(let page):
            SiteSettingsPageView(model: model, site: site, page: page) { selection = .sites }
        }
    }

    /// All sites, Activity and the Library: the pages that belong to the app rather than to a site or to the settings.
    private var showsSettingsFoot: Bool {
        !isSettingsOpen && selectedSite == nil
    }

    private var isSettingsOpen: Bool {
        if case .appSettings = selection { return true }
        return false
    }

    /// The sidebar with Settings open (ADR 0114): the account, then the settings' groups. The selected group's page shows
    /// in the detail column. "All sites" goes back to the list.
    @ViewBuilder
    private var settingsNav: some View {
        Section {
            Label("All sites", systemImage: "chevron.backward")
                .sidebarTag(Destination.sites, selected: selection)
        }
        Section {
            HStack(spacing: 10) {
                SiteBadge(name: accountName, size: 32)
                VStack(alignment: .leading, spacing: 2) {
                    Text(accountName)
                        .font(.headline)
                    Text(
                        "\(model.accounts.count) \(model.accounts.count == 1 ? "account" : "accounts") · \(model.sites.count) \(model.sites.count == 1 ? "site" : "sites")"
                    )
                    .font(.caption)
                    .foregroundStyle(Palette.muted)
                }
            }
        }
        ForEach(SettingsMenu.groups) { group in
            Section(group.title) {
                ForEach(group.items) { item in
                    Label(item.title, systemImage: item.symbol)
                        .sidebarTag(Destination.appSettings(item.route), selected: selection)
                }
            }
        }
    }

    /// The sidebar with a site's settings open (ADR 0192): back to the site, the site, then its settings pages.
    @ViewBuilder
    private func siteSettingsNav(_ site: Site) -> some View {
        Section {
            Label(site.name, systemImage: "chevron.backward")
                .sidebarTag(Destination.site(site.id, .overview), selected: selection)
        }
        Section("Settings") {
            ForEach(SiteSettingsPage.allCases) { page in
                Label(page.title, systemImage: page.symbol)
                    .sidebarTag(Destination.site(site.id, .settings(page)), selected: selection)
            }
        }
    }

    /// The name of the account most sites use, as the settings' header shows it.
    private var accountName: String {
        GitAccounts.defaultAccount(model.accounts, sites: model.sites)?.username ?? "Settings"
    }
}

/// The current site as one card at the top of the sidebar. Clicking it opens a list of the sites to switch to.
struct SiteCard: View {
    let site: Site
    let sites: [Site]
    let onSelect: (UUID) -> Void

    var body: some View {
        Menu {
            ForEach(sites) { other in
                Button {
                    onSelect(other.id)
                } label: {
                    if other.id == site.id {
                        Label(other.name, systemImage: "checkmark")
                    } else {
                        Text(other.name)
                    }
                }
            }
        } label: {
            HStack(spacing: 10) {
                SiteBadge(name: site.name, size: 36, siteID: site.id)
                VStack(alignment: .leading, spacing: 2) {
                    Text(site.name)
                        .font(.headline)
                        .lineLimit(1)
                    Text(site.host.isEmpty ? site.url : site.host)
                        .font(.caption)
                        .foregroundStyle(.secondary)
                        .lineLimit(1)
                }
                Spacer(minLength: 0)
                Image(systemName: "chevron.up.chevron.down")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            .padding(10)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color.primary.opacity(0.06), in: RoundedRectangle(cornerRadius: 10))
            .contentShape(RoundedRectangle(cornerRadius: 10))
        }
        .buttonStyle(.plain)
    }
}

/// The app's tabs on the phone and the Duo.
enum AppTab: String {
    case sites, activity, library, reader, settings
}

/// An open site's tabs on the phone and the Duo.
enum SiteTab {
    case overview, collections, media, settings
}

/// The page that shows, for a page's binding to it. A binding made from closures is a new one each time. A page with one is
/// drawn again whenever its stack is, and a page pushed over it draws the stack again, without end.
extension Optional where Wrapped == SitesHome.Destination {
    fileprivate subscript(library shown: LibrarySection) -> LibrarySection {
        get { shown }
        set { self = .library(newValue) }
    }

    fileprivate subscript(reader shown: ReaderPlace) -> ReaderPlace {
        get { shown }
        set { self = .reader(newValue) }
    }
}
