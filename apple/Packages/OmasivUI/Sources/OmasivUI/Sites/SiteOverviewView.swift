import OmasivKit
import SwiftUI

/// A site's overview: who the site is, its counts on this device, when it was last fetched, and its last deploy.
/// The counts and the deploy are read here; the sidebar holds the rest of the site's sections.
public struct SiteOverviewView: View {
    let model: AppModel
    let site: Site
    /// The post opened from Health on the phone (ADR 0223). The stack that holds this page shows it.
    @Binding private var openPost: HealthPost?
    @Environment(\.layoutTarget) private var layoutTarget
    /// The iPad's sidebar layout (ADR 0107, 0108): the sidebar holds Health and Deploys, so the page switch is not
    /// shown and the title is large and left-aligned.
    private var inSidebarLayout: Bool { layoutTarget == .iPad }

    @State private var overview: SiteOverview?
    @State private var problem: String?
    /// The sheet that asks which version of a file to keep, after a sync found it changed on two devices (ADR 0220).
    @State private var choosing = false
    /// Whether the site's clone is on this device. Until it is, the pages cannot be read.
    @State private var cloned = true
    @State private var showingActivity = false
    /// The site's newest event when the activity sheet opened.
    @State private var newestBeforeSheet: UUID?

    init(model: AppModel, site: Site, openPost: Binding<HealthPost?> = .constant(nil)) {
        self.model = model
        self.site = site
        _openPost = openPost
    }

    /// The pages in the overview. On a phone they are the segments of a control at the top; the Mac shows only the overview,
    /// since its sidebar holds Health and Deploys.
    enum Page: Hashable, CaseIterable, Identifiable {
        case overview
        case health
        case deploys

        var title: String {
            switch self {
            case .overview: "Overview"
            case .health: "Health"
            case .deploys: "Deploys"
            }
        }

        var id: Self { self }
    }

    @State private var page: Page = .overview

    public var body: some View {
        Group {
            #if os(iOS)
                // The control is pinned under the navigation bar; the page scrolls beneath it.
                if inSidebarLayout {
                    content
                } else {
                    content
                        .modifier(SoftTopEdge())
                        .safeAreaInset(edge: .top, spacing: 0) {
                            pageTabs
                        }
                }
            #else
                content
            #endif
        }
        .sheet(
            isPresented: $showingActivity,
            // A fetch from the sheet may have changed the counts. Without one, the page keeps what it shows.
            onDismiss: {
                if recent.first?.id != newestBeforeSheet { Task { await load() } }
            }
        ) {
            ActivityView(model: model, site: site)
                .formSheet(title: "Activity", height: .half, closeTitle: "Done")
        }
        .navigationTitle(site.name)
        #if os(iOS)
            .navigationBarTitleDisplayMode(inSidebarLayout ? .large : .inline)
        #endif
        .toolbar {
            // Deploys has its own refresh, so Sync is offered only on the overview page, and only when it would do
            // something (ADR 0177, 0220). Pulling the page down syncs at any time.
            if page == .overview, cloned, sync.showsButton {
                ToolbarItem(placement: .primaryAction) {
                    SyncMenu(
                        glance: sync.glance, lastSync: "Last synced: \(syncedText)", problem: sync.problem,
                        onChoose: { choosing = true }, onSync: { Task { await runSync() } })
                }
            }
        }
        .syncBubble(isWorking: sync.isWorking) { [model, site] in
            let ended = model.siteSyncs[site.id] ?? SiteSync()
            if ended.problem != nil { return "Couldn't sync" }
            return ended.clashes.isEmpty ? "Updated just now" : "Choose versions to finish"
        }
        .sheet(isPresented: $choosing) {
            DraftVersionsSheet(model: model, site: site, draft: nil, found: sync.clashes) { _ in Task { await load() } }
        }
        .onChange(of: model.deploysToOpen, initial: true) { _, asked in
            guard asked == site.id else { return }
            page = .deploys
            model.deploysToOpen = nil
        }
        .readsDeploys(of: [site], in: model)
        // Also after a sync from the sites list beside this page.
        .onChange(of: sync.syncedAt) { Task { await load() } }
        .task {
            await load()
            guard cloned else { return }
            await model.readUnsent(site)
            await model.checkSiteIncoming(site)
        }
        .onReceive(
            NotificationCenter.default.publisher(for: SiteClient.draftsChangedNotification).receive(on: RunLoop.main)
        ) { note in
            let id = note.object as? UUID
            if id == nil || id == site.id { Task { await model.readUnsent(site) } }
        }
        .refreshable { await runSync() }
        .offers(.page, cloned && !sync.isWorking ? [.sync: { Task { await runSync() } }] : [:])
    }

    #if os(iOS)
        /// The pages as segments of one glass capsule.
        private var pageTabs: some View {
            PillSegments(title: "Page", options: Page.allCases, label: \.title, selection: $page)
                .padding(.horizontal, 16)
                .padding(.vertical, 8)
        }
    #endif

    @ViewBuilder
    private var content: some View {
        if cloned {
            pageContent
        } else {
            NotClonedView(model: model, site: site) { Task { await load() } }
        }
    }

    @ViewBuilder
    private var pageContent: some View {
        #if os(iOS)
            switch page {
            case .overview:
                overviewForm.registryLayout(SiteLayoutScreen.overview, in: SiteLayouts.registry)
            case .health:
                HealthView(model: model, site: site, openPost: $openPost)
            case .deploys:
                DeployHistoryView(model: model, site: site)
            }
        #else
            overviewForm
        #endif
    }

    /// The site pages' grouped form (ADR 0190, 0214). The site and its figures open it, then its status
    /// and its recent activity.
    private var overviewForm: some View {
        Form {
            Section {
                VStack(alignment: .leading, spacing: 20) {
                    header
                    if let overview { counts(overview) }
                }
                .padding(.bottom, 4)
                .listRowBackground(Color.clear)
            }
            if let problem = problem ?? sync.problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
            Section("Status") {
                LabeledContent("Last synced", value: syncedText)
                LabeledContent("Last deploy", value: deployText)
                if overview?.unmeasured ?? 0 > 0, let overview {
                    LabeledContent("Images not on this device", value: "\(overview.unmeasured)")
                }
            }
            .listRowBackground(Palette.sunk)
            Section("Activity") {
                if recent.isEmpty {
                    Text("This site's syncs appear here.").foregroundStyle(.secondary)
                }
                let retryable = ActivityGroups.retryable(model.activity, listed: [site.id])
                ForEach(recent) { event in
                    ActivityRow(
                        row: .event(event), isFetching: model.fetching.contains(site.id),
                        onFetchAgain: retryable.contains(event.id) ? { Task { await fetchAgain() } } : nil)
                }
                #if os(iOS)
                    if !inSidebarLayout, eventCount > recent.count { allActivity }
                #endif
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
    }

    #if os(iOS)
        /// Opens the rest of the site's events in a sheet.
        private var allActivity: some View {
            Button {
                newestBeforeSheet = recent.first?.id
                showingActivity = true
            } label: {
                HStack {
                    Text("All Activity").foregroundStyle(Palette.text)
                    Spacer()
                    Text("\(eventCount)").monospacedDigit().foregroundStyle(Palette.muted)
                    Image(systemName: "chevron.right").font(.caption).foregroundStyle(Palette.muted)
                }
                .contentShape(Rectangle())
            }
            .buttonStyle(.plain)
        }
    #endif

    private var header: some View {
        HStack(alignment: .center, spacing: 16) {
            SiteBadge(name: site.name, size: 56, siteID: site.id)
            VStack(alignment: .leading, spacing: 4) {
                Text(site.name)
                    .font(.title2.weight(.semibold))
                Text(site.host.isEmpty ? site.url : site.host)
                    .font(.callout)
                    .foregroundStyle(.secondary)
                if let live = site.liveURL, let url = URL(string: live) {
                    Link(live, destination: url)
                        .font(.callout)
                }
            }
        }
    }

    /// The counts in one row, with a divider between each. Conflicts and health issues are coloured when there are any.
    /// The counts in a grid that wraps to two columns on a phone, so no label breaks mid-word.
    /// Conflicts and health issues are coloured when there are any.
    private func counts(_ overview: SiteOverview) -> some View {
        LazyVGrid(
            columns: [GridItem(.adaptive(minimum: 120), spacing: 24, alignment: .leading)], alignment: .leading,
            spacing: 20
        ) {
            count("Entries", "\(overview.entries)", .primary)
            count("Drafts", "\(overview.draftCount)", .primary)
            count("Conflicts", "\(overview.conflictCount)", overview.conflictCount > 0 ? .red : .secondary)
            count("Health issues", "\(overview.issues.count)", overview.issues.isEmpty ? .secondary : .orange)
        }
    }

    private func count(_ label: String, _ value: String, _ tint: Color) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(value)
                .font(.title.weight(.semibold).monospacedDigit())
                .foregroundStyle(tint)
            Text(label)
                .font(.callout)
                .foregroundStyle(.secondary)
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// The site's five newest events, newest first.
    private var recent: [ActivityEvent] {
        Array(model.activity.filter { $0.siteID == site.id }.suffix(5).reversed())
    }

    /// How many events of this site the device keeps.
    private var eventCount: Int { model.activity.count { $0.siteID == site.id } }

    private var sync: SiteSync { model.siteSyncs[site.id] ?? SiteSync() }

    private var syncedText: String {
        guard let last = model.activity.last(where: { $0.siteID == site.id && $0.kind == .sync && $0.ok }) else {
            return "Not synced on this device yet"
        }
        return last.at.formatted(.relative(presentation: .named))
    }

    private var deployText: String {
        guard site.deployHost != nil else { return "No deploy host. Set one in Settings." }
        switch model.deploy[site.id] {
        case .status(let s) where s.known:
            return "\(s.statusTitle) on \(site.branch)" + (s.commitMessage.isEmpty ? "" : " · \(s.commitMessage)")
        case .status:
            return "No builds of \(site.branch) yet"
        case .unavailable(let reason):
            return reason
        case nil:
            return "Checking…"
        }
    }

    /// Reads the overview on this device. Fetching from the origin is a separate step.
    private func load() async {
        cloned = model.client.hasClone(site)
        guard cloned else { return }
        problem = nil
        do {
            overview = try await model.client.overview(site)
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func runSync() async {
        guard cloned else { return }
        await model.syncSite(site)
        if !sync.clashes.isEmpty { choosing = true }
        await load()
    }

    /// A fetch that failed, tried again from its row.
    private func fetchAgain() async {
        await model.fetchSite(site)
        await load()
    }
}

#if os(iOS)
    /// Apple's progressive blur under the top of a scrolling page: the content softly fades out behind a control pinned there.
    private struct SoftTopEdge: ViewModifier {
        func body(content: Content) -> some View {
            if #available(anyAppleOS 26, *) {
                content.scrollEdgeEffectStyle(.soft, for: .top)
            } else {
                content
            }
        }
    }
#endif
