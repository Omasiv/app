import OmasivKit
import OmasivSync
import SwiftUI

extension Service {
    /// What the account is for, under the list.
    var about: String {
        switch self {
        case .bluesky:
            "For posting entries to Bluesky and publishing them with Standard.site. Bluesky asks you to sign in again after two weeks."
        case .fediverse: "Mastodon and compatible servers, for posting entries."
        case .storage: "S3-compatible storage for a site's images and files."
        case .micropub: "Sites that accept posts through Micropub."
        case .devto: "For posting entries to dev.to."
        }
    }

    var emptyText: String { self == .storage ? "No storage yet." : "No accounts yet." }
    var addTitle: String { self == .storage ? "Add storage" : "Add account" }

    var symbol: String {
        switch self {
        case .bluesky: "bubble.left.and.bubble.right"
        case .fediverse: "network"
        case .storage: "externaldrive"
        case .micropub: "square.and.pencil"
        case .devto: "curlybraces"
        }
    }
}

/// The accounts on one service, with the sites that use them (ADR 0128). The Mac and the iPad have the actions as buttons on
/// each row. The iPhone and every Duo posture open a page for each account.
struct ServicePage: View {
    let model: AppModel
    let service: Service
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var status = ServiceStatus()
    /// The page a button opens. Rows on the phone are links of their own.
    @State private var route: SettingsRoute?

    private var hasRowActions: Bool { layoutTarget == .mac || layoutTarget == .iPad }

    var body: some View {
        page
            .navigationTitle(service.title)
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .removeServiceConfirmation(model: model, status: status) {}
            .task(id: ServiceStatus.Inputs(model)) { await status.follow(model) }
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
        let rows = status.accounts(model, service: service).rows
        Section {
            if rows.isEmpty { Text(service.emptyText).foregroundStyle(Palette.muted) }
            ForEach(rows) { row in
                if hasRowActions {
                    RowWithActions {
                        ServiceAccountSummary(row: row)
                    } actions: {
                        ServiceAccountActions(row: row, open: { route = $0 }, remove: { status.leaving = row })
                    }
                } else {
                    NavigationLink(value: SettingsRoute.serviceAccount(row.id)) { ServiceAccountSummary(row: row) }
                }
            }
            Button(service.addTitle) { route = .addService(service) }
        } footer: {
            Text(service.about)
        }
        .listRowBackground(Palette.sunk)
    }
}

/// The phone's page for one account.
struct ServiceAccountPage: View {
    let model: AppModel
    let id: UUID
    @Environment(\.dismiss) private var dismiss
    @State private var status = ServiceStatus()
    @State private var route: SettingsRoute?

    private var row: ServiceAccounts.Row? {
        guard let account = model.services.first(where: { $0.id == id }),
            let service = Service(rawValue: account.service)
        else { return nil }
        return status.accounts(model, service: service).rows.first { $0.id == id }
    }

    var body: some View {
        page
            .navigationDestination(item: $route) { SettingsRouteView(model: model, route: $0) }
            .removeServiceConfirmation(model: model, status: status) { dismiss() }
            .task(id: ServiceStatus.Inputs(model)) { await status.follow(model) }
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
                    ServiceAccountSummary(row: row)
                    if !row.account.address.isEmpty {
                        LabeledContent(
                            row.service == .fediverse ? "Server" : "Endpoint", value: row.account.address)
                    }
                    if !row.account.region.isEmpty { LabeledContent("Region", value: row.account.region) }
                }
                .listRowBackground(Palette.sunk)
                Section {
                    ServiceAccountActions(row: row, open: { route = $0 }, remove: { status.leaving = row })
                }
                .listRowBackground(Palette.sunk)
            }
            .settingsForm()
            .navigationTitle(row.account.label)
            #if os(iOS)
                .navigationBarTitleDisplayMode(.inline)
            #endif
        } else {
            RemovedAccountView()
        }
    }
}

/// The account was removed on another device while its page was open.
struct RemovedAccountView: View {
    var body: some View {
        ContentUnavailableView("This account was removed", systemImage: "person.crop.circle.badge.xmark")
            .background(Palette.page.ignoresSafeArea())
    }
}

/// What this device knows about the accounts, and the removal the user has been asked to confirm.
@MainActor
@Observable
final class ServiceStatus {
    /// Nil until it has been read, so that no account first shows as missing.
    private var present: Set<UUID>?
    /// Nil until it has been read, and then every account warns about the other devices.
    private var shared: Set<UUID>?
    private var uses: [UUID: [String]]?
    private var sessionEnds: [UUID: Date] = [:]
    var leaving: ServiceAccounts.Row?
    var problem: String?

    func accounts(_ model: AppModel, service: Service) -> ServiceAccounts {
        let every = Set(model.services.map(\.id))
        return ServiceAccounts(
            service: service, accounts: model.services, uses: uses, present: present ?? every,
            shared: model.iCloudSync ? every : shared ?? every, sessionEnds: sessionEnds)
    }

    /// What the page shows depends on these. A change in any of them reads it again.
    struct Inputs: Equatable {
        let services: [SyncedServiceAccount]
        let sites: [Site]
        /// A fetch may bring new settings, so its end reads the sites again.
        let fetching: Set<UUID>
        let iCloudSync: Bool

        @MainActor
        init(_ model: AppModel) {
            services = model.services
            sites = model.sites
            fetching = model.fetching
            iCloudSync = model.iCloudSync
        }
    }

    /// Reads everything, and then looks for the missing keys until they are here or the page closes.
    func follow(_ model: AppModel, every interval: Duration = .seconds(5)) async {
        await readSecrets(model)
        let sites = await model.serviceUses()
        guard !Task.isCancelled else { return }
        uses = sites
        await model.lookForKeys(every: interval) {
            waitsForKey(model)
        } read: {
            await readSecrets(model)
        }
    }

    /// Whether iCloud Keychain may still bring a key. A Bluesky sign-in never leaves its device.
    private func waitsForKey(_ model: AppModel) -> Bool {
        guard let present else { return false }
        return model.services.contains { account in
            guard let service = Service(rawValue: account.service), service != .bluesky else { return false }
            return !present.contains(account.id)
        }
    }

    private func readSecrets(_ model: AppModel) async {
        var found: Set<UUID> = []
        var foundShared: Set<UUID> = []
        var ends: [UUID: Date] = [:]
        for account in model.services {
            if await model.hasSecret(for: account) { found.insert(account.id) }
            if await model.isServiceShared(account) { foundShared.insert(account.id) }
            ends[account.id] = await model.sessionEnd(of: account)
        }
        guard !Task.isCancelled else { return }
        present = found
        shared = foundShared
        sessionEnds = ends
    }

    func remove(_ row: ServiceAccounts.Row, model: AppModel) async -> Bool {
        problem = nil
        do {
            try await model.removeService(row.account)
            return true
        } catch {
            problem = AppModel.describe(error)
            return false
        }
    }
}

// MARK: - Parts

private struct ServiceAccountSummary: View {
    let row: ServiceAccounts.Row

    var body: some View {
        VStack(alignment: .leading, spacing: 2) {
            NameAndBadge(name: row.account.label, badge: row.badge, color: Palette.red)
            ForEach([row.uses, row.note].compactMap(\.self), id: \.self) { line in
                Text(line)
                    .font(.subheadline)
                    .foregroundStyle(Palette.muted)
            }
        }
        .accessibilityElement(children: .combine)
    }
}

private struct ServiceAccountActions: View {
    let row: ServiceAccounts.Row
    let open: (SettingsRoute) -> Void
    let remove: () -> Void

    var body: some View {
        Button(row.editTitle) { open(.editService(row.id)) }
            .accessibilityLabel("\(row.editTitle), \(row.account.label)")
        if row.service == .storage {
            Button("Test") { open(.testStorage(row.id)) }
                .accessibilityLabel("Test, \(row.account.label)")
        }
        Button(role: .destructive, action: remove) {
            Text(row.removeTitle).foregroundStyle(Palette.red)
        }
        .accessibilityLabel("\(row.removeTitle), \(row.account.label)")
    }
}

extension View {
    /// Asks before removing an account, and says what happens to the sites.
    @MainActor
    fileprivate func removeServiceConfirmation(
        model: AppModel, status: ServiceStatus, onRemoved: @escaping () -> Void
    ) -> some View {
        confirmationDialog(
            status.leaving.map {
                $0.service.usesBrowser ? "Sign out of \($0.account.label)?" : "Remove \($0.account.label)?"
            } ?? "",
            isPresented: Binding(get: { status.leaving != nil }, set: { if !$0 { status.leaving = nil } }),
            titleVisibility: .visible, presenting: status.leaving
        ) { row in
            Button(row.removeTitle, role: .destructive) {
                Task { if await status.remove(row, model: model) { onRemoved() } }
            }
            Button("Cancel", role: .cancel) {}
        } message: { row in
            Text(row.removeMessage)
        }
    }
}
