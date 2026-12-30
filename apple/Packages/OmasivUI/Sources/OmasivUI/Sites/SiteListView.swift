import OmasivKit
import OmasivSync
import SwiftUI

/// The sites on this device, as the detail column of the sites home. Sites are grouped by attention (ADR 0102), and
/// opening one shows its details.
public struct SiteListView: View {
    let model: AppModel
    let onAdd: () -> Void
    /// Opens a site: the sidebar selects its overview.
    let onOpen: (UUID) -> Void
    /// Opens a pinned collection.
    let onOpenPin: ((CollectionPin) -> Void)?

    /// The list beside an open site, on a panel. Its buttons are in the rail, as the Library's are (ADR 0176).
    struct Panel {
        let openID: UUID?
    }

    private let panel: Panel?
    @Bindable private var search: SitesSearch
    @FocusState private var isSearching: Bool

    /// The list's measured width. Below `compactWidth` the table gives way to rows with the counts on a line of their own.
    @State private var compact = false
    @State private var isRefreshing = false
    /// The site whose versions are being chosen.
    @State private var choosing: Site?
    /// A check for a moment after a sync, as the Library's and the Reader's sync shows (ADR 0169).
    @State private var showsDone = false
    /// The site waiting for the user to confirm its removal (ADR 0119).
    @State private var removing: Site?
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL

    init(
        model: AppModel, onAdd: @escaping () -> Void, onOpen: @escaping (UUID) -> Void, search: SitesSearch,
        panel: Panel? = nil, onOpenPin: ((CollectionPin) -> Void)? = nil
    ) {
        self.onOpenPin = onOpenPin
        self.search = search
        self.model = model
        self.onAdd = onAdd
        self.onOpen = onOpen
        self.panel = panel
    }

    /// The table needs about 440pt with the list's insets: the counts (200pt), the badge, and room for the title.
    static let compactWidth: CGFloat = 440

    static func isCompact(width: CGFloat) -> Bool {
        width < compactWidth
    }

    /// The Mac and the iPad group the sites in a grouped page, the way System Settings does (ADR 0116). The phone and the
    /// Duo keep their list until their turn.
    private var isGrouped: Bool {
        layoutTarget == .mac || layoutTarget == .iPad
    }

    public var body: some View {
        let groups = SiteGroups.make(sites: model.sites, health: model.health, deploy: model.deploy)
        Group {
            if let panel {
                ListPanel(isAtScreenEdge: true, isSearching: isSearching) {
                    PanelTitle(title: "Sites") { EmptyView() }
                    PanelSearchField(prompt: Self.prompt, text: $search.words, isFocused: $isSearching)
                    signInNote
                } content: {
                    List {
                        if search.isOn { results } else { content(groups) }
                    }
                    .listStyle(.plain)
                    .scrollContentBackground(.hidden)
                    .overlay { nothingFound }
                }
            } else {
                page(groups)
                    .overlay { nothingFound }
                    .searchable(text: $search.words, isPresented: $search.isPresented, prompt: Self.prompt)
            }
        }
        // Also when the page comes back from a post it found, which may have changed.
        .task(id: search.words) { await search.run(over: model.sites, client: model.client) }

        .navigationTitle("Sites")
        .alert(
            "Delete \(removing?.name ?? "this site")?",
            isPresented: Binding(
                get: { removing != nil }, set: { if !$0 { removing = nil } }
            ), presenting: removing
        ) { site in
            Button("Delete Everything", role: .destructive) { Task { await model.removeSite(site) } }
            Button("Cancel", role: .cancel) {}
        } message: { site in
            Text(
                "This deletes \(site.name)'s folder on this device, including any commits and drafts that were not published, and removes the site from your other devices that sync. This can't be undone."
                    + OutboxText.removal(model.outbox.jobs, of: site.id)
            )
        }
        .toolbar {
            // With a site open, the open Duo's rail has that site's own sync and +. Pulling the list down still syncs.
            PageBar(showsStatus: panel?.openID == nil, hasMore: false) {
                if panel == nil {
                    ToolbarItem(placement: .primaryAction) {
                        Button {
                            onAdd()
                        } label: {
                            Label("Add site", systemImage: "plus")
                                .labelStyle(.titleAndIcon)
                                .padding(.horizontal, 8)
                                .onFill()
                        }
                        .prominentActionStyle()
                    }
                }
            } status: {
                syncButton
            } tools: {
                if panel != nil, panel?.openID == nil {
                    // In the open Duo's rail, as the Library's add is.
                    ToolbarItem(placement: .primaryAction) {
                        Button(action: onAdd) { Label("Add site", systemImage: "plus") }
                    }
                }
            } more: {
                EmptyView()
            }
        }
        .offers(.page, isRefreshing ? [:] : [.refresh: { Task { await refresh() } }])
        .syncBubble(isWorking: isWorking, working: isRefreshing ? "Refreshing…" : "Syncing…") { [model] in
            model.problem == nil ? model.sitesSync.ending : "Couldn't sync"
        }
        // The sync is a task of its own: leaving the page ends the pull, not the sync.
        .refreshable { [model] in await Task { await model.syncSites() }.value }
        .onChange(of: isWorking) { was, now in
            if was, !now, model.problem == nil, model.sitesSync.isClean { showsDone = true }
        }
        .sheet(item: $choosing) { site in
            DraftVersionsSheet(model: model, site: site, draft: nil, found: model.siteSyncs[site.id]?.clashes ?? []) { _ in
                Task { await model.refreshHealth() }
            }
        }
        .task(id: model.sites.map(\.id)) { await model.readSitesWaiting() }
        .task(id: showsDone) {
            guard showsDone else { return }
            try? await Task.sleep(for: .seconds(1.5))
            showsDone = false
        }
        .task { await model.refreshHealth() }
        .readsDeploys(of: model.sites, in: model)
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size.width) {
                    // A panel takes up some of the width, so the table never fits on one.
                    compact = panel != nil || Self.isCompact(width: proxy.size.width)
                }
            }
        }
    }

    private static let prompt = "Search all sites"

    private var results: some View {
        SitesSearchResults(
            search: search, model: model, isOnPanel: panel != nil, isGrouped: panel == nil && isGrouped, onOpenSite: onOpen
        ) { model.postToOpen = $0 }
    }

    @ViewBuilder
    private var nothingFound: some View {
        if search.isOn, search.isEmpty(over: model.sites) {
            ContentUnavailableView.search(text: search.words.trimmed)
        }
    }

    /// Syncs every site. It is always there, as the Library's is (ADR 0239).
    private var syncButton: some View {
        let sync = model.sitesSync
        return SyncMenu(
            glance: sync.glance(isWorking: isWorking, justSynced: showsDone), lastSync: lastSync,
            problem: model.problem ?? sync.problem,
            onChoose: { choosing = model.sites.first { !(model.siteSyncs[$0.id]?.clashes ?? []).isEmpty } },
            onSync: { Task { await model.syncSites() } })
    }

    private var lastSync: String {
        guard let last = model.activity.filter({ $0.action == .sync && $0.ok }).map(\.at).max() else {
            return "Not synced yet"
        }
        return "Last synced " + last.formatted(.relative(presentation: .named))
    }

    private var isWorking: Bool { isRefreshing || model.isSyncingSites || model.isSyncing }

    /// Reads the counts and the deploys again and sends nothing, for the menu's Refresh.
    private func refresh() async {
        guard !isRefreshing else { return }
        isRefreshing = true
        defer { isRefreshing = false }
        await model.refreshHealth(includeDeploy: true)
    }

    @ViewBuilder
    private var signInNote: some View {
        if let note = model.signInNote {
            VStack(alignment: .leading, spacing: 8) {
                StatusNote(text: note, onDismiss: { model.dismissSignInNote() })
                Button("Try Again") { Task { await model.shareSignInsAgain() } }.pillStyle().controlSize(.small)
            }
        }
    }

    /// A newer direct download (ADR 0272). Only the Mac has one, and its list is the grouped cards.
    @ViewBuilder
    private var updateNote: some View {
        if let update = model.releases.update {
            VStack(alignment: .leading, spacing: 8) {
                StatusNote(text: "Omasiv \(update.version) is available.", onDismiss: { model.releases.dismissUpdate() })
                WrappingButtons {
                    Button("Download") { open(update.download) }
                    Button("Release Notes") { open(update.page) }
                }
                .pillStyle()
                .controlSize(.small)
            }
        }
    }

    private func open(_ address: String) {
        if let url = URL(string: address) { openURL(url) }
    }

    /// The list as a page of its own. The note is in what scrolls: above it, the list would not reach the bar, and the bar
    /// would lose the page's colour (ADR 0270).
    private func page(_ groups: [SiteGroups.Group]) -> some View {
        Group {
            if isGrouped, search.isOn {
                Form { results }.settingsForm()
            } else if isGrouped {
                ScrollView { groupedCards(groups) }
                    .background(Palette.page.ignoresSafeArea())
            } else {
                List {
                    if search.isOn {
                        results
                    } else {
                        signInNote.listRowBackground(Color.clear).listRowSeparator(.hidden)
                        content(groups)
                    }
                }
                .listStyle(.inset)
                .scrollContentBackground(.hidden)
                .background(Palette.page.ignoresSafeArea())
            }
        }
    }

    /// The grouped cards on the Mac and iPad. They use the site overview's measure, a 900 pt column with 24 pt of padding,
    /// so the two screens' edges line up. A `Form` caps its own width, so the cards are drawn here (ADR 0116).
    private func groupedCards(_ groups: [SiteGroups.Group]) -> some View {
        VStack(alignment: .leading, spacing: 20) {
            signInNote
            updateNote
            ColumnTitles()
                .padding(.horizontal, 18)
                .padding(.vertical, 12)
                .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
            ForEach(groups) { group in
                VStack(alignment: .leading, spacing: 6) {
                    Text(group.title)
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .padding(.horizontal, 18)
                    VStack(spacing: 0) {
                        ForEach(Array(group.sites.enumerated()), id: \.element.id) { index, site in
                            if index > 0 {
                                Divider().overlay(Palette.line)
                            }
                            Button {
                                onOpen(site.id)
                            } label: {
                                SiteRow(
                                    site: site, health: model.health[site.id], deploy: model.deploy[site.id],
                                    compact: compact
                                )
                                .padding(.horizontal, 18)
                                .padding(.vertical, 8)
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .contextMenu { siteMenu(site) }
                            if let onOpenPin {
                                PinnedPills(site: site, model: model, onOpen: onOpenPin)
                            }
                        }
                    }
                    .padding(.vertical, 6)
                    .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 12))
                }
            }
        }
        .padding(SitePageMetrics.margin(for: layoutTarget))
        .frame(maxWidth: 900, alignment: .leading)
        .frame(maxWidth: .infinity, alignment: SitePageMetrics.alignment(for: layoutTarget))
    }

    /// The actions a site offers from a right click or a long press. Swipe actions on the list repeat the two main ones.
    @ViewBuilder
    private func siteMenu(_ site: Site) -> some View {
        Button {
            onOpen(site.id)
        } label: {
            Label("Open", systemImage: "arrow.right.circle")
        }
        Button {
            Task { await model.fetchSite(site) }
        } label: {
            Label("Fetch", systemImage: "arrow.clockwise")
        }
        Divider()
        Button(role: .destructive) {
            removing = site
        } label: {
            Label("Remove from This Device", systemImage: "trash")
        }
    }

    /// The column titles once, then one section per attention group.
    @ViewBuilder
    private func content(_ groups: [SiteGroups.Group]) -> some View {
        if let onOpenPin, !model.pinnedCollections.isEmpty {
            Section("Pinned") {
                ForEach(model.pinnedCollections, id: \.pin) { pin, site in
                    Button {
                        onOpenPin(pin)
                    } label: {
                        PinnedRow(pin: pin, site: site).padding(.vertical, 4)
                    }
                    .buttonStyle(.plain)
                    .modifier(SiteRowPlace(isOnPanel: panel != nil, isOpen: false))
                    .pinActions(pin, in: model)
                }
            }
        }
        if !compact {
            Section {
                ColumnTitles()
            }
            .listRowBackground(Color.clear)
        }
        ForEach(groups) { group in
            Section {
                ForEach(group.sites) { site in
                    Button {
                        onOpen(site.id)
                    } label: {
                        SiteRow(
                            site: site, health: model.health[site.id], deploy: model.deploy[site.id], compact: compact)
                    }
                    .buttonStyle(.plain)
                    .modifier(SiteRowPlace(isOnPanel: panel != nil, isOpen: panel?.openID == site.id))
                    .contextMenu { siteMenu(site) }
                    .swipeActions(edge: .leading) {
                        Button {
                            onOpen(site.id)
                        } label: {
                            Label("Open", systemImage: "arrow.right.circle")
                        }
                        .tint(Palette.neutralFill)
                    }
                    .swipeActions(edge: .trailing) {
                        Button(role: .destructive) {
                            removing = site
                        } label: {
                            Label("Remove", systemImage: "trash")
                        }
                        // The app's tint reaches swipe actions, so the destructive role alone does not make this red.
                        .tint(Palette.dangerFill)
                        Button {
                            Task { await model.fetchSite(site) }
                        } label: {
                            Label("Fetch", systemImage: "arrow.clockwise")
                        }
                        .tint(Palette.accentFill)
                    }
                }
            } header: {
                Text(group.title)
            }
        }
    }
}

/// A row on the page, or on the panel with the highlight of the open site.
private struct SiteRowPlace: ViewModifier {
    let isOnPanel: Bool
    let isOpen: Bool

    func body(content: Content) -> some View {
        if isOnPanel {
            content
                .accessibilityAddTraits(isOpen ? .isSelected : [])
                .listRowInsets(EdgeInsets(top: 6, leading: 18, bottom: 6, trailing: 18))
                .panelRowBackground(isOpen ? Palette.accent.opacity(0.18) : Color.clear)
        } else {
            content.listRowBackground(Palette.page)
        }
    }
}

/// The column names above the counts. Its widths match the rows' so each number sits under its name.
struct ColumnTitles: View {
    @Environment(\.layoutTarget) private var layoutTarget

    var body: some View {
        HStack(spacing: 12) {
            Text("Site")
            Spacer()
            HStack(spacing: 0) {
                Text("Drafts").frame(width: Columns.drafts, alignment: .trailing)
                Text("Conflicts").frame(width: Columns.conflicts, alignment: .trailing)
                Text("Health").frame(width: Columns.health, alignment: .trailing)
            }
        }
        .font((layoutTarget == .iPad ? Font.subheadline : Font.caption).weight(.semibold))
        .foregroundStyle(Palette.muted)
    }
}

enum Columns {
    static let drafts: CGFloat = 60
    static let conflicts: CGFloat = 80
    static let health: CGFloat = 60
}

/// One site in the list: an initial badge, the name and the host, then its counts.
struct SiteRow: View {
    @Environment(\.layoutTarget) private var layoutTarget
    let site: Site
    let health: SiteHealth?
    let deploy: DeployHealth?
    /// In a narrow list the counts sit on a line under the host, labelled, instead of in columns to the right.
    var compact = false

    var body: some View {
        HStack(spacing: 12) {
            SiteBadge(name: site.name, siteID: site.id)
            VStack(alignment: .leading, spacing: 2) {
                labels
                if compact {
                    compactCounts
                }
            }
            Spacer()
            if !compact {
                counts
            }
        }
        .padding(.vertical, 4)
        .contentShape(Rectangle())
    }

    /// The name, the host and the last deploy.
    private var labels: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(site.name)
                .font(layoutTarget == .iPad ? .title3.weight(.medium) : .body.weight(.medium))
            Text(site.host.isEmpty ? site.url : site.host)
                .font(layoutTarget == .iPad ? .subheadline : .caption)
                .foregroundStyle(.secondary)
            if let deployLine {
                Text(deployLine.text)
                    .font(layoutTarget == .iPad ? .subheadline : .caption)
                    .foregroundStyle(deployLine.failed ? .red : .secondary)
                    .lineLimit(1)
            }
        }
    }

    /// The last deploy on the publish branch, as one line under the host. Nil for a site with no deploy host.
    private var deployLine: (text: String, failed: Bool)? {
        guard site.deployHost != nil else { return nil }
        switch deploy {
        case .status(let s) where s.known:
            switch s.status {
            case "failure": return ("Last deploy failed", true)
            case "success": return ("Last deploy succeeded", false)
            case "active": return ("Deploying", false)
            case "canceled": return ("Last deploy was canceled", false)
            default: return ("Last deploy: \(s.status)", false)
            }
        case .status:
            return ("No deploys of \(site.branch) yet", false)
        case .unavailable(let reason):
            return (reason, false)
        case nil:
            return ("Checking the last deploy…", false)
        }
    }

    /// The counts on one labelled line, for a list too narrow for the table.
    @ViewBuilder
    private var compactCounts: some View {
        if case .measured(let status)? = health {
            HStack(spacing: 10) {
                Text("\(status.drafts) drafts")
                Text("\(status.conflicts) conflicts")
                    .foregroundStyle(status.conflicts > 0 ? .red : .secondary)
                Text("\(status.issues) to fix")
                    .foregroundStyle(status.issues > 0 ? .orange : .secondary)
            }
            .font(.caption.monospacedDigit())
            .lineLimit(1)
            .minimumScaleFactor(0.8)
        } else {
            counts
        }
    }

    @ViewBuilder
    private var counts: some View {
        switch health {
        case .measured(let status):
            HStack(spacing: 0) {
                Text("\(status.drafts)")
                    .frame(width: Columns.drafts, alignment: .trailing)
                    .help("\(status.drafts) drafts waiting to be published")
                Text("\(status.conflicts)")
                    .foregroundStyle(status.conflicts > 0 ? .red : .secondary)
                    .frame(width: Columns.conflicts, alignment: .trailing)
                    .help(
                        "\(status.conflicts) drafts that conflict with the published site. Resolve them before publishing."
                    )
                Text("\(status.issues)")
                    .foregroundStyle(status.issues > 0 ? .orange : .secondary)
                    .frame(width: Columns.health, alignment: .trailing)
                    .help(
                        "\(status.issues) health checks found something to fix: SEO, validation, missing files, images, broken links or old drafts."
                    )
            }
            .font((layoutTarget == .iPad ? Font.body : Font.callout).monospacedDigit())
        case .unavailable(let reason):
            Text(reason)
                .font(.caption)
                .foregroundStyle(.secondary)
                .lineLimit(1)
                .help(reason)
        case nil:
            ProgressView()
                .controlSize(.small)
        }
    }
}

/// A square with the first letter of a name. Stands in for a site's icon until sites have one.
struct SiteBadge: View {
    let name: String
    var size: CGFloat = 36
    /// The site, for its icon when it has one (ADR 0193).
    var siteID: UUID? = nil
    @Environment(SiteIconStore.self) private var icons: SiteIconStore?

    /// Dark tones, each giving white text at least 4.5:1 contrast, so the initial reads on the sidebar's material and
    /// when its row is selected.
    static let palette: [Color] = [
        Color(red: 0.184, green: 0.435, blue: 0.871),  // #2F6FDE
        Color(red: 0.090, green: 0.471, blue: 0.298),  // #17784C
        Color(red: 0.702, green: 0.278, blue: 0.184),  // #B5472F
        Color(red: 0.478, green: 0.310, blue: 0.761),  // #7A4FC2
        Color(red: 0.627, green: 0.404, blue: 0.110),  // #A0671C
        Color(red: 0.173, green: 0.478, blue: 0.549),  // #2C7A8C
    ]

    /// The same site always gets the same colour. A byte sum is used because Swift's hashValue changes per launch.
    static func tone(for name: String) -> Color {
        let sum = name.utf8.reduce(0) { $0 + Int($1) }
        return palette[sum % palette.count]
    }

    var body: some View {
        if let siteID, let icon = icons?.image(for: siteID) {
            Image(decorative: icon, scale: 1)
                .resizable()
                .interpolation(.high)
                .aspectRatio(contentMode: .fit)
                .frame(width: size, height: size)
                .clipShape(RoundedRectangle(cornerRadius: size > 30 ? 8 : 6))
        } else {
            initial
        }
    }

    private var initial: some View {
        Text(String(name.prefix(1)).uppercased())
            .font(size > 30 ? .headline : .caption.weight(.bold))
            .foregroundStyle(.white)
            .frame(width: size, height: size)
            .background(Self.tone(for: name), in: RoundedRectangle(cornerRadius: size > 30 ? 8 : 6))
    }
}
