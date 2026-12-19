import Foundation
import Testing

@testable import OmasivKit

@Suite("Where secrets are kept")
struct CredentialTests {
    private let secret = GitCredential(provider: "bluesky", username: "meta", token: "t")

    /// A Bluesky session works for one device only, so the sync setting never moves it (ADR 0128).
    @Test func aSessionIsNeverShared() async throws {
        let store = MemoryCredentialStore()
        let (before, after, key) = (UUID(), UUID(), UUID())
        try await store.save(secret, key: GitCredential.key(session: before))
        try await store.save(secret, key: GitCredential.key(service: key))
        try await store.setSynchronizable(true)
        try await store.save(secret, key: GitCredential.key(session: after))
        #expect(try await !store.isShared(key: GitCredential.key(session: before)))
        #expect(try await !store.isShared(key: GitCredential.key(session: after)))
        #expect(try await store.isShared(key: GitCredential.key(service: key)))
    }

    @Test func onlyASessionIsForThisDevice() {
        let id = UUID()
        #expect(GitCredential.isDeviceOnly(key: GitCredential.key(session: id)))
        for key in [
            GitCredential.key(service: id), GitCredential.key(account: id), GitCredential.key(deployToken: id),
            "github.com",
        ] {
            #expect(!GitCredential.isDeviceOnly(key: key))
        }
    }
}
