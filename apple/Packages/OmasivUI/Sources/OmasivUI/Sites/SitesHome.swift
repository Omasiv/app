import OmasivKit
import SwiftUI

/// The app's main screen: a sidebar of destinations, and the selected destination in the detail column. Adding a site
/// and signing in are here, so they work from every destination (Mac, iPad and iPhone).
public struct SitesHome: View {
    /// The destinations in the sidebar. More are added here as they are built.
    enum Destination: Hashable {
        case sites
        case activity
        case site(UUID)
    }

    let model: AppModel

    @State private var selection: Destination? = .sites
    @State private var adding = false
    @State private var signingIn: SignInHost?
    @State private var tokenSignIn = false
    /// The width of the whole window, which the sidebar's percentages are taken from.
    @State private var windowWidth: CGFloat = 1000

    /// The sidebar's width: a share of the window, held between point limits.
    static let sidebarMinimum: CGFloat = 200
    static let sidebarMaximumPoints: CGFloat = 380
    static let sidebarIdealShare: CGFloat = 0.22
    static let sidebarIdealCap: CGFloat = 320
    static let sidebarMaximumShare: CGFloat = 0.35

    static func sidebarWidths(window: CGFloat) -> (ideal: CGFloat, max: CGFloat) {
        let ideal = min(max(window * sidebarIdealShare, sidebarMinimum), sidebarIdealCap)
        let maximum = min(window * sidebarMaximumShare, sidebarMaximumPoints)
        return (ideal, max(maximum, sidebarMinimum))
    }

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        NavigationSplitView {
            List(selection: $selection) {
                Section {
                    Label("All sites", systemImage: "square.stack")
                        .tag(Destination.sites)
                    Label("Activity", systemImage: "clock.arrow.circlepath")
                        .tag(Destination.activity)
                }
                Section("Sites") {
                    ForEach(model.sites) { site in
                        Label {
                            Text(site.name)
                        } icon: {
                            SiteBadge(name: site.name, size: 20)
                        }
                        .tag(Destination.site(site.id))
                    }
                }
                Section {
                    Button { adding = true } label: {
                        Label("Add site", systemImage: "plus")
                    }
                    .buttonStyle(.borderless)
                }
            }
            .navigationTitle("Omasiv")
            .safeAreaInset(edge: .bottom) {
                accountMenu
                    .padding()
                    .frame(maxWidth: .infinity, alignment: .leading)
            }
            .navigationSplitViewColumnWidth(
                min: Self.sidebarMinimum,
                ideal: Self.sidebarWidths(window: windowWidth).ideal,
                max: Self.sidebarWidths(window: windowWidth).max)
        } detail: {
            detail
        }
        .background {
            GeometryReader { proxy in
                Color.clear.task(id: proxy.size.width) { windowWidth = proxy.size.width }
            }
        }
        .sheet(isPresented: $adding) {
            NavigationStack {
                AddSiteView(model: model, onAdded: { adding = false }, onCancel: { adding = false })
            }
        }
        .sheet(item: $signingIn) { host in
            NavigationStack {
                DeviceSignInView(model: model, host: host, onSignedIn: { signingIn = nil }, onCancel: { signingIn = nil })
                    .navigationTitle("Sign In")
            }
        }
        .sheet(isPresented: $tokenSignIn) {
            NavigationStack {
                TokenSignInView(model: model) { _ in tokenSignIn = false }
                    .navigationTitle("Access token")
            }
        }
    }

    @ViewBuilder
    private var detail: some View {
        switch selection ?? .sites {
        case .sites:
            NavigationStack {
                SiteListView(model: model, onAdd: { adding = true })
            }
        case .activity:
            NavigationStack {
                ActivityView(model: model)
            }
        case .site(let id):
            if let site = model.sites.first(where: { $0.id == id }) {
                NavigationStack {
                    SiteDetailView(model: model, site: site)
                }
            }
        }
    }

    private var accountMenu: some View {
        let name = model.accounts.first?.username ?? "Accounts"
        return Menu {
            ForEach(SignInHost.allCases, id: \.self) { host in
                Button("Sign in with \(host.label)") { signingIn = host }
            }
            Button("Use an access token") { tokenSignIn = true }
        } label: {
            HStack(spacing: 8) {
                SiteBadge(name: name, size: 24)
                Text(name)
            }
        }
        .menuStyle(.borderlessButton)
    }
}
