import OmasivKit
import OmasivSync
import OmasivUI
import SwiftUI

/// The app's root. It opens the data folder and the credential store, then shows the first screen.
struct ContentView: View {
    @State private var model: AppModel?
    @State private var startupProblem: String?

    var body: some View {
        Group {
            if let model {
                OmasivRootView(model: model)
            } else if let startupProblem {
                ContentUnavailableView("Omasiv could not start", systemImage: "exclamationmark.triangle",
                                       description: Text(startupProblem))
            } else {
                ProgressView()
            }
        }
        .task { start() }
    }

    private func start() {
        guard model == nil else { return }
        do {
            let dir = try OmasivPaths.dataDirectory()
            #if DEBUG
            let namespace = "dev"
            #else
            let namespace = ""
            #endif
            let cloud = UbiquitousKeyValueBacking()
            let app = AppModel(
                dataDir: dir,
                credentials: KeychainCredentialStore(service: "app.omasiv.git" + (namespace.isEmpty ? "" : ".\(namespace)")),
                signIn: SignInClient(gitHubClientID: SignInConfig.githubClientID, gitLabClientID: SignInConfig.gitlabClientID),
                cloud: cloud,
                namespace: namespace,
                githubAppSlug: SignInConfig.githubAppSlug)
            app.observeCloudChanges(in: cloud)
            Task {
                await app.load()
                #if DEBUG
                // Run once with --reset-dev-data to clear the dev sites (ADR 0097, 0099).
                if CommandLine.arguments.contains("--reset-dev-data") {
                    try? await app.resetDevData()
                }
                #endif
            }
            model = app
        } catch {
            startupProblem = error.localizedDescription
        }
    }
}
