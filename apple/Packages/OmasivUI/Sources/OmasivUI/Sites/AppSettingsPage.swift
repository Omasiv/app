import OmasivKit
import OmasivSync
import SwiftUI

/// The app's settings for this device and the user (ADR 0113). The root lists the groups as rows, as the React Native
/// app does; each row opens its own page. The registry decides whether the page sits beside the list.
public struct AppSettingsPage: View {
    let model: AppModel
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.inSplitColumn) private var inSplitColumn
    @State private var isLandscape = false
    @State private var path: [SettingsRoute] = []
    @State private var selected: SettingsRoute = .accounts

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        // A page already in a split view's detail column (the Mac's and iPad's sidebar) is one column (ADR 0111, 0113).
        let shape =
            inSplitColumn
            ? .single
            : SettingsLayouts.registry.shape(for: .root, target: layoutTarget, isLandscape: isLandscape) ?? .single
        AdaptiveScreen(shape: shape) {
            if case .split = shape {
                SettingsRootList(model: model, showsTitle: true, selected: selected) { selected = $0 }
            } else {
                NavigationStack(path: $path) {
                    SettingsRootList(model: model, showsTitle: false, selected: nil) { path.append($0) }
                        .navigationTitle("Settings")
                        .navigationDestination(for: SettingsRoute.self) { SettingsRouteView(model: model, route: $0) }
                }
            }
        } secondary: {
            if case .split = shape {
                NavigationStack {
                    SettingsRouteView(model: model, route: selected)
                        .navigationDestination(for: SettingsRoute.self) { SettingsRouteView(model: model, route: $0) }
                }
            }
        }
        .background(Palette.page.ignoresSafeArea())
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size) { isLandscape = proxy.size.width > proxy.size.height }
            }
        }
    }
}

/// Where a settings row leads. Sign-in is a page too, so it comes back to the page it was opened from.
enum SettingsRoute: Hashable {
    case accounts
    /// One account's page, on the phone.
    case account(UUID)
    /// One account's identity, on the Mac and the iPad.
    case identity(UUID)
    case sync
    /// `again` is the account the sign-in is meant to renew.
    case signIn(SignInHost, again: UUID?)
    case token(replacing: UUID?)
    case deployHosts
    /// One deploy token's page, on the phone.
    case deployToken(UUID)
    case addDeployToken(DeployHost)
    case replaceDeployToken(UUID)
    /// The accounts on one service (ADR 0128).
    case service(Service)
    /// One service account's page, on the phone.
    case serviceAccount(UUID)
    case addService(Service)
    case editService(UUID)
    case testStorage(UUID)
    case appearance
    case about
}

struct SettingsRouteView: View {
    let model: AppModel
    let route: SettingsRoute
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        switch route {
        case .accounts:
            GitAccountsView(model: model)
        case .account(let id):
            GitAccountPage(model: model, id: id)
        case .identity(let id):
            IdentityPage(model: model, id: id)
        case .sync:
            SyncPage(model: model)
        case .signIn(let host, let again):
            DeviceSignInView(
                model: model, host: host,
                onSignedIn: { got in
                    if let wanted = account(again) { model.noteSignIn(wanted: wanted, got: got) }
                    dismiss()
                }, onCancel: { dismiss() }
            )
            .navigationTitle("Sign In")
        case .token(let replacing):
            TokenSignInView(model: model, replacing: account(replacing), onCancel: { dismiss() }) { _ in dismiss() }
                .navigationTitle("Access token")
        case .deployHosts:
            DeployHostsView(model: model)
        case .appearance:
            AppearancePage(model: model)
        case .about:
            AboutPage()
        case .deployToken(let id):
            DeployTokenPage(model: model, id: id)
        case .addDeployToken(let host):
            DeployTokenForm(model: model, host: host) { _ in dismiss() }
        case .replaceDeployToken(let id):
            if let token = model.deployTokens.first(where: { $0.id == id }),
                let host = DeployHost(rawValue: token.host)
            {
                DeployTokenForm(model: model, host: host, replacing: token) { _ in dismiss() }
            } else {
                ContentUnavailableView("This token was removed", systemImage: "paperplane")
            }
        case .service(let service):
            ServicePage(model: model, service: service)
                // Each service's page reads its own accounts, also when the sidebar goes from one to the next.
                .id(service)
        case .serviceAccount(let id):
            ServiceAccountPage(model: model, id: id)
        case .addService(let service):
            ServiceForm(model: model, service: service) { dismiss() }
        case .editService(let id):
            if let account = serviceAccount(id), let service = Service(rawValue: account.service) {
                ServiceForm(model: model, service: service, changing: account) { dismiss() }
            } else {
                RemovedAccountView()
            }
        case .testStorage(let id):
            if let storage = serviceAccount(id) {
                StorageTestView(model: model, storage: storage)
            } else {
                RemovedAccountView()
            }
        }
    }

    private func serviceAccount(_ id: UUID) -> SyncedServiceAccount? {
        model.services.first { $0.id == id }
    }

    private func account(_ id: UUID?) -> SyncedAccount? {
        model.accounts.first { $0.id == id }
    }
}

/// The card of rows at the top level. Each row shows its state in one line.
struct SettingsRootList: View {
    let model: AppModel
    let showsTitle: Bool
    /// The page open beside the list, marked as selected (Apple's Settings marks it the same way).
    let selected: SettingsRoute?
    let open: (SettingsRoute) -> Void

    var body: some View {
        List {
            if showsTitle {
                Text("Settings")
                    .font(.title.bold())
                    .listRowBackground(Color.clear)
            }
            ForEach(SettingsMenu.groups) { group in
                Section(group.title) {
                    ForEach(group.items) { item in
                        row(item.route, title: item.title, symbol: item.symbol, detail: detail(of: item.route))
                    }
                }
            }
        }
        .settingsList()
    }

    private func detail(of route: SettingsRoute) -> String {
        switch route {
        case .accounts: count(model.accounts.count)
        case .deployHosts: count(model.deployTokens.count)
        case .service(let service): count(model.services.count { $0.service == service.rawValue })
        case .appearance: model.appearance.palette.title
        case .sync: model.iCloudSync ? "On" : "Off"
        case .about: AppVersion.current
        default: ""
        }
    }

    private func count(_ number: Int) -> String { number == 0 ? "None" : String(number) }

    private func row(_ route: SettingsRoute, title: String, symbol: String, detail: String) -> some View {
        let isSelected = route == selected
        return Button {
            open(route)
        } label: {
            HStack {
                Label(title, systemImage: symbol)
                Spacer()
                Text(detail)
                    .foregroundStyle(Palette.muted)
                Image(systemName: "chevron.right")
                    .font(.footnote.weight(.semibold))
                    .foregroundStyle(Palette.muted)
            }
            .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
        .listRowBackground(isSelected ? Palette.accent.opacity(0.22) : Palette.sunk)
        .accessibilityAddTraits(isSelected ? .isSelected : [])
    }
}

/// Whether this device syncs through iCloud, and what the last merge did (ADR 0110, 0112). Changes are saved on the device
/// first and sent when the user syncs or publishes; nothing is queued while offline.
struct SyncPage: View {
    let model: AppModel

    var body: some View {
        #if os(macOS)
            Form {
                Section {
                    syncRows
                } header: {
                    Text("Sync & offline")
                } footer: {
                    Text(syncFooterText)
                }
            }
            .settingsForm()
            .navigationTitle("Sync & offline")
        #else
            List {
                Section {
                    syncRows
                } footer: {
                    Text(syncFooterText)
                }
            }
            .settingsList()
            .navigationTitle("Sync & offline")
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    /// The rows both platforms share. The Mac labels the sync button's row and mutes the date; touch targets do neither.
    @ViewBuilder
    private var syncRows: some View {
        Toggle("Sync sites and sign-ins with iCloud", isOn: iCloudBinding(model))
            .toggleStyle(.switch)
            .listRowBackground(Palette.sunk)
        LabeledContent("Last synced") {
            #if os(macOS)
                Text(lastSyncedText)
                    .foregroundStyle(Palette.muted)
            #else
                Text(lastSyncedText)
            #endif
        }
        .listRowBackground(Palette.sunk)
        #if os(macOS)
            LabeledContent("Sync now") {
                SyncNowControl(model: model)
            }
            .listRowBackground(Palette.sunk)
        #else
            SyncNowControl(model: model)
                .listRowBackground(Palette.sunk)
        #endif
        if let problem = model.problem {
            Text(problem)
                .foregroundStyle(Palette.red)
                .listRowBackground(Palette.sunk)
        }
    }

    private func iCloudBinding(_ model: AppModel) -> Binding<Bool> {
        Binding(
            get: { model.iCloudSync },
            set: { on in Task { try? await model.setICloudSync(on) } }
        )
    }

    private var syncFooterText: String {
        "Sites and sign-ins are shared with your other devices that use the same Apple ID. Turning this off keeps sign-ins that are already shared with them. Changes are kept on this device and sent when you sync or publish."
    }

    private var lastSyncedText: String {
        if let date = model.lastSynced {
            return date.formatted(date: .abbreviated, time: .shortened)
        }
        return model.iCloudSync ? "Not yet" : "Off on this device"
    }
}

extension View {
    /// The iPhone and iPad settings lists take the app's palette: the page behind, and the rows on `Palette.sunk` (ADR 0113).
    func settingsList() -> some View {
        scrollContentBackground(.hidden)
            .background(Palette.page.ignoresSafeArea())
    }

    /// A settings form: grouped, as System Settings lays it out (ADR 0115), on the app's palette. On the Mac its buttons are
    /// pills unless they say otherwise.
    func settingsForm() -> some View {
        formStyle(.grouped)
            .rowActionStyle()
            .scrollContentBackground(.hidden)
            .background(Palette.page.ignoresSafeArea())
    }
}

/// The "Sync now" action on the Sync & offline page. While a sync runs it shows a spinner and the word "Syncing", in
/// place of the button, so the user can see the sync has started and that it has not hung (ADR 0122).
struct SyncNowControl: View {
    let model: AppModel

    var body: some View {
        HStack(spacing: 8) {
            if model.isSyncing {
                ProgressView()
                    .controlSize(.small)
                Text("Syncing")
                    .foregroundStyle(Palette.muted)
            } else {
                syncButton
            }
        }
        .disabled(!model.iCloudSync)
        .animation(.default, value: model.isSyncing)
    }

    private var syncButton: some View {
        Button("Sync now") { Task { await model.refresh() } }
            .rowActionStyle()
    }
}
