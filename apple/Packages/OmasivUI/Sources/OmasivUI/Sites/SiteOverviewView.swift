import OmasivKit
import SwiftUI

/// A site's overview: who the site is, its counts on this device, when it was last fetched, and its last deploy.
/// The counts and the deploy are read here; the sidebar holds the rest of the site's sections.
public struct SiteOverviewView: View {
    let model: AppModel
    let site: Site
    @Environment(\.layoutTarget) private var layoutTarget
    /// The iPad's sidebar layout (ADR 0107, 0108): the sidebar holds Health and Deploys, so the page switch is not
    /// shown and the title is large and left-aligned.
    private var inSidebarLayout: Bool { layoutTarget == .iPad }

    @State private var overview: SiteOverview?
    @State private var progress: SyncProgress?
    @State private var problem: String?
    @State private var busy = false
    /// The remote has something a fetch would bring (ADR 0177). Only then is Fetch in the bar.
    @State private var hasIncoming = false
    /// Whether the site's clone is on this device. Until it is, the pages cannot be read.
    @State private var cloned = true
    @State private var showingActivity = false
    /// The site's newest event when the activity sheet opened.
    @State private var newestBeforeSheet: UUID?
    /// The window's width. Below `wideWidth` the activity is a collapsed card that opens a sheet.
    @State private var width: CGFloat = 1000

    private static let wideWidth: CGFloat = 640

    public init(model: AppModel, site: Site) {
        self.model = model
        self.site = site
    }

    /// The pages in the overview. On a phone they are the segments of a control at the top; the Mac shows only the overview,
    /// since its sidebar holds Health and Deploys.
    enum Page: Hashable, CaseIterable {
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
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size.width) { width = proxy.size.width }
            }
        }
        .sheet(
            isPresented: $showingActivity,
            // A fetch from the sheet may have changed the counts. Without one, the page keeps what it shows.
            onDismiss: {
                if recent.first?.id != newestBeforeSheet { Task { await load() } }
            }
        ) {
            activitySheet
        }
        .navigationTitle(site.name)
        #if os(iOS)
            .navigationBarTitleDisplayMode(inSidebarLayout ? .large : .inline)
        #endif
        .toolbar {
            // Deploys has its own refresh, so Fetch is offered only on the overview page, and only when the remote has
            // something new. Pulling the page down fetches at any time.
            if page == .overview, hasIncoming || busy {
                ToolbarItem(placement: .primaryAction) {
                    Button(busy ? "Fetching…" : "Fetch", systemImage: "arrow.down.to.line") { Task { await fetch() } }
                        .disabled(busy)
                }
            }
        }
        .task {
            await load()
            await checkIncoming()
        }
        .refreshable { await fetch() }
    }

    #if os(iOS)
        /// The pages as tabs in one glass capsule. The selected tab has a soft highlight; the capsule has a single edge.
        private var pageTabs: some View {
            HStack(spacing: 0) {
                ForEach(Page.allCases, id: \.self) { tab in
                    Button {
                        withAnimation(.snappy) { page = tab }
                    } label: {
                        Text(tab.title)
                            .font(.subheadline.weight(.semibold))
                            .foregroundStyle(.primary)
                            .frame(maxWidth: .infinity)
                            .padding(.vertical, 8)
                            .background {
                                if page == tab {
                                    Capsule().fill(Color.primary.opacity(0.14))
                                }
                            }
                            .contentShape(Capsule())
                    }
                    .buttonStyle(.plain)
                    .accessibilityAddTraits(page == tab ? .isSelected : [])
                }
            }
            .padding(4)
            .modifier(GlassCapsule())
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
                if layoutTarget == .iPad {
                    overviewForm
                } else {
                    overviewScroll.registryLayout(SiteLayoutScreen.overview, in: SiteLayouts.registry)
                }
            case .health:
                HealthView(model: model, site: site)
            case .deploys:
                DeploysView(model: model, site: site)
            }
        #else
            overviewForm
        #endif
    }

    /// The Mac and the iPad: the site pages' grouped form (ADR 0190). The site and its figures open it, then its status
    /// and its recent activity.
    private var overviewForm: some View {
        Form {
            Section {
                VStack(alignment: .leading, spacing: 20) {
                    header
                    if let progress {
                        Text(progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase)
                            .foregroundStyle(.secondary)
                    }
                    if let overview { counts(overview) }
                }
                .padding(.bottom, 4)
                .listRowBackground(Color.clear)
            }
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
            Section("Status") {
                LabeledContent("Last fetched", value: fetchedText)
                LabeledContent("Last deploy", value: deployText)
                if overview?.unmeasured ?? 0 > 0, let overview {
                    LabeledContent("Images not on this device", value: "\(overview.unmeasured)")
                }
            }
            .listRowBackground(Palette.sunk)
            Section("Activity") {
                if recent.isEmpty {
                    Text("Fetching this site's changes appears here.").foregroundStyle(.secondary)
                }
                let retryable = ActivityGroups.retryable(model.activity, listed: [site.id])
                ForEach(recent) { event in
                    ActivityRow(
                        row: .event(event), isFetching: model.fetching.contains(site.id),
                        onFetchAgain: retryable.contains(event.id) ? { Task { await fetch() } } : nil)
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
    }

    private var overviewScroll: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 28) {
                header
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                }
                if let progress {
                    Text(
                        progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase
                    )
                    .foregroundStyle(.secondary)
                }
                if let overview {
                    counts(overview)
                }
                details
                if width >= Self.wideWidth {
                    activityCard
                } else {
                    collapsedActivity
                }
            }
            .padding(SitePageMetrics.margin(for: layoutTarget))
            .frame(maxWidth: 900, alignment: .leading)
            .frame(maxWidth: .infinity, alignment: SitePageMetrics.alignment(for: layoutTarget))
        }
    }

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

    /// The full activity for this site. On a phone it is a sheet at medium and large heights, with a drag indicator,
    /// swipe to dismiss and Done in the navigation bar. On a Mac it is a window-sized sheet with Done in a footer.
    @ViewBuilder
    private var activitySheet: some View {
        #if os(iOS)
            NavigationStack {
                ActivityView(model: model, site: site)
                    .navigationTitle("Activity")
                    .navigationBarTitleDisplayMode(.inline)
                    .toolbar {
                        ToolbarItem(placement: .confirmationAction) {
                            Button("Done") { showingActivity = false }
                                .keyboardShortcut(.defaultAction)
                        }
                    }
            }
            .presentationDetents([.medium, .large])
            .presentationDragIndicator(.visible)
        #else
            VStack(spacing: 0) {
                Text("Activity")
                    .font(.headline)
                    .frame(maxWidth: .infinity)
                    .padding(.vertical, 14)
                Divider()
                ActivityView(model: model, site: site)
                    .frame(maxWidth: .infinity, maxHeight: .infinity)
                Divider()
                HStack {
                    Spacer()
                    Button {
                        showingActivity = false
                    } label: {
                        FilledPillLabel(title: "Done")
                    }
                    .keyboardShortcut(.defaultAction)
                    .prominentPillStyle()
                    .controlSize(.large)
                }
                .padding(16)
            }
            .frame(minWidth: 480, idealWidth: 540, minHeight: 440, idealHeight: 520)
        #endif
    }

    /// The site's five newest events, newest first.
    private var recent: [ActivityEvent] {
        Array(model.activity.filter { $0.siteID == site.id }.suffix(5).reversed())
    }

    private var activityCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Activity")
                .font(.headline)
            if recent.isEmpty {
                Text("Fetching this site's changes appears here.")
                    .font(.callout)
                    .foregroundStyle(.secondary)
            }
            let retryable = ActivityGroups.retryable(model.activity, listed: [site.id])
            ForEach(recent) { event in
                ActivityRow(
                    row: .event(event), isFetching: model.fetching.contains(site.id),
                    onFetchAgain: retryable.contains(event.id) ? { Task { await fetch() } } : nil)
            }
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 12))
    }

    /// The narrow-window version of the activity card: one button that opens the full activity in a sheet.
    private var collapsedActivity: some View {
        Button {
            newestBeforeSheet = recent.first?.id
            showingActivity = true
        } label: {
            HStack(spacing: 12) {
                Image(systemName: "clock.arrow.circlepath")
                    .foregroundStyle(.secondary)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Activity")
                        .font(.headline)
                    Text(
                        recent.isEmpty
                            ? "No activity yet" : "\(model.activity.filter { $0.siteID == site.id }.count) events"
                    )
                    .font(.callout)
                    .foregroundStyle(.secondary)
                }
                Spacer()
                Image(systemName: "chevron.right")
                    .font(.caption)
                    .foregroundStyle(.secondary)
            }
            .padding(16)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 12))
            .contentShape(RoundedRectangle(cornerRadius: 12))
        }
        .buttonStyle(.plain)
    }

    /// When the site was last fetched, and what its last deploy on the publish branch did.
    private var details: some View {
        VStack(alignment: .leading, spacing: 14) {
            detailRow("Last fetched", fetchedText)
            detailRow("Last deploy", deployText)
            if overview?.unmeasured ?? 0 > 0, let overview {
                detailRow("Images not on this device", "\(overview.unmeasured)")
            }
        }
    }

    private func detailRow(_ label: String, _ value: String) -> some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(label)
                .font(.callout)
                .foregroundStyle(.secondary)
            Text(value)
        }
    }

    private var fetchedText: String {
        guard let last = model.activity.last(where: { $0.siteID == site.id && $0.kind == .sync && $0.ok }) else {
            return "Not fetched on this device yet"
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
            return "Not checked yet. Check it on the Deploys page."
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

    /// Asks the remote, without fetching. Offline or signed out, Fetch stays hidden and pulling down still fetches.
    private func checkIncoming() async {
        guard cloned else { return }
        hasIncoming = (try? await model.client.incoming(site)) ?? false
    }

    private func fetch() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.fetch(site) { p in
                Task { @MainActor in progress = p }
            }
            progress = nil
            hasIncoming = false
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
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
