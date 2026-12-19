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

    /// The site the page is filtered to. Nil shows all sites.
    @State private var filter: UUID?
    @Environment(\.layoutTarget) private var layoutTarget

    public init(model: AppModel, site: Site? = nil, onOpen: ((UUID) -> Void)? = nil) {
        self.model = model
        self.site = site
        self.onOpen = onOpen
    }

    public var body: some View {
        feed
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page.ignoresSafeArea())
            .navigationTitle("Activity")
            .toolbar {
                if site == nil, !model.activity.isEmpty {
                    ToolbarItem(placement: .primaryAction) { filterMenu }
                }
            }
            .onChange(of: model.sites.map(\.id)) { _, ids in
                filter = ActivityGroups.validFilter(filter, listed: ids)
            }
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
        if days.isEmpty {
            empty
        } else if isCards {
            ScrollView { cards(days, listed: listed, retryable: retryable) }
        } else {
            List {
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
    private func cards(_ days: [ActivityGroups.Day], listed: Set<UUID>, retryable: Set<UUID>) -> some View {
        LazyVStack(alignment: .leading, spacing: 20) {
            ForEach(days) { day in
                VStack(alignment: .leading, spacing: 6) {
                    Text(day.title)
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .padding(.horizontal, 18)
                        .accessibilityAddTraits(.isHeader)
                    LazyVStack(spacing: 0) {
                        ForEach(day.rows) { row in
                            if row.id != day.rows.first?.id {
                                Divider().overlay(Palette.line)
                            }
                            activityRow(row, listed: listed, retryable: retryable)
                                .padding(.horizontal, 18)
                                .padding(.vertical, 4)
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
                description: Text("Fetching this site's changes appears here."))
        } else {
            ContentUnavailableView(
                "No activity yet", systemImage: "clock.arrow.circlepath",
                description: Text(
                    site == nil
                        ? "Adding a site and fetching its changes appear here."
                        : "Fetching this site's changes appears here."))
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
