import OmasivKit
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
    case sync
    case signIn(SignInHost)
    case token
}

struct SettingsRouteView: View {
    let model: AppModel
    let route: SettingsRoute
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        switch route {
        case .accounts:
            AccountsPage(model: model)
        case .sync:
            SyncPage(model: model)
        case .signIn(let host):
            DeviceSignInView(model: model, host: host, onSignedIn: { dismiss() }, onCancel: { dismiss() })
                .navigationTitle("Sign In")
        case .token:
            TokenSignInView(model: model, onCancel: { dismiss() }) { _ in dismiss() }
                .navigationTitle("Access token")
        }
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
            Section {
                row(.accounts, title: "Accounts", symbol: "person.crop.circle", detail: accountsDetail)
                row(
                    .sync, title: "Sync & offline", symbol: "arrow.triangle.2.circlepath",
                    detail: model.iCloudSync ? "On" : "Off")
            }
        }
        .settingsList()
    }

    private var accountsDetail: String {
        model.accounts.first?.username ?? "None"
    }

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

struct AccountsPage: View {
    let model: AppModel

    var body: some View {
        #if os(macOS)
            Form {
                Section {
                    if model.accounts.isEmpty {
                        Text("No accounts are signed in.")
                            .foregroundStyle(Palette.muted)
                            .listRowBackground(Palette.sunk)
                    }
                    ForEach(model.accounts, id: \.host) { account in
                        LabeledContent {
                            Text(account.host)
                                .foregroundStyle(Palette.muted)
                        } label: {
                            Label(account.username, systemImage: "person.crop.circle")
                        }
                        .listRowBackground(Palette.sunk)
                    }
                } header: {
                    Text("Signed in")
                }
                Section {
                    ForEach(SignInHost.allCases, id: \.self) { host in
                        NavigationLink(value: SettingsRoute.signIn(host)) {
                            Text("Sign in with \(host.label)")
                        }
                        .listRowBackground(Palette.sunk)
                    }
                    NavigationLink(value: SettingsRoute.token) {
                        Text("Use an access token")
                    }
                    .listRowBackground(Palette.sunk)
                } header: {
                    Text("Add an account")
                } footer: {
                    Text("Accounts sync with iCloud when Sync sites and sign-ins is on.")
                }
            }
            .settingsForm()
            .navigationTitle("Accounts")
        #else
            List {
                Section {
                    ForEach(model.accounts, id: \.host) { account in
                        Label(account.username, systemImage: "person.crop.circle")
                            .listRowBackground(Palette.sunk)
                    }
                } header: {
                    Text("Signed in")
                }
                Section {
                    ForEach(SignInHost.allCases, id: \.self) { host in
                        NavigationLink(value: SettingsRoute.signIn(host)) {
                            Text("Sign in with \(host.label)")
                        }
                        .listRowBackground(Palette.sunk)
                    }
                    NavigationLink(value: SettingsRoute.token) {
                        Text("Use an access token")
                    }
                    .listRowBackground(Palette.sunk)
                } header: {
                    Text("Add an account")
                }
            }
            .settingsList()
            .navigationTitle("Accounts")
            .navigationBarTitleDisplayMode(.inline)
        #endif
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
                    Toggle(
                        "Sync sites and sign-ins with iCloud",
                        isOn: Binding(
                            get: { model.iCloudSync },
                            set: { on in Task { try? await model.setICloudSync(on) } }
                        )
                    )
                    .toggleStyle(.switch)
                    .listRowBackground(Palette.sunk)
                    LabeledContent("Last synced") {
                        Text(lastSyncedText)
                            .foregroundStyle(Palette.muted)
                    }
                    .listRowBackground(Palette.sunk)
                    LabeledContent("Sync now") {
                        SyncNowControl(model: model)
                    }
                    .listRowBackground(Palette.sunk)
                    if let problem = model.problem {
                        Text(problem)
                            .foregroundStyle(Palette.red)
                            .listRowBackground(Palette.sunk)
                    }
                } header: {
                    Text("Sync & offline")
                } footer: {
                    Text(
                        "Sites and sign-ins are shared with your other devices that use the same Apple ID. Turning this off keeps sign-ins that are already shared with them. Changes are kept on this device and sent when you sync or publish."
                    )
                }
            }
            .settingsForm()
            .navigationTitle("Sync & offline")
        #else
            List {
                Section {
                    Toggle(
                        "Sync sites and sign-ins with iCloud",
                        isOn: Binding(
                            get: { model.iCloudSync },
                            set: { on in Task { try? await model.setICloudSync(on) } }
                        )
                    )
                    .listRowBackground(Palette.sunk)
                    LabeledContent("Last synced") {
                        Text(lastSyncedText)
                    }
                    .listRowBackground(Palette.sunk)
                    SyncNowControl(model: model)
                        .listRowBackground(Palette.sunk)
                    if let problem = model.problem {
                        Text(problem)
                            .foregroundStyle(Palette.red)
                            .listRowBackground(Palette.sunk)
                    }
                } footer: {
                    Text(
                        "Sites and sign-ins are shared with your other devices that use the same Apple ID. Turning this off keeps sign-ins that are already shared with them. Changes are kept on this device and sent when you sync or publish."
                    )
                }
            }
            .settingsList()
            .navigationTitle("Sync & offline")
            .navigationBarTitleDisplayMode(.inline)
        #endif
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
    fileprivate func settingsList() -> some View {
        scrollContentBackground(.hidden)
            .background(Palette.page.ignoresSafeArea())
    }

    #if os(macOS)
        /// The Mac's settings are grouped forms, as System Settings lays them out (ADR 0115). The page takes the app's
        /// palette; the rows keep the form's grouping.
        fileprivate func settingsForm() -> some View {
            formStyle(.grouped)
                .scrollContentBackground(.hidden)
                .background(Palette.page.ignoresSafeArea())
        }

    #endif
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

    @ViewBuilder
    private var syncButton: some View {
        #if os(macOS)
            // The Mac's pill: glass where macOS 26 provides it (ADR 0115), a bordered capsule otherwise.
            let button = Button("Sync now") { Task { await model.refresh() } }
            if #available(macOS 26.0, *) {
                button.buttonStyle(.glass).buttonBorderShape(.capsule)
            } else {
                button.buttonStyle(.bordered).buttonBorderShape(.capsule)
            }
        #else
            // Touch targets keep the plain list button.
            Button("Sync now") { Task { await model.refresh() } }
        #endif
    }
}
