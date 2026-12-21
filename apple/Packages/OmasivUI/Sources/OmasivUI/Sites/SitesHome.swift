import OmasivKit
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
        case health
        case deploys
        case settings
    }

    let model: AppModel

    @State private var selection: Destination? = .sites
    /// The site open on the iPhone. While one is open the tab bar shows that site's tabs instead of the app's.
    @State private var openSiteID: UUID?
    @State private var adding = false
    /// Whose posts the Reader's tab shows. The split view has it in its selection.
    @State private var readerPlace = ReaderPlace.everything
    /// The Library's list that was open last: the sidebar's Library row and the phone's tab open it (ADR 0168).
    @SceneStorage("library.section") private var librarySection = LibrarySection.links
    /// The site's collections, for its sidebar sections.
    @State private var collections: [OmasivKit.Collection] = []
    /// The target the root view resolved, and whether the screen is wider than it is tall (ADR 0105).
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.creaseX) private var creaseX
    /// The app's tab that is open, kept when the Duo folds or opens and the tabs are drawn again.
    @SceneStorage("app.tab") private var appTab = AppTab.sites
    @State private var isLandscape = false
    @State private var openPane = OpenPane()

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
                if layoutTarget == .iPad {
                    splitBody
                } else {
                    phoneBody
                }
            #else
                splitBody
            #endif
        }
        .onChange(of: model.sites.map(\.id)) { _, ids in closeRemovedSite(listed: ids) }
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
            NavigationSplitView {
                VStack(spacing: 0) {
                    List(selection: $selection) {
                        if isSettingsOpen {
                            settingsNav
                        } else if let site = selectedSite {
                            Section {
                                SiteCard(
                                    site: site, sites: model.sites,
                                    onSelect: { id in selection = .site(id, .overview) })
                            }
                            Section {
                                Label("Overview", systemImage: "square.grid.2x2")
                                    .tag(Destination.site(site.id, .overview))
                                ForEach(collections, id: \.name) { c in
                                    Label(c.label.isEmpty ? c.name : c.label, systemImage: "doc.text")
                                        .tag(Destination.site(site.id, .collection(c.name)))
                                }
                            } header: {
                                Text(site.name)
                            }
                            Section("Site") {
                                Label("Health", systemImage: "waveform.path.ecg")
                                    .tag(Destination.site(site.id, .health))
                                Label("Deploys", systemImage: "arrow.triangle.2.circlepath")
                                    .tag(Destination.site(site.id, .deploys))
                                Label("Settings", systemImage: "gearshape")
                                    .tag(Destination.site(site.id, .settings))
                            }
                        } else {
                            Section {
                                Label("All sites", systemImage: "square.stack")
                                    .tag(Destination.sites)
                                Label("Activity", systemImage: "clock.arrow.circlepath")
                                    .tag(Destination.activity)
                                // Its lists are below while it is open; this opens the one that was open last.
                                Button {
                                    selection = .library(librarySection)
                                } label: {
                                    Label("Library", systemImage: "books.vertical")
                                        .frame(maxWidth: .infinity, alignment: .leading)
                                        .contentShape(Rectangle())
                                }
                                .buttonStyle(.plain)
                                Label("Reader", systemImage: "newspaper")
                                    .badge(model.reader.unread(.everything))
                                    .tag(Destination.reader(.everything))
                            }
                            if case .reader? = selection {
                                ReaderSidebar(reader: model.reader) { Destination.reader($0) }
                            } else if case .library? = selection {
                                Section("Library") {
                                    ForEach(LibrarySection.allCases) { section in
                                        Label(section.title, systemImage: section.symbol)
                                            .tag(Destination.library(section))
                                    }
                                }
                            } else {
                                Section("Sites") {
                                    ForEach(model.sites) { site in
                                        Label {
                                            Text(site.name)
                                        } icon: {
                                            SiteBadge(name: site.name, size: 20)
                                        }
                                        .tag(Destination.site(site.id, .overview))
                                    }
                                }
                            }
                        }
                    }
                    .navigationTitle("Omasiv")
                    .task(id: selectedSiteID) { await loadCollections() }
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
                .navigationSplitViewColumnWidth(
                    min: Self.sidebarMinimum,
                    ideal: Self.sidebarWidths(window: windowWidth).ideal,
                    max: Self.sidebarWidths(window: windowWidth).max)
            } detail: {
                detail
                    .environment(openPane)
                    .playerPill(model.player, lead: hasList ? openPane.lead : 0)
                    .environment(\.inSplitColumn, true)
                    .background(Palette.page.ignoresSafeArea())
            }
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.size.width) { windowWidth = proxy.size.width }
                }
            }
            .fullPlayer(model.player)
        )
    }

    /// The iPhone's bottom tabs are contextual. With no site open they are the app's: Sites, Activity, Library, Reader and
    /// Settings.
    /// Opening a site replaces them with that site's: Overview, Collections and Settings.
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
    /// with a line between them. The list has its own buttons, and the open site's are in the bar
    /// (ADR 0137). Each side is clipped, so a wide row cannot push the other across the hinge.
    private func wideSplit<Detail: View>(@ViewBuilder _ detail: () -> Detail) -> some View {
        AdaptiveScreen(shape: siteListShape, gap: 0) {
            SiteListView(
                model: model, onAdd: { adding = true }, onOpen: { openSiteID = $0 },
                panel: SiteListView.Panel(openID: openSiteID) { openSiteID = nil })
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
        .background(Palette.page.ignoresSafeArea())
        .barBesidePanel()
    }

    /// Closes the open site, which brings back the app's tabs. In the landscape split the list's panel has this button, and
    /// closing leaves the sites list with its placeholder, so the other destinations stay reachable.
    @ToolbarContentBuilder
    private var backToSites: some ToolbarContent {
        if !isSplit {
            ToolbarItem(placement: .navigation) {
                Button {
                    openSiteID = nil
                } label: {
                    Label("Sites", systemImage: "chevron.backward")
                }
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
                    SiteListView(model: model, onAdd: { adding = true }, onOpen: { openSiteID = $0 })
                }
            }
            #if os(iOS)
                .toolbarBackground(Palette.page, for: .navigationBar)
            #endif
            .tabItem { Label("Sites", systemImage: "square.stack") }
            .tag(AppTab.sites)

            NavigationStack {
                ActivityView(model: model, onOpen: { openSiteID = $0 })
            }
            .tabItem { Label("Activity", systemImage: "clock.arrow.circlepath") }
            .tag(AppTab.activity)

            PhoneLibrary(model: model, section: $librarySection)
            #if os(iOS)
                .toolbarBackground(Palette.page, for: .navigationBar)
            #endif
            .tabItem { Label("Library", systemImage: "books.vertical") }
            .tag(AppTab.library)

            PhoneReader(model: model, place: $readerPlace)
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
        TabView {
            NavigationStack {
                sitePage {
                    SiteOverviewView(model: model, site: site)
                }
                .toolbar { backToSites }
            }
            .id(isSplit)
            .tabItem { Label("Overview", systemImage: "square.grid.2x2") }

            NavigationStack {
                sitePage {
                    collectionsList(site)
                        .pageTitle("Collections")
                }
                .toolbar { backToSites }
            }
            .tabItem { Label("Collections", systemImage: "doc.text") }

            NavigationStack {
                sitePage {
                    SiteSettingsView(model: model, site: site)
                }
                .toolbar { backToSites }
            }
            .tabItem { Label("Settings", systemImage: "gearshape") }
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

    @ViewBuilder
    private func collectionsList(_ site: Site) -> some View {
        if collections.isEmpty {
            ContentUnavailableView(
                "No collections", systemImage: "doc.text",
                description: Text("This site has no collections yet."))
        } else {
            List(collections, id: \.name) { c in
                NavigationLink {
                    EntriesView(
                        model: model, site: site, collection: c.name,
                        title: c.label.isEmpty ? c.name : c.label)
                } label: {
                    Text(c.label.isEmpty ? c.name : c.label)
                }
            }
        }
    }

    /// The sheets for adding a site and signing in. Both the Mac and the iPhone present them.
    private func withSheets<V: View>(_ content: V) -> some View {
        content
            .sheet(isPresented: $adding) {
                AddSiteView(model: model, onAdded: { adding = false }, isSheet: true)
            }

    }

    /// Reads the selected site's collections for its sidebar sections. Nothing is read when no site is selected.
    private func loadCollections() async {
        guard let site = selectedSite else {
            collections = []
            return
        }
        collections = (try? await model.client.collections(site)) ?? []
    }

    @ViewBuilder
    private var detail: some View {
        switch selection ?? .sites {
        case .sites:
            NavigationStack {
                SiteListView(
                    model: model, onAdd: { adding = true },
                    onOpen: { id in selection = .site(id, .overview) })
            }
        case .activity:
            NavigationStack {
                ActivityView(model: model, onOpen: { id in selection = .site(id, .overview) })
            }
        case .library(let section):
            NavigationStack {
                LibraryView(model: model, section: Binding(get: { section }, set: { selection = .library($0) }))
            }
            .onChange(of: section, initial: true) { _, new in librarySection = new }
        case .reader(let place):
            NavigationStack {
                ReaderView(model: model, place: Binding(get: { place }, set: { selection = .reader($0) }))
            }
        case .appSettings(let route):
            NavigationStack {
                SettingsRouteView(model: model, route: route)
                    .navigationDestination(for: SettingsRoute.self) { SettingsRouteView(model: model, route: $0) }
            }
        case .site(let id, let section):
            if let site = model.sites.first(where: { $0.id == id }) {
                NavigationStack {
                    siteSection(site, section)
                        .toolbar {
                            // The split layout (the Mac and the iPad, ADR 0107) needs a way back to the list. The
                            // phone layout does not show this column.
                            ToolbarItem(placement: .navigation) {
                                Button {
                                    selection = .sites
                                } label: {
                                    Label("All sites", systemImage: "chevron.backward")
                                }
                                .help("Back to all sites")
                            }
                        }
                }
                // Rebuild the stack when the window crosses the split size, so a toolbar grouped at the small size
                // does not carry into the full-size window (ADR 0118).
                .id(isSplit)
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
        case .health:
            HealthView(model: model, site: site)
        case .deploys:
            DeploysView(model: model, site: site)
        case .settings:
            SiteSettingsView(model: model, site: site)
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
                .tag(Destination.sites)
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
                        .tag(Destination.appSettings(item.route))
                }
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
                SiteBadge(name: site.name, size: 36)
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
