import OmasivKit
import SwiftUI

/// What needs fixing on a site, a section per problem in the site pages' grouped form (ADR 0124, 0190, 0214). A row
/// opens its post (ADR 0223), and has a fix where there is one (ADR 0231).
struct HealthView: View {
    let model: AppModel
    let site: Site
    /// The post a row opened. The page's owner shows it, from its stack's root.
    @Binding var openPost: HealthPost?
    /// Beside the sites list on the open Duo, whose Refresh checks this page too (ADR 0176).
    @Environment(\.isBesidePanel) private var isBesidePanel

    @State private var report: HealthReport?
    @State private var problem: String?
    @State private var checking = false
    /// A check was asked for while one was running, so what that one read may be out of date.
    @State private var checkAgain = false
    /// Whether the site's clone is on this device. Until it is, the health cannot be read.
    @State private var cloned = true
    @State private var fixing: FixTarget?
    /// The draft to discard, once the person confirms.
    @State private var discarding: String?
    @State private var picture: PictureTarget?
    /// The post to open once the picture's sheet has closed.
    @State private var nextPost: HealthPost?
    @State private var showsIgnored = false

    /// What a sheet is open for. Its own copy, as the list is read again meanwhile.
    private struct FixTarget: Identifiable {
        let link: LinkProblem
        var id: String { "\(link.ref.path):\(link.bodyLine):\(link.col)" }
    }

    private struct PictureTarget: Identifiable {
        let path: String
        var id: String { path }
    }

    private var links: SiteLinkCheck { model.linkCheck(for: site) }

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
        .offers(.page, cloned && !checking ? [.refresh: { Task { await check() } }] : [:])
        .sheet(item: $fixing) { FixLinkSheet(model: model, site: site, links: links, link: $0.link) }
        .sheet(
            item: $picture,
            onDismiss: {
                if let nextPost { openPost = nextPost } else { Task { await check() } }
                nextPost = nil
            }
        ) { target in
            HealthPictureSheet(model: model, site: site, path: target.path) { nextPost = HealthPost(path: $0) }
        }
        .alert(
            "Discard this draft?", isPresented: Binding(get: { discarding != nil }, set: { if !$0 { discarding = nil } }),
            presenting: discarding
        ) { draft in
            Button("Discard Draft", role: .destructive) { Task { await discard(draft) } }
            Button("Cancel", role: .cancel) {}
        } message: { draft in
            Text("“\(draft)”: its changes are deleted for every device.")
        }
        .task(id: site.id) { await check() }
        // The other sites were asked, or a link was ignored: the rows change with what is known.
        .onChange(of: links.changes) { Task { await check() } }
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
                if report.groups.isEmpty, report.elsewhere.isEmpty {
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
            if let problem = links.loadProblem {
                Section { StatusNote(text: "The links couldn't be read. \(problem)", isProblem: true) }
                    .listRowBackground(Palette.sunk)
            }
            if let report {
                // Broken things first, then the links to other sites, then what could be better.
                ForEach(report.groups.filter(\.isBroken)) { section($0) }
                if let found = links.found, found.external > 0 || !report.ignored.isEmpty { elsewhere(report, found) }
                ForEach(report.groups.filter { !$0.isBroken }) { section($0) }
            }
        }
        .settingsForm()
    }

    private func section(_ group: HealthReport.Group) -> some View {
        Section {
            ForEach(group.rows) { row($0) }
        } header: {
            GroupHeader(title: group.title, count: group.rows.count)
        }
        .listRowBackground(Palette.sunk)
    }

    /// The links to other sites: they are asked only when the person says so.
    private func elsewhere(_ report: HealthReport, _ found: SiteLinks) -> some View {
        Section {
            ForEach(report.elsewhere) { row($0) }
            if report.elsewhere.isEmpty, found.external > 0, found.toCheck.isEmpty {
                Label("No broken links", systemImage: "checkmark.circle").foregroundStyle(Palette.text)
            }
            if showsIgnored { ForEach(report.ignored) { row($0) } }
            if let progress = links.progress {
                HStack(spacing: 10) {
                    ProgressView(value: Double(progress.done), total: Double(max(progress.total, 1)))
                    Text("\(progress.done) of \(progress.total)").monospacedDigit().foregroundStyle(Palette.muted)
                    Button(links.isStopping ? "Stopping…" : "Stop") { links.stop() }
                        .pillStyle()
                        .disabled(links.isStopping)
                }
                .accessibilityElement(children: .contain)
            } else {
                // Words only, as every pill in a form's row: on iOS a symbol there leaves the words no width.
                WrappingButtons {
                    if !found.toCheck.isEmpty {
                        Button("Check Links") { links.start() }
                    } else if found.external > 0 {
                        Button("Check Again") { links.start(again: true) }
                    }
                    if !report.ignored.isEmpty {
                        Button(showsIgnored ? "Hide Ignored" : "Show \(report.ignored.count) Ignored") {
                            showsIgnored.toggle()
                        }
                    }
                }
                .pillStyle()
            }
        } header: {
            GroupHeader(title: "Links to other sites", count: report.elsewhere.count)
        } footer: {
            VStack(alignment: .leading, spacing: 4) {
                if let problem = links.problem { Text(problem).foregroundStyle(Palette.red) }
                Text(LinkFixText.coverage(found))
            }
        }
        .listRowBackground(Palette.sunk)
    }

    /// A row that opens its post or picture, with its fix beside it.
    private func row(_ row: HealthReport.Row) -> some View {
        HStack(spacing: 12) {
            if let open = opening(row) {
                Button(action: open) {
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
                .accessibilityHint(row.post == nil ? "Opens the picture" : "Opens the post")
            } else {
                HealthRow(row: row)
            }
            switch row.action {
            case .fix(let link) where !row.isFixed:
                Button("Fix…") { fixing = FixTarget(link: link) }.pillStyle().fixedSize()
            case .discard(let draft):
                Button("Discard…", role: .destructive) { discarding = draft }.pillStyle().fixedSize()
            default: EmptyView()
            }
        }
    }

    private func opening(_ row: HealthReport.Row) -> (() -> Void)? {
        if let post = row.post { return { openPost = post } }
        if case .picture(let path) = row.action { return { picture = PictureTarget(path: path) } }
        return nil
    }

    private func discard(_ draft: String) async {
        do {
            // The page reads the site again when a draft goes.
            try await model.client.discardDraft(site, draft: draft)
        } catch {
            problem = AppModel.describe(error)
        }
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
                async let read: Void = links.load()
                let overview = try await model.client.overview(site)
                await read
                // Only for their labels: without them a row gives the collection's name.
                let collections = (try? await model.client.collections(site)) ?? []
                report = HealthReport(
                    overview, links: links.found,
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
    @State private var openPost: HealthPost?
    @Environment(\.postSidebar) private var postSidebar

    var body: some View {
        HealthView(model: model, site: site, openPost: $openPost)
            .navigationDestination(item: $openPost) { post in
                SitePostView(
                    model: model, siteID: site.id.uuidString, path: post.path, address: "",
                    onOpenPost: { openPost = HealthPost(path: $0) }, startsInFields: post.inFields
                )
                .id(post.path)
                // A pushed page does not get the split view's values here, so the post's sidebar action is passed on.
                .environment(\.postSidebar, postSidebar)
            }
    }
}

/// A problem's name, with how many places have it at the end of the line.
private struct GroupHeader: View {
    let title: String
    let count: Int

    var body: some View {
        HStack(alignment: .firstTextBaseline) {
            Text(title)
            Spacer()
            if count > 0 { Text("\(count)").monospacedDigit() }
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
            if row.isFixed {
                Label("Fixed in a draft, not published yet", systemImage: "checkmark.circle")
                    .font(.subheadline).foregroundStyle(Palette.muted)
            }
        }
        .fixedSize(horizontal: false, vertical: true)
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}
