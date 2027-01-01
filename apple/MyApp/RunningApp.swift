import Foundation
import OmasivInbox
import OmasivKit
import OmasivSync
import OmasivUI

/// The app's one model, for every window and for a start in the background, which may have no window (ADR 0259).
@MainActor
enum RunningApp {
    private static var running: AppModel?

    static var isRunning: Bool { running != nil }

    /// Opens the data folder and the credential store the first time, and starts reading the sites. After a failure the next
    /// call tries again.
    static func model() throws -> AppModel {
        if let running { return running }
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
            crossPosts: CloudKitRecords(.crossPosts, namespace: namespace),
            readMarks: CloudKitRecords(.readMarks, namespace: namespace),
            notifier: SystemNotifier.shared,
            shareInbox: ShareInbox.shared(), fileInbox: FileInbox.shared(),
            spotlight: SystemSpotlight.make(),
            widgets: SystemWidgets(), widgetStore: WidgetStore.shared())
        running = app
        #if os(macOS)
        app.startCapturing()
        #endif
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
        return app
    }
}
