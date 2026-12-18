import OmasivKit
import SwiftUI

/// The sites on this device. Opening one shows its details.
public struct SiteListView: View {
    let model: AppModel

    @State private var adding = false
    @State private var signingIn: SignInHost?
    @State private var tokenSignIn = false

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        NavigationStack {
            List(model.sites) { site in
                NavigationLink(value: site) {
                    VStack(alignment: .leading, spacing: 2) {
                        Text(site.name)
                        Text(site.host.isEmpty ? site.url : site.host)
                            .font(.caption)
                            .foregroundStyle(.secondary)
                    }
                }
            }
            .navigationTitle("Sites")
            .navigationDestination(for: Site.self) { site in
                SiteDetailView(model: model, site: site)
            }
            .toolbar {
                ToolbarItem(placement: .primaryAction) {
                    Button("Add site", systemImage: "plus") { adding = true }
                }
                ToolbarItem {
                    Menu("Accounts", systemImage: "person.crop.circle") {
                        ForEach(SignInHost.allCases, id: \.self) { host in
                            Button("Sign in with \(host.label)") { signingIn = host }
                        }
                        Button("Use an access token") { tokenSignIn = true }
                    }
                }
            }
            .sheet(isPresented: $adding) {
                NavigationStack { AddSiteView(model: model) }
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
    }
}
