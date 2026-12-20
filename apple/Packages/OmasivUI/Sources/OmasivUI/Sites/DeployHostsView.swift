import OmasivKit
import OmasivSync
import SwiftUI

/// The deploy tokens of each host, with the sites that use them (ADR 0126). The Mac and the iPad have the actions as buttons
/// on each row. The iPhone and every Duo posture open a page for each token.
struct DeployHostsView: View {
    let model: AppModel
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var status = DeployTokenStatus()
    /// The page a button opens. Rows on the phone are links of their own.
    @State private var route: SettingsRoute?

    private var hasRowActions: Bool { layoutTarget == .mac || layoutTarget == .iPad }

    var body: some View {
        page
            .navigationTitle("Deploy hosts")
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .removeTokenConfirmation(model: model, status: status) {}
            .task(id: KeyInputs(records: model.deployTokens, iCloudSync: model.iCloudSync)) {
                await status.follow(model)
            }
    }

    @ViewBuilder
    private var page: some View {
        #if os(macOS)
            Form { sections }
                .settingsForm()
        #else
            List { sections }
                .settingsList()
                .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    @ViewBuilder
    private var sections: some View {
        if let problem = status.problem {
            Section { Text(problem).foregroundStyle(Palette.red) }
                .listRowBackground(Palette.sunk)
        }
        let hosts = status.tokens(model).sections
        ForEach(hosts) { section in
            Section {
                if section.rows.isEmpty {
                    Text("Not connected to \(section.host.title).")
                        .foregroundStyle(Palette.muted)
                }
                ForEach(section.rows) { row in
                    if hasRowActions {
                        RowWithActions {
                            DeployTokenSummary(row: row)
                        } actions: {
                            DeployTokenActions(row: row, open: { route = $0 }, remove: { status.leaving = row })
                        }
                    } else {
                        NavigationLink(value: SettingsRoute.deployToken(row.id)) { DeployTokenSummary(row: row) }
                    }
                }
                Button(section.rows.isEmpty ? "Connect \(section.host.title)" : "Add a token") {
                    route = .addDeployToken(section.host)
                }
                .accessibilityLabel(
                    section.rows.isEmpty ? "Connect \(section.host.title)" : "Add a \(section.host.title) token")
            } header: {
                Text(section.host.title)
            } footer: {
                if section.id == hosts.last?.id {
                    Text("Tokens the app reads deploy status with. Each site picks its project in its own settings.")
                }
            }
            .listRowBackground(Palette.sunk)
        }
    }
}

/// The phone's page for one token.
struct DeployTokenPage: View {
    let model: AppModel
    let id: UUID
    @Environment(\.dismiss) private var dismiss
    @State private var status = DeployTokenStatus()
    @State private var route: SettingsRoute?

    private var row: DeployTokens.Row? {
        status.tokens(model).sections.flatMap(\.rows).first { $0.id == id }
    }

    var body: some View {
        page
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .removeTokenConfirmation(model: model, status: status) { dismiss() }
            .task(id: KeyInputs(records: model.deployTokens, iCloudSync: model.iCloudSync)) {
                await status.follow(model)
            }
    }

    @ViewBuilder
    private var page: some View {
        if let row {
            Form {
                if let problem = status.problem {
                    Section { Text(problem).foregroundStyle(Palette.red) }
                        .listRowBackground(Palette.sunk)
                }
                Section {
                    DeployTokenSummary(row: row)
                    LabeledContent("Host", value: DeployHost(rawValue: row.token.host)?.title ?? row.token.host)
                    if !row.accounts.isEmpty { LabeledContent("Accounts", value: row.accounts) }
                }
                .listRowBackground(Palette.sunk)
                Section {
                    DeployTokenActions(row: row, open: { route = $0 }, remove: { status.leaving = row })
                }
                .listRowBackground(Palette.sunk)
            }
            .settingsForm()
            .navigationTitle(row.token.label)
            #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
            #endif
        } else {
            // The token was removed on another device while its page was open.
            ContentUnavailableView("This token was removed", systemImage: "paperplane")
                .background(Palette.page.ignoresSafeArea())
        }
    }
}

/// Which tokens this device has, and the removal the user has been asked to confirm.
@MainActor
@Observable
final class DeployTokenStatus {
    /// Nil until it has been read, so that no token first shows as missing.
    private var present: Set<UUID>?
    /// Nil until it has been read, and then every token warns about the other devices.
    private var shared: Set<UUID>?
    var leaving: DeployTokens.Row?
    var problem: String?

    func tokens(_ model: AppModel) -> DeployTokens {
        let every = Set(model.deployTokens.map(\.id))
        return DeployTokens(
            tokens: model.deployTokens, sites: model.sites, present: present ?? every,
            shared: model.iCloudSync ? every : shared ?? every)
    }

    /// Reads which tokens are here, and then looks for the missing ones until they are here or the page closes.
    func follow(_ model: AppModel, every interval: Duration = .seconds(5)) async {
        await read(model)
        await model.lookForKeys(every: interval) {
            present.map { here in model.deployTokens.contains { !here.contains($0.id) } } ?? false
        } read: {
            await read(model)
        }
    }

    private func read(_ model: AppModel) async {
        var found: Set<UUID> = []
        var foundShared: Set<UUID> = []
        for token in model.deployTokens {
            if await model.hasDeployToken(token) { found.insert(token.id) }
            if await model.isDeployTokenShared(token) { foundShared.insert(token.id) }
        }
        guard !Task.isCancelled else { return }
        present = found
        shared = foundShared
    }

    func remove(_ row: DeployTokens.Row, model: AppModel) async -> Bool {
        problem = nil
        do {
            try await model.removeDeployToken(row.token)
            return true
        } catch {
            problem = AppModel.describe(error)
            return false
        }
    }
}

// MARK: - Parts

private struct DeployTokenSummary: View {
    let row: DeployTokens.Row

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            NameAndBadge(
                name: row.token.label, badge: row.needsToken ? "Not on this device" : nil, color: Palette.red)
            Text(row.uses)
                .font(.subheadline)
                .foregroundStyle(Palette.muted)
        }
        .accessibilityElement(children: .combine)
    }
}

private struct DeployTokenActions: View {
    let row: DeployTokens.Row
    let open: (SettingsRoute) -> Void
    let remove: () -> Void

    var body: some View {
        Button("Replace token") { open(.replaceDeployToken(row.id)) }
            .accessibilityLabel("Replace token, \(row.token.label)")
        Button(role: .destructive, action: remove) {
            Text("Remove").foregroundStyle(Palette.red)
        }
        .accessibilityLabel("Remove, \(row.token.label)")
    }
}

extension View {
    /// Asks before removing a token, and says what happens to the sites.
    @MainActor
    fileprivate func removeTokenConfirmation(
        model: AppModel, status: DeployTokenStatus, onRemoved: @escaping () -> Void
    ) -> some View {
        confirmationDialog(
            "Remove \(status.leaving?.token.label ?? "the token")?",
            isPresented: Binding(get: { status.leaving != nil }, set: { if !$0 { status.leaving = nil } }),
            titleVisibility: .visible, presenting: status.leaving
        ) { row in
            Button("Remove", role: .destructive) {
                Task { if await status.remove(row, model: model) { onRemoved() } }
            }
            Button("Cancel", role: .cancel) {}
        } message: { row in
            Text(row.removeMessage)
        }
    }
}
