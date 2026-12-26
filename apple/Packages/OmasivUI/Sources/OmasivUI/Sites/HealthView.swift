import OmasivKit
import SwiftUI

/// What needs fixing on a site, a section per problem in the site pages' grouped form (ADR 0124, 0190, 0214). A row
/// opens its post (ADR 0223).
struct HealthView: View {
    let model: AppModel
    let site: Site
    /// The post a row opened. The page's owner shows it, from its stack's root.
    @Binding var openPost: String?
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
                form(report).refreshable { await check() }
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
        // Back from a post, the page shows what was fixed in it, also by a save that ends after the page is back.
        .onChange(of: openPost) { _, now in
            if now == nil { Task { await check() } }
        }
        .onReceive(
            NotificationCenter.default.publisher(for: SiteClient.draftsChangedNotification).receive(on: RunLoop.main)
        ) { note in
            let id = note.object as? UUID
            if openPost == nil, id == nil || id == site.id { Task { await check() } }
        }
        .onChange(of: model.fetching.contains(site.id)) { _, isFetching in
            if !isFetching { Task { await check() } }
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

    /// One form from the first frame, as Deploys: loading, a failure and nothing to fix are its sections.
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
                    ForEach(group.rows) { row in
                        if let post = row.post {
                            Button {
                                openPost = post
                            } label: {
                                HStack(spacing: 12) {
                                    HealthRow(row: row)
                                    Image(systemName: "chevron.forward")
                                        .font(.footnote.weight(.semibold))
                                        .foregroundStyle(Palette.muted)
                                        .accessibilityHidden(true)
                                }
                                .contentShape(Rectangle())
                            }
                            .buttonStyle(.plain)
                            .accessibilityHint("Opens the post")
                        } else {
                            HealthRow(row: row)
                        }
                    }
                } header: {
                    GroupHeader(group: group)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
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

/// Health as a page of its own on the Mac and the iPad: a post opens over it, with the sidebar turned into the post's, as
/// from a collection's table.
struct HealthPage: View {
    let model: AppModel
    let site: Site
    @State private var openPost: String?
    @Environment(\.postSidebar) private var postSidebar

    var body: some View {
        HealthView(model: model, site: site, openPost: $openPost)
            .navigationDestination(item: $openPost) { path in
                SitePostView(
                    model: model, siteID: site.id.uuidString, path: path, address: "", onOpenPost: { openPost = $0 }
                )
                .id(path)
                // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
                .environment(\.postSidebar, postSidebar)
            }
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
