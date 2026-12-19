import Foundation
import OmasivKit
import OmasivSync
import Testing
@testable import OmasivUI

/// A credential store whose iCloud Keychain step always fails, as the keychain did on the Mac (-50).
private actor FailingSignInStore: CredentialStore {
    func load(host: String) async throws -> GitCredential? { nil }
    func save(_ credential: GitCredential, host: String) async throws {}
    func remove(host: String) async throws {}
    func setSynchronizable(_ on: Bool) async throws {
        throw OmasivError(code: "keychain", message: "the keychain could not sync the sign-ins (-50)")
    }
}

@Suite("Sign-in sync is a note, not a failure")
@MainActor
struct SignInSyncNoteTests {
    @Test func aFailedSignInSyncDoesNotStopSitesSyncing() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(dataDir: dir, credentials: FailingSignInStore(),
                             signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                             cloud: MemoryStateBacking(), namespace: "test")
        await model.load()

        try await model.setICloudSync(true)

        #expect(model.iCloudSync)
        #expect(model.problem == nil)
        #expect(model.signInNote != nil)
    }
}
