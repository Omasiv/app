import OmasivInbox
import OmasivKit
import OmasivSync
import OmasivUI
import SwiftUI

/// The app's root. It opens the data folder and the credential store, then shows the first screen.
struct ContentView: View {
    @State private var model: AppModel?
    @State private var startupProblem: String?
    #if os(macOS)
    /// The Mac's one window takes the same model again after it was closed.
    private static var running: AppModel?
    #endif

    var body: some View {
        Group {
            if let model {
                OmasivRootView(model: model)
            } else if let startupProblem {
                ContentUnavailableView("Omasiv could not start", systemImage: "exclamationmark.triangle",
                                       description: Text(startupProblem))
            } else {
                LaunchLoader()
            }
        }
        .task { start() }
    }

    private func start() {
        guard model == nil else { return }
        #if os(macOS)
        if let running = Self.running {
            model = running
            return
        }
        #endif
        do {
            let dir = try OmasivPaths.dataDirectory()
            #if DEBUG
            let namespace = "dev"
            #else
            let namespace = ""
            #endif
            // Sites sync through CloudKit (ADR 0122). The key-value store is read once, to bring the old list over.
            let cloud = CloudKitStateBacking()
            let app = AppModel(
                dataDir: dir,
                credentials: KeychainCredentialStore(service: "app.omasiv.git" + (namespace.isEmpty ? "" : ".\(namespace)")),
                signIn: SignInClient(gitHubClientID: SignInConfig.githubClientID, gitLabClientID: SignInConfig.gitlabClientID),
                cloud: cloud,
                legacyKeyValues: UbiquitousKeyValueBacking(),
                namespace: namespace,
                githubAppSlug: SignInConfig.githubAppSlug,
                crossPosts: CloudKitCrossPostRecords(namespace: namespace),
                shareInbox: ShareInbox.shared())
            // A CloudKit push means another device changed the state: merge and publish it (ADR 0122).
            CloudChanges.handler = { await app.refresh() }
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
            #if os(macOS)
            Self.running = app
            #endif
        } catch {
            startupProblem = error.localizedDescription
        }
    }
}
