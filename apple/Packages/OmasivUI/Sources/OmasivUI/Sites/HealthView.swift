import OmasivKit
import SwiftUI

/// What needs fixing on a site, grouped by problem (ADR 0124). The Mac and the iPad show a card per problem, as the
/// site list does. The iPhone and every Duo posture show one list. Rows have no actions until the pages they would open
/// are in the app.
struct HealthView: View {
    let model: AppModel
    let site: Site
    @Environment(\.layoutTarget) private var layoutTarget
    /// Beside the sites list on the open Duo, whose Refresh checks this page too (ADR 0176).
    @Environment(\.isBesidePanel) private var isBesidePanel

    @State private var report: HealthReport?
    @State private var problem: String?
    @State private var checking = false
    /// A check was asked for while one was running, so what that one read may be out of date.
    @State private var checkAgain = false
    /// Whether the site's clone is on this device. Until it is, the health cannot be read.
    @State private var cloned = true

    var body: some View {
        Group {
            if cloned {
                page.refreshable { await check() }
            } else {
                NotClonedView(model: model, site: site) { Task { await check() } }
            }
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
        // The page's colour from the first frame, also while it loads, so the bar never shows the window's grey.
        .background(Palette.page.ignoresSafeArea())
        .registryLayout(SiteLayoutScreen.health, in: SiteLayouts.registry)
        #if os(macOS)
            .navigationTitle("Health")
        #endif
        #if os(iOS)
            .modifier(SidebarPageTitle(title: "Health"))
        #endif
        .toolbar {
            if cloned, !isBesidePanel {
                ToolbarItem(placement: .primaryAction) {
                    Button {
                        Task { await check() }
                    } label: {
                        Label("Check again", systemImage: "arrow.clockwise")
                    }
                    .help("Check the site's health again")
                    .disabled(checking)
                }
            }
        }
        .task(id: site.id) { await check() }
        .onChange(of: model.healthRefreshes) { Task { await check() } }
        .onChange(of: model.fetching.contains(site.id)) { _, isFetching in
            if !isFetching { Task { await check() } }
        }
    }

    @ViewBuilder
    private var page: some View {
        if layoutTarget == .mac || layoutTarget == .iPad {
            // One form from the first frame, as Deploys: loading, a failure and nothing to fix are its sections (ADR 0190).
            form(report)
        } else if let report {
            if report.groups.isEmpty {
                centred { nothingToFix(report) }
            } else if layoutTarget == .mac || layoutTarget == .iPad {
                form(report)
            } else {
                list(report)
            }
        } else if let problem {
            centred {
                ContentUnavailableView(
                    "Could not check this site", systemImage: "exclamationmark.triangle", description: Text(problem))
            }
        } else {
            ProgressView()
        }
    }

    /// A message in the middle of the page. It scrolls, so it can be pulled to refresh and never clips at a large text size.
    private func centred<Message: View>(@ViewBuilder _ message: @escaping () -> Message) -> some View {
        GeometryReader { proxy in
            ScrollView {
                message().frame(maxWidth: .infinity, minHeight: proxy.size.height)
            }
        }
    }

    private func nothingToFix(_ report: HealthReport) -> some View {
        VStack(spacing: 0) {
            failure.padding([.horizontal, .top])
            ContentUnavailableView {
                Label("Nothing to fix", systemImage: "checkmark.circle")
            } description: {
                covered(report)
            }
        }
    }

    /// The last check's error. It sits above the result it could not replace.
    @ViewBuilder
    private var failure: some View {
        if let problem {
            Text(problem).foregroundStyle(Palette.red)
        }
    }

    @ViewBuilder
    private func summary(_ report: HealthReport) -> some View {
        failure
        covered(report)
    }

    /// What was checked, and what was left out.
    @ViewBuilder
    private func covered(_ report: HealthReport) -> some View {
        Text(report.summary)
        ForEach(report.notes, id: \.self) { Text($0) }
    }

    /// A section per problem, in the site pages' grouped form (ADR 0190).
    private func form(_ report: HealthReport?) -> some View {
        Form {
            if let report {
                if report.groups.isEmpty {
                    Section {
                        Label("Nothing to fix", systemImage: "checkmark.circle")
                    } footer: {
                        VStack(alignment: .leading, spacing: 4) { summary(report) }
                    }
                    .listRowBackground(Palette.sunk)
                } else {
                    Section {
                    } footer: {
                        VStack(alignment: .leading, spacing: 4) { summary(report) }
                    }
                }
            } else if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
                    .listRowBackground(Palette.sunk)
            } else {
                Section {
                    HStack(spacing: 10) {
                        ProgressView().controlSize(.small)
                        Text("Checking the site…").foregroundStyle(.secondary)
                    }
                }
                .listRowBackground(Palette.sunk)
            }
            ForEach(report?.groups ?? []) { group in
                Section {
                    ForEach(group.rows) { row in HealthRow(row: row) }
                } header: {
                    GroupHeader(group: group)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
    }

    private func list(_ report: HealthReport) -> some View {
        List {
            Section {
                VStack(alignment: .leading, spacing: 4) { summary(report) }
                    .font(.callout)
                    .foregroundStyle(Palette.muted)
                    .listRowBackground(Palette.page)
                    .listRowSeparator(.hidden)
            }
            ForEach(report.groups) { group in
                Section {
                    ForEach(group.rows) { row in
                        HealthRow(row: row).listRowBackground(Palette.page)
                    }
                } header: {
                    GroupHeader(group: group)
                }
            }
        }
        .listStyle(.plain)
        .scrollContentBackground(.hidden)
        // Beside the list the rows start at the pane's edge; the overview's margin keeps them off it.
        .contentMargins(.horizontal, isBesidePanel ? SitePageMetrics.margin(for: layoutTarget) : 0, for: .scrollContent)
    }

    /// Reads the site's health from this device's copy. A failure keeps the last report and says what went wrong.
    private func check() async {
        guard !checking else {
            checkAgain = true
            return
        }
        checking = true
        defer { checking = false }
        repeat {
            checkAgain = false
            cloned = model.client.hasClone(site)
            guard cloned else { return }
            do {
                let overview = try await model.client.overview(site)
                // Only for their labels: without them a row gives the collection's name.
                let collections = (try? await model.client.collections(site)) ?? []
                report = HealthReport(
                    overview,
                    labels: Dictionary(collections.map { ($0.name, $0.label) }, uniquingKeysWith: { first, _ in first })
                )
                problem = nil
            } catch {
                problem = AppModel.describe(error)
            }
        } while checkAgain
    }
}

/// A problem's name, with how many places have it at the end of the line.
private struct GroupHeader: View {
    let group: HealthReport.Group

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(group.title)
            Spacer()
            Text("\(group.rows.count)").monospacedDigit()
        }
        .accessibilityElement(children: .combine)
        .accessibilityAddTraits(.isHeader)
    }
}

/// One place with the problem: what it is, why when the header does not say, and where.
private struct HealthRow: View {
    let row: HealthReport.Row

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            Text(row.title).foregroundStyle(Palette.text)
            if let reason = row.reason {
                Text(reason).font(.subheadline).foregroundStyle(Palette.text)
            }
            if let place = row.place {
                Text(place).font(.subheadline).foregroundStyle(Palette.muted)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}
