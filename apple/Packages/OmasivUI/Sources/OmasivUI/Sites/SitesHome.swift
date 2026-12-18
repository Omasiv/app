import OmasivKit
import SwiftUI

/// The app's main screen: a sidebar of destinations, and the selected destination in the detail column. Adding a site
/// and signing in are here, so they work from every destination (Mac, iPad and iPhone).
public struct SitesHome: View {
    /// The destinations in the sidebar. More are added here as they are built.
    enum Destination: Hashable {
        case sites
        case site(UUID)
    }

    let model: AppModel

    @State private var selection: Destination? = .sites
    @State private var adding = false
    @State private var signingIn: SignInHost?
    @State private var tokenSignIn = false

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        NavigationSplitView {
            List(selection: $selection) {
                Section {
                    Label("All sites", systemImage: "square.stack")
                        .tag(Destination.sites)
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
        } detail: {
            detail
        }
        .sheet(isPresented: $adding) {
            NavigationStack {
                AddSiteView(model: model, onAdded: { adding = false })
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
