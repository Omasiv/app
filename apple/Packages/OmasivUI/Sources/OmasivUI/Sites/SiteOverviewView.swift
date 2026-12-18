import OmasivKit
import SwiftUI

/// A site's overview: its status on this device, and a fetch from its origin. The sidebar lists the site's collections,
/// health and deploys; each has its own screen.
public struct SiteOverviewView: View {
    let model: AppModel
    let site: Site

    @State private var overview: SiteOverview?
    @State private var progress: SyncProgress?
    @State private var problem: String?
    @State private var busy = false

    public init(model: AppModel, site: Site) {
        self.model = model
        self.site = site
    }

    public var body: some View {
        List {
            if let problem {
                Section { Text(problem).foregroundStyle(.red) }
            }
            if let progress {
                Section { Text(progress.total > 0 ? "\(progress.phase): \(progress.done) of \(progress.total)" : progress.phase) }
            }
            if let overview {
                Section("Status") {
                    LabeledContent("Entries", value: "\(overview.entries)")
                    LabeledContent("Drafts", value: "\(overview.draftCount)")
                    LabeledContent("Conflicts", value: "\(overview.conflictCount)")
                    LabeledContent("Health issues", value: "\(overview.issues.count)")
                    if overview.unmeasured > 0 {
                        LabeledContent("Images not on this device", value: "\(overview.unmeasured)")
                    }
                }
            }
        }
        .navigationTitle(site.name)
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button(busy ? "Fetching…" : "Fetch", systemImage: "arrow.clockwise") { Task { await fetch() } }
                    .disabled(busy)
            }
        }
        .task { await load() }
        .refreshable { await load() }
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
