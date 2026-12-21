import OmasivKit
import OmasivSync
import SwiftUI

/// One collection's entries, newest first as the core lists them (ADR 0043).
struct EntriesView: View {
    let model: AppModel
    let site: Site
    /// The collection's name in the schema, and the title a person sees.
    let collection: String
    let title: String

    @State private var list: EntryList?
    @State private var problem: String?

    var body: some View {
        List {
            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
            if let list {
                Section {
                    ForEach(list.entries, id: \.slug) { entry in
                        VStack(alignment: .leading, spacing: 2) {
                            HStack {
                                Text(entry.title.isEmpty ? entry.slug : entry.title)
                                if entry.hasDraft {
                                    Text("Draft")
                                        .font(.caption2.weight(.semibold))
                                        .padding(.horizontal, 6)
                                        .padding(.vertical, 1)
                                        .background(.blue.opacity(0.2), in: Capsule())
                                }
                            }
                            Text(entry.slug)
                                .font(.caption.monospaced())
                                .foregroundStyle(.secondary)
                        }
                    }
                } footer: {
                    if list.truncated {
                        Text("Showing the first \(list.entries.count) entries.")
                    }
                }
            }
        }
        .navigationTitle(title)
        .task { await load() }
        .refreshable { await load() }
    }

    private func load() async {
        problem = nil
        do {
            list = try await model.client.entries(site, collection: collection)
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// The last build on the publish branch, from the site's deploy host (ADR 0103).
struct DeploysView: View {
    @Environment(\.layoutTarget) private var layoutTarget
    /// Beside the sites list on the open Duo, whose Refresh checks this page too (ADR 0176).
    @Environment(\.isBesidePanel) private var isBesidePanel
    /// The iPad's sidebar layout (ADR 0107, 0108): the split view gives the page its column.
    private var inSidebarLayout: Bool { layoutTarget == .iPad }

    let model: AppModel
    let site: Site

    @State private var health: DeployHealth?
    @State private var busy = false

    var body: some View {
        List {
            if site.deployHost == nil {
                Section {
                    Text("This site has no deploy host. Set one in Settings.").foregroundStyle(.secondary)
                }
                .listRowBackground(Palette.sunk)
            } else if let health {
                switch health {
                case .status(let s) where s.known:
                    Section("Last build of \(site.branch)") {
                        LabeledContent("Status", value: s.statusTitle).listRowBackground(Palette.sunk)
                        LabeledContent("Stage", value: s.stage).listRowBackground(Palette.sunk)
                        if !s.commitMessage.isEmpty {
                            LabeledContent("Commit", value: s.commitMessage).listRowBackground(Palette.sunk)
                        }
                        if !s.commitHash.isEmpty {
                            LabeledContent("Commit hash", value: String(s.commitHash.prefix(7))).listRowBackground(
                                Palette.sunk)
                        }
                        if !s.createdAt.isEmpty {
                            LabeledContent("Built", value: s.createdAt).listRowBackground(Palette.sunk)
                        }
                        if let url = URL(string: s.url), !s.url.isEmpty {
                            Link("Open the build", destination: url).listRowBackground(Palette.sunk)
                        }
                    }
                case .status(let s):
                    Section {
                        Text(s.message.isEmpty ? "No builds of \(site.branch) yet." : s.message).foregroundStyle(
                            .secondary)
                    }
                    .listRowBackground(Palette.sunk)
                case .unavailable(let reason):
                    Section { Text(reason).foregroundStyle(Palette.red) }
                        .listRowBackground(Palette.sunk)
                }
            }
        }
        .scrollContentBackground(.hidden)
        .registryLayout(SiteLayoutScreen.deploys, in: SiteLayouts.registry)
        #if os(macOS)
            .navigationTitle("Deploys")
        #endif
        #if os(iOS)
            .modifier(SidebarPageTitle(title: "Deploys"))
        #endif
        .toolbar {
            if !isBesidePanel {
                ToolbarItem(placement: .primaryAction) {
                    Button(busy ? "Checking…" : "Check", systemImage: "arrow.clockwise") { Task { await check() } }
                        .disabled(busy || site.deployHost == nil)
                }
            }
        }
        .refreshable { await check() }
        .task { await check() }
        .onChange(of: model.healthRefreshes) { Task { await check() } }
    }

    private func check() async {
        busy = true
        defer { busy = false }
        health = await SiteHealthReader.readDeploy(site, client: model.client)
    }
}

#if os(iOS)
    /// The title of a page that the iPad's sidebar layout shows on its own: large and left-aligned (ADR 0107). Elsewhere
    /// the page keeps the site's title, which the overview sets.
    struct SidebarPageTitle: ViewModifier {
        let title: String
        @Environment(\.layoutTarget) private var layoutTarget

        @ViewBuilder
        func body(content: Content) -> some View {
            if layoutTarget == .iPad {
                content
                    .navigationTitle(title)
                    .navigationBarTitleDisplayMode(.large)
            } else {
                content
            }
        }
    }
#endif
