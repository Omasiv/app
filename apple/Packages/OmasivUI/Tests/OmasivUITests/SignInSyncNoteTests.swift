import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

/// A credential store whose iCloud Keychain step always fails, as the keychain did on the Mac (-50).
private actor FailingSignInStore: CredentialStore {
    private var fails = true
    func recover() { fails = false }
    func load(key: String) async throws -> GitCredential? { nil }
    func save(_ credential: GitCredential, key: String) async throws {}
    func remove(key: String) async throws {}
    func isShared(key: String) async throws -> Bool { false }
    func setSynchronizable(_ on: Bool) async throws {
        if fails { throw OmasivError(code: "keychain", message: "the keychain could not sync the sign-ins (-50)") }
    }
}

@Suite("Sign-in sync is a note, not a failure")
@MainActor
struct SignInSyncNoteTests {
    @Test func aFailedSignInSyncDoesNotStopSitesSyncing() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let model = AppModel(
            dataDir: dir, credentials: FailingSignInStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()

        try await model.setICloudSync(true)

        #expect(model.iCloudSync)
        #expect(model.problem == nil)
        #expect(model.signInNote != nil)
    }

    /// The note's button (ADR 0270).
    @Test func tryAgainKeepsTheNoteUntilTheSignInsMove() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let store = FailingSignInStore()
        let model = AppModel(
            dataDir: dir, credentials: store, signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        try await model.setICloudSync(true)

        await model.shareSignInsAgain()
        #expect(model.signInNote != nil)

        await store.recover()
        await model.shareSignInsAgain()
        #expect(model.signInNote == nil)
    }
}
