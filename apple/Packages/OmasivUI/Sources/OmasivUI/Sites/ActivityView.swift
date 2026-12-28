import OmasivInbox
import OmasivKit
import SwiftUI

/// The device's activity: every save, publish and sync the shell made here, newest first, grouped by day (ADR 0104). The
/// Mac and the iPad show a card per day, as the site list does. The iPhone and every Duo posture show one list. The site
/// filter is an icon button in the header everywhere (ADR 0123).
public struct ActivityView: View {
    let model: AppModel
    /// When set, only this site's activity is shown, with no filter. Nil shows every site.
    let site: Site?
    /// Opens a site from its row. Nil when the rows lead nowhere, as on a site's own page.
    let onOpen: ((UUID) -> Void)?
    /// Opens the accounts, for a cross-post whose account is signed out. Nil where the page can't lead there.
    let onSignIn: (() -> Void)?

    /// All that is going out is listed, not only the first few.
    @State private var showsAll = false
    /// The site the page is filtered to. Nil shows all sites.
    @State private var filter: UUID?
    @Environment(\.layoutTarget) private var layoutTarget

    public init(model: AppModel, site: Site? = nil, onOpen: ((UUID) -> Void)? = nil, onSignIn: (() -> Void)? = nil) {
        self.model = model
        self.site = site
        self.onOpen = onOpen
        self.onSignIn = onSignIn
    }

    public var body: some View {
        feed
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page.ignoresSafeArea())
            .navigationTitle("Activity")
            .toolbar {
                if site == nil,
                    !model.activity.isEmpty || !model.outbox.jobs.isEmpty || !model.fileShares.waiting.isEmpty
                {
                    ToolbarItem(placement: .primaryAction) { filterMenu }
                }
            }
            .onChange(of: model.sites.map(\.id)) { _, ids in
                filter = ActivityGroups.validFilter(filter, listed: ids)
            }
            .answers(site == nil ? .activity : nil, in: model)
    }

    /// The Mac and the iPad group the days in cards, as the site list does (ADR 0116). A site's own activity is a sheet,
    /// which keeps the plain list.
    private var isCards: Bool {
        site == nil && (layoutTarget == .mac || layoutTarget == .iPad)
    }

    @ViewBuilder
    private var feed: some View {
        let days = ActivityGroups.make(
            ActivityGroups.events(model.activity, for: site?.id ?? filter), limit: ActivityLog.limit)
        // From the whole log: a filtered list could not tell that a newer event exists.
        let listed = Set(model.sites.map(\.id))
        let retryable = ActivityGroups.retryable(model.activity, listed: listed)
        let parts = outboxParts
        let files = model.fileShares.waiting(for: site?.id ?? filter)
        if days.isEmpty, parts.isEmpty, files.isEmpty, model.outbox.problem == nil {
            empty
        } else if isCards {
            ScrollView { cards(files, parts, days, listed: listed, retryable: retryable) }
        } else {
            List {
                if let problem = model.outbox.problem {
                    StatusNote(text: problem, isProblem: true).listRowBackground(Color.clear)
                }
                if !files.isEmpty {
                    Section {
                        ForEach(files) { SharedFilesRow(share: $0, model: model).listRowBackground(Color.clear) }
                    } header: {
                        OutboxHeading(title: "Shared Files")
                    }
                }
                ForEach(parts) { part in
                    Section {
                        ForEach(part.jobs) { outboxRow($0).listRowBackground(Color.clear) }
                        if part.hidden > 0 { showAll(part).listRowBackground(Color.clear) }
                    } header: {
                        heading(part)
                    }
                }
                ForEach(days) { day in
                    Section {
                        ForEach(day.rows) { row in
                            activityRow(row, listed: listed, retryable: retryable)
                                .listRowBackground(Color.clear)
                        }
                    } header: {
                        Text(day.title)
                    }
                }
            }
            #if os(iOS)
                // Full width, so the rows use the page's space rather than an inset column.
                .listStyle(.plain)
            #else
                .listStyle(.inset)
            #endif
            .scrollContentBackground(.hidden)
        }
    }

    /// A card per day, in the site list's column so the two pages' edges line up (ADR 0116, 0118).
    private func cards(
        _ files: [SharedFiles], _ parts: [OutboxPart], _ days: [ActivityGroups.Day], listed: Set<UUID>, retryable: Set<UUID>
    ) -> some View {
        LazyVStack(alignment: .leading, spacing: 20) {
            if let problem = model.outbox.problem { StatusNote(text: problem, isProblem: true) }
            if !files.isEmpty {
                card(files) {
                    SharedFilesRow(share: $0, model: model)
                } heading: {
                    OutboxHeading(title: "Shared Files")
                } footer: {
                    EmptyView()
                }
            }
            ForEach(parts) { part in
                card(part.jobs) { outboxRow($0) } heading: { heading(part) } footer: {
                    if part.hidden > 0 {
                        Divider().overlay(Palette.line)
                        showAll(part).padding(.horizontal, 18).padding(.vertical, 4)
                    }
                }
            }
            ForEach(days) { day in
                card(day.rows) {
                    activityRow($0, listed: listed, retryable: retryable)
                } heading: {
                    Text(day.title)
                } footer: {
                    EmptyView()
                }
            }
        }
        .padding(SitePageMetrics.margin(for: layoutTarget))
        .frame(maxWidth: 900, alignment: .leading)
        .frame(maxWidth: .infinity, alignment: SitePageMetrics.alignment(for: layoutTarget))
    }

    /// Rows in a card, with a heading over it.
    private func card<Row: Identifiable>(
        _ rows: [Row], @ViewBuilder row: @escaping (Row) -> some View, @ViewBuilder heading: () -> some View,
        @ViewBuilder footer: () -> some View
    ) -> some View {
        VStack(alignment: .leading, spacing: 6) {
            heading()
                .font(.footnote.weight(.semibold))
                .foregroundStyle(Palette.muted)
                .padding(.horizontal, 18)
                .accessibilityAddTraits(.isHeader)
            LazyVStack(spacing: 0) {
                ForEach(rows) { item in
                    if item.id != rows.first?.id {
                        Divider().overlay(Palette.line)
                    }
                    row(item)
                        .padding(.horizontal, 18)
                        .padding(.vertical, 4)
                }
                footer()
            }
            .padding(.vertical, 6)
            .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 12))
        }
    }

    // MARK: The Outbox (ADR 0253)

    /// What is going out, then what needs the user. One with nothing in it is not there.
    private var outboxParts: [OutboxPart] {
        OutboxPart.make(model.outbox.jobs, site: site?.id ?? filter, showsAll: showsAll)
    }

    private func outboxRow(_ job: OutboxJob) -> some View {
        OutboxRow(
            job: job, siteName: model.sites.first { $0.id.uuidString == job.site }?.name ?? "", outbox: model.outbox,
            onSignIn: onSignIn)
    }

    @ViewBuilder
    private func heading(_ part: OutboxPart) -> some View {
        let outbox = model.outbox
        switch part.kind {
        case .needsUser: OutboxHeading(title: "Needs You")
        case .goingOut:
            // Stop and Resume are for the whole queue, so the heading counts it all, also under a filter.
            OutboxHeading(
                title: "Going Out",
                detail: OutboxText.summary(outbox.goingOut, seconds: outbox.seconds, waitsForICloud: outbox.waitsForICloud),
                button: outbox.goingOut.contains { $0.state == "paused" }
                    ? ("Resume", { Task { await outbox.resume() } }) : ("Stop", { Task { await outbox.stop() } }))
        }
    }

    private func showAll(_ part: OutboxPart) -> some View {
        Button("Show All \(part.jobs.count + part.hidden)") { showsAll = true }
            .rowActionStyle()
    }

    private func activityRow(_ row: ActivityGroups.Row, listed: Set<UUID>, retryable: Set<UUID>) -> some View {
        let id = row.event.siteID
        var open: (() -> Void)?
        if let onOpen, listed.contains(id) { open = { onOpen(id) } }
        var again: (() -> Void)?
        if retryable.contains(row.event.id) { again = { fetchAgain(id) } }
        return ActivityRow(row: row, isFetching: model.fetching.contains(id), onOpen: open, onFetchAgain: again)
    }

    private func fetchAgain(_ id: UUID) {
        guard let site = model.sites.first(where: { $0.id == id }), !model.fetching.contains(id) else { return }
        Task { await model.fetchSite(site) }
    }

    @ViewBuilder
    private var empty: some View {
        if let name = model.sites.first(where: { $0.id == filter })?.name {
            ContentUnavailableView(
                "No activity for \(name)", systemImage: "clock.arrow.circlepath",
                description: Text("This site's syncs appear here."))
        } else {
            ContentUnavailableView(
                "No activity yet", systemImage: "clock.arrow.circlepath",
                description: Text(
                    site == nil
                        ? "Adding a site and syncing it appear here."
                        : "This site's syncs appear here."))
        }
    }

    /// An icon in the page's header, as the site list's actions are, so the system can move it into the side rail on the
    /// Duo's cover. It fills in while a site is chosen.
    private var filterMenu: some View {
        Menu {
            Picker("Site", selection: $filter) {
                Text("All sites").tag(UUID?.none)
                ForEach(model.sites) { site in
                    Text(site.name).tag(UUID?.some(site.id))
                }
            }
            .pickerStyle(.inline)
        } label: {
            Label("Filter", systemImage: "line.3.horizontal.decrease")
                .labelStyle(.iconOnly)
                .symbolVariant(filter == nil ? .none : .circle.fill)
        }
        .menuIndicator(.hidden)
        .help("Filter the activity by site")
        .accessibilityLabel("Filter by site")
        .accessibilityValue(model.sites.first { $0.id == filter }?.name ?? "All sites")
    }
}
