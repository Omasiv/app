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
        case site(UUID, SiteSection)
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
    @State private var signingIn: SignInHost?
    @State private var tokenSignIn = false
    /// The site's collections, for its sidebar sections.
    @State private var collections: [OmasivKit.Collection] = []
    /// The target the root view resolved, and whether the screen is wider than it is tall (ADR 0105).
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var isLandscape = false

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

    private var selectedSiteID: UUID? {
        if case .site(let id, _)? = selection { return id }
        return nil
    }

    private var selectedSite: Site? {
        selectedSiteID.flatMap { id in model.sites.first { $0.id == id } }
    }

    /// The iPad's sidebar layout (ADR 0107) is the regular-width iPad target (ADR 0108). Everything else keeps the tabs.
    public var body: some View {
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

    /// The Mac: a sidebar beside the content.
    private var splitBody: some View {
        withSheets(
            NavigationSplitView {
                List(selection: $selection) {
                    if let site = selectedSite {
                        Section {
                            SiteCard(site: site, sites: model.sites,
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
                        }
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
                .navigationTitle("Omasiv")
                .task(id: selectedSiteID) { await loadCollections() }
                .safeAreaInset(edge: .bottom) {
                    accountMenu
                        .padding()
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
                .navigationSplitViewColumnWidth(
                    min: Self.sidebarMinimum,
                    ideal: Self.sidebarWidths(window: windowWidth).ideal,
                    max: Self.sidebarWidths(window: windowWidth).max)
            } detail: {
                detail
                    .environment(\.inSplitColumn, true)
            }
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.size.width) { windowWidth = proxy.size.width }
                }
            }
        )
    }

    /// The iPhone's bottom tabs are contextual. With no site open they are the app's: Sites, Activity and Account.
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
    /// with a gap centred on the crease. Each side is clipped, so a wide row cannot push the other across the hinge.
    private func wideSplit<Detail: View>(@ViewBuilder _ detail: () -> Detail) -> some View {
        AdaptiveScreen(shape: siteListShape) {
            SiteListView(model: model, onAdd: { adding = true }, onOpen: { openSiteID = $0 })
                .clipped()
        } secondary: {
            detail().clipped()
        }
        .background(Palette.page.ignoresSafeArea())
    }

    /// Closes the open site, which brings back the app's tabs. In the landscape split it leaves the sites list with its
    /// placeholder, so the other destinations stay reachable.
    private var backToSites: some ToolbarContent {
        ToolbarItem(placement: .navigation) {
            Button { openSiteID = nil } label: {
                Label("Sites", systemImage: "chevron.backward")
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
        TabView {
            NavigationStack {
                if isSplit {
                    wideSplit {
                        ContentUnavailableView("Choose a site", systemImage: "square.stack",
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

            NavigationStack {
                ActivityView(model: model)
            }
            .tabItem { Label("Activity", systemImage: "clock.arrow.circlepath") }

            NavigationStack {
                phoneAccount
            }
            .tabItem { Label("Account", systemImage: "person.crop.circle") }
        }
        #if os(iOS)
        .toolbarBackground(Palette.page, for: .tabBar)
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
            .tabItem { Label("Overview", systemImage: "square.grid.2x2") }

            NavigationStack {
                sitePage {
                    collectionsList(site)
                        .navigationTitle("Collections")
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
        #endif
        .task(id: site.id) {
            selection = .site(site.id, .overview)
            await loadCollections()
        }
    }

    @ViewBuilder
    private func collectionsList(_ site: Site) -> some View {
        if collections.isEmpty {
            ContentUnavailableView("No collections", systemImage: "doc.text",
                                   description: Text("This site has no collections yet."))
        } else {
            List(collections, id: \.name) { c in
                NavigationLink {
                    EntriesView(model: model, site: site, collection: c.name,
                                title: c.label.isEmpty ? c.name : c.label)
                } label: {
                    Text(c.label.isEmpty ? c.name : c.label)
                }
            }
        }
    }

    private var phoneAccount: some View {
        List {
            if let name = model.accounts.first?.username {
                Section {
                    Label(name, systemImage: "person.crop.circle")
                }
            }
            Section {
                ForEach(SignInHost.allCases, id: \.self) { host in
                    Button("Sign in with \(host.label)") { signingIn = host }
                }
                Button("Use an access token") { tokenSignIn = true }
            } header: {
                Text("Sign in")
            }
        }
    }

    /// The sheets for adding a site and signing in. Both the Mac and the iPhone present them.
    private func withSheets<V: View>(_ content: V) -> some View {
        content
        .sheet(isPresented: $adding) {
            NavigationStack {
                AddSiteView(model: model, onAdded: { adding = false }, onCancel: { adding = false })
            }
        }
        .sheet(item: $signingIn) { host in
            NavigationStack {
                DeviceSignInView(model: model, host: host, onSignedIn: { signingIn = nil }, onCancel: { signingIn = nil })
                    .navigationTitle("Sign In")
            }
        }
        .sheet(isPresented: $tokenSignIn) {
            NavigationStack {
                TokenSignInView(model: model, onCancel: { tokenSignIn = false }) { _ in tokenSignIn = false }
                    .navigationTitle("Access token")
            }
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
                SiteListView(model: model, onAdd: { adding = true },
                             onOpen: { id in selection = .site(id, .overview) })
            }
        case .activity:
            NavigationStack {
                ActivityView(model: model)
            }
        case .site(let id, let section):
            if let site = model.sites.first(where: { $0.id == id }) {
                NavigationStack {
                    siteSection(site, section)
                        .toolbar {
                            // The split layout (the Mac and the iPad, ADR 0107) needs a way back to the list. The
                            // phone layout does not show this column.
                            ToolbarItem(placement: .navigation) {
                                Button { selection = .sites } label: {
                                    Label("All sites", systemImage: "chevron.backward")
                                }
                                .help("Back to all sites")
                            }
                        }
                }
            }
        }
    }

    @ViewBuilder
    private func siteSection(_ site: Site, _ section: SiteSection) -> some View {
        switch section {
        case .overview:
            SiteOverviewView(model: model, site: site)
        case .collection(let name):
            EntriesView(model: model, site: site, collection: name,
                        title: collections.first { $0.name == name }.map { $0.label.isEmpty ? $0.name : $0.label } ?? name)
        case .health:
            HealthView(model: model, site: site)
        case .deploys:
            DeploysView(model: model, site: site)
        case .settings:
            SiteSettingsView(model: model, site: site)
        }
    }

    private var accountMenu: some View {
        let name = model.accounts.first?.username ?? "Accounts"
        return Menu {
            ForEach(SignInHost.allCases, id: \.self) { host in
                Button("Sign in with \(host.label)") { signingIn = host }
            }
            Button("Use an access token") { tokenSignIn = true }
            Divider()
            // This device's own setting (ADR 0110). Turning it off stops changes moving; it does not remove iCloud's copy.
            Toggle("Sync sites and sign-ins with iCloud", isOn: Binding(
                get: { model.iCloudSync },
                set: { on in Task { try? await model.setICloudSync(on) } }
            ))
        } label: {
            HStack(spacing: 8) {
                SiteBadge(name: name, size: 24)
                Text(name)
            }
        }
        .menuStyle(.borderlessButton)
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
