import OmasivKit
import SwiftUI

/// One site: its status on this device, its collections, and a fetch from its origin.
public struct SiteDetailView: View {
    let model: AppModel
    let site: Site

    @State private var overview: SiteOverview?
    @State private var collections: [OmasivKit.Collection] = []
    @State private var counts: [String: String] = [:]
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
                    if overview.unmeasured > 0 {
                        LabeledContent("Images not on this device", value: "\(overview.unmeasured)")
                    }
                }
                if !overview.issues.isEmpty {
                    Section("Needs attention") {
                        ForEach(Array(overview.issues.enumerated()), id: \.offset) { _, issue in
                            VStack(alignment: .leading, spacing: 2) {
                                Text(issue.title.isEmpty ? issue.file : issue.title)
                                Text(issue.detail).font(.caption).foregroundStyle(.secondary)
                            }
                        }
                    }
                }
            }
            if !collections.isEmpty {
                Section("Collections") {
                    ForEach(collections, id: \.name) { c in
                        LabeledContent(c.label.isEmpty ? c.name : c.label, value: counts[c.name] ?? "")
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

    /// Reads the overview and the collections on this device. Fetching from the origin is a separate step.
    private func load() async {
        problem = nil
        do {
            overview = try await model.client.overview(site)
            collections = try await model.client.collections(site)
            var found: [String: String] = [:]
            for c in collections {
                let list = try await model.client.entries(site, collection: c.name)
                found[c.name] = list.truncated ? "\(list.entries.count)+" : "\(list.entries.count)"
            }
            counts = found
        } catch {
            problem = AppModel.describe(error)
        }
    }

    private func fetch() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.client.fetch(site) { p in
                Task { @MainActor in progress = p }
            }
            progress = nil
            await load()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
