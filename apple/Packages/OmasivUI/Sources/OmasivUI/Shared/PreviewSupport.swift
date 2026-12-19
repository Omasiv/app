#if DEBUG
    import Foundation
    import OmasivKit
    import OmasivSync

    /// An app model for SwiftUI previews. It keeps everything in memory and makes no network calls.
    @MainActor
    enum PreviewSupport {
        static func model() -> AppModel {
            AppModel(
                dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(
                    "preview-\(UUID().uuidString)", isDirectory: true),
                credentials: MemoryCredentialStore(),
                signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                cloud: MemoryStateBacking(),
                namespace: "preview")
        }
    }
#endif
