import OmasivKit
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

/// The site's health issues, as the overview counts them (ADR 0063).
struct HealthView: View {
    @Environment(\.layoutTarget) private var layoutTarget
    /// The iPad's sidebar layout (ADR 0107, 0108): the split view gives the page its column.
    private var inSidebarLayout: Bool { layoutTarget == .iPad }

    let model: AppModel
    let site: Site

    @State private var overview: SiteOverview?
    @State private var problem: String?
    /// Whether the site's clone is on this device. Until it is, the health cannot be read.
    @State private var cloned = true

    var body: some View {
        Group {
            if cloned {
                List {
                    if let problem {
                        Section { Text(problem).foregroundStyle(Palette.red) }
                            .listRowBackground(Palette.sunk)
                    }
                    if let overview {
                        if overview.issues.isEmpty {
                            Section { Text("No health issues.").foregroundStyle(.secondary) }
                                .listRowBackground(Palette.sunk)
                        } else {
                            Section("\(overview.issues.count) to fix") {
                                ForEach(Array(overview.issues.enumerated()), id: \.offset) { _, issue in
                                    VStack(alignment: .leading, spacing: 2) {
                                        Text(issue.title.isEmpty ? issue.file : issue.title)
                                        Text(issue.detail).font(.caption).foregroundStyle(.secondary)
                                    }
                                    .listRowBackground(Palette.sunk)
                                }
                            }
                        }
                    }
                }
                .scrollContentBackground(.hidden)
            } else {
                NotClonedView(model: model, site: site) { Task { await load() } }
            }
        }
        .registryLayout(SiteLayoutScreen.health, in: SiteLayouts.registry)
        #if os(macOS)
            .navigationTitle("Health")
        #endif
        #if os(iOS)
            .modifier(SidebarPageTitle(title: "Health"))
        #endif
        .task { await load() }
        .refreshable { await load() }
    }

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
}

/// The last build on the publish branch, from the site's deploy host (ADR 0103).
struct DeploysView: View {
    @Environment(\.layoutTarget) private var layoutTarget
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
            ToolbarItem(placement: .primaryAction) {
                Button(busy ? "Checking…" : "Check", systemImage: "arrow.clockwise") { Task { await check() } }
                    .disabled(busy || site.deployHost == nil)
            }
        }
        .task { await check() }
    }

    private func check() async {
        busy = true
        defer { busy = false }
        health = await SiteHealthReader.readDeploy(site, client: model.client)
    }
}

/// The site's deploy host, project and token. The publish branch and drafts folder are shown, not changed here.
struct SiteSettingsView: View {
    let model: AppModel
    let site: Site

    @State private var choice = "none"
    @State private var project = ""
    @State private var token = ""
    @State private var hasToken = false
    @State private var problem: String?
    @State private var busy = false

    var body: some View {
        Form {
            Section {
                Picker("Host", selection: $choice) {
                    Text("None").tag("none")
                    ForEach(DeployHost.allCases) { host in
                        Text(host.title).tag(host.rawValue)
                    }
                }
                .pickerStyle(.menu)
                if let host = DeployHost(rawValue: choice) {
                    LabeledContent(host.projectHint) {
                        TextField(
                            host.projectHint, text: $project, prompt: Text("Required").foregroundStyle(.secondary)
                        )
                        .labelsHidden()
                    }
                    LabeledContent("Access token") {
                        SecureField(
                            "Access token", text: $token,
                            prompt: Text(hasToken ? "Saved in the keychain" : "Required").foregroundStyle(.secondary)
                        )
                        .labelsHidden()
                    }
                }
            } header: {
                Text("Deploy")
            } footer: {
                Text(
                    "Shows whether the last deploy on the publish branch succeeded. The token is kept in the keychain.")
            }

            Section("Publishing") {
                LabeledContent("Publish branch", value: site.branch)
                LabeledContent("Drafts folder", value: site.prefix)
            }

            if let problem {
                Section { Text(problem).foregroundStyle(Palette.red) }
            }
        }
        .formStyle(.grouped)
        .navigationTitle("Settings")
        .toolbar {
            ToolbarItem(placement: .primaryAction) {
                Button(busy ? "Saving…" : "Save") { Task { await save() } }
                    .keyboardShortcut(.defaultAction)
                    .disabled(busy)
            }
        }
        .task {
            choice = site.deployHost ?? "none"
            project = site.deployProject ?? ""
            await refreshToken()
        }
    }

    private func refreshToken() async {
        if let host = DeployHost(rawValue: choice) {
            hasToken = await model.hasDeployToken(for: host)
        } else {
            hasToken = false
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.setDeploy(for: site, host: DeployHost(rawValue: choice), project: project, token: token)
            token = ""
            await refreshToken()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

#if os(iOS)
    /// The title of a page that the iPad's sidebar layout shows on its own: large and left-aligned (ADR 0107). Elsewhere
    /// the page keeps the site's title, which the overview sets.
    private struct SidebarPageTitle: ViewModifier {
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
