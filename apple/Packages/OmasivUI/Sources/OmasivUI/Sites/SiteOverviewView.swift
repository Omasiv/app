import OmasivKit
import SwiftUI

/// A site's overview: who the site is, its counts on this device, when it was last fetched, and its last deploy.
/// The counts and the deploy are read here; the sidebar holds the rest of the site's sections.
public struct SiteOverviewView: View {
    let model: AppModel
    let site: Site

    @State private var overview: SiteOverview?
    @State private var progress: SyncProgress?
    @State private var problem: String?
    @State private var busy = false
    @State private var showingActivity = false
    /// The window's width. Below `wideWidth` the activity is a collapsed card that opens a sheet.
    @State private var width: CGFloat = 1000

    private static let wideWidth: CGFloat = 640

    public init(model: AppModel, site: Site) {
        self.model = model
        self.site = site
    }

    public var body: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 28) {
                header
                if let problem {
                    Text(problem).foregroundStyle(.red)
                }
                if let progress {
                    Text(progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase)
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
            .padding(24)
            .frame(maxWidth: 900, alignment: .leading)
            .frame(maxWidth: .infinity)
        }
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size.width) { width = proxy.size.width }
            }
        }
        .sheet(isPresented: $showingActivity) {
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
                    Button("Done") { showingActivity = false }
                        .keyboardShortcut(.defaultAction)
                        .buttonStyle(.borderedProminent)
                        .controlSize(.large)
                }
                .padding(16)
            }
            .frame(minWidth: 480, idealWidth: 540, minHeight: 440, idealHeight: 520)
        }
        .task { await load() }
        .refreshable { await load() }
    }

    private var header: some View {
        HStack(alignment: .center, spacing: 16) {
            SiteBadge(name: site.name, size: 56)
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
    private func counts(_ overview: SiteOverview) -> some View {
        HStack(alignment: .top, spacing: 0) {
            count("Entries", "\(overview.entries)", .primary)
            Divider().frame(height: 44).padding(.horizontal, 16)
            count("Drafts", "\(overview.draftCount)", .primary)
            Divider().frame(height: 44).padding(.horizontal, 16)
            count("Conflicts", "\(overview.conflictCount)", overview.conflictCount > 0 ? .red : .secondary)
            Divider().frame(height: 44).padding(.horizontal, 16)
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

    private var activityCard: some View {
        VStack(alignment: .leading, spacing: 10) {
            Text("Activity")
                .font(.headline)
            if recent.isEmpty {
                Text("Fetching this site's changes appears here.")
                    .font(.callout)
                    .foregroundStyle(.secondary)
            }
            ForEach(recent) { event in
                ActivityRow(row: .event(event))
            }
        }
        .padding(16)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Color.primary.opacity(0.05), in: RoundedRectangle(cornerRadius: 12))
    }

    /// The narrow-window version of the activity card: one button that opens the full activity in a sheet.
    private var collapsedActivity: some View {
        Button { showingActivity = true } label: {
            HStack(spacing: 12) {
                Image(systemName: "clock.arrow.circlepath")
                    .foregroundStyle(.secondary)
                VStack(alignment: .leading, spacing: 2) {
                    Text("Activity")
                        .font(.headline)
                    Text(recent.isEmpty ? "No activity yet" : "\(model.activity.filter { $0.siteID == site.id }.count) events")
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
        problem = nil
        do {
            overview = try await model.client.overview(site)
        } catch {
            problem = AppModel.describe(error)
        }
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
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
