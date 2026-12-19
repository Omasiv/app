import Foundation
import Testing

@testable import OmasivKit

/// Counts the refreshes, and can be made to fail. Each one takes a moment, so that calls can overlap.
private actor FakeHost {
    private(set) var refreshes = 0
    private var failing = false

    func fail(_ on: Bool) { failing = on }

    func refresh(_ credential: GitCredential) async throws -> GitCredential {
        refreshes += 1
        try await Task.sleep(for: .milliseconds(30))
        if failing { throw OmasivError(code: "auth", message: "the refresh token was used") }
        var next = credential
        next.token = "new"
        next.refresh = "r2"
        next.expiresAt = Date().addingTimeInterval(3600)
        return next
    }
}

@Suite("Token keeper")
struct TokenKeeperTests {
    private let id = UUID()
    private let store = MemoryCredentialStore()
    private let host = FakeHost()

    private var keeper: TokenKeeper {
        let host = host
        return TokenKeeper(credentials: store) { try await host.refresh($0) }
    }

    private func save(expiresIn seconds: TimeInterval?, refresh: String = "r1", provider: String = "github")
        async throws
    {
        try await store.save(
            GitCredential(
                provider: provider, username: "alice", token: "old", refresh: refresh,
                expiresAt: seconds.map { Date().addingTimeInterval($0) }),
            key: GitCredential.key(account: id))
    }

    @Test func aTokenAboutToExpireIsRefreshedAndSaved() async throws {
        try await save(expiresIn: 60)
        #expect(try await keeper.credential(for: id)?.token == "new")
        #expect(try await store.load(key: GitCredential.key(account: id))?.refresh == "r2")
    }

    @Test func aTokenWithTimeLeftIsUsedAsItIs() async throws {
        try await save(expiresIn: 3600)
        #expect(try await keeper.credential(for: id)?.token == "old")
        #expect(await host.refreshes == 0)
    }

    @Test func callsAtTheSameTimeRefreshOnce() async throws {
        try await save(expiresIn: 60)
        let keeper = keeper
        let tokens = try await withThrowingTaskGroup(of: String?.self) { group in
            for _ in 0..<20 { group.addTask { try await keeper.credential(for: id)?.token } }
            return try await group.reduce(into: []) { $0.append($1) }
        }
        #expect(tokens == Array(repeating: "new", count: 20))
        #expect(await host.refreshes == 1)
    }

    @Test func aFailedRefreshKeepsTheSignInAndIsTriedAgain() async throws {
        try await save(expiresIn: 60)
        let keeper = keeper
        await host.fail(true)
        await #expect(throws: OmasivError.self) { _ = try await keeper.credential(for: id) }
        #expect(try await store.load(key: GitCredential.key(account: id))?.token == "old")
        await host.fail(false)
        #expect(try await keeper.credential(for: id)?.token == "new")
    }

    @Test func aPastedTokenIsNeverRefreshed() async throws {
        try await save(expiresIn: nil, refresh: "", provider: "token")
        #expect(try await keeper.credential(for: id)?.token == "old")
        #expect(await host.refreshes == 0)
    }

    /// Starts a refresh and returns once the host has been asked, while its answer is still on the way.
    private func startRefresh(_ keeper: TokenKeeper) async throws -> Task<GitCredential?, Error> {
        try await save(expiresIn: 60)
        let reading = Task { [id] in try await keeper.credential(for: id) }
        while await host.refreshes == 0 { await Task.yield() }
        return reading
    }

    @Test func signingOutDuringARefreshLeavesNoToken() async throws {
        let keeper = keeper
        let reading = try await startRefresh(keeper)
        try await keeper.remove(for: id)
        #expect(try await reading.value == nil)
        #expect(try await store.load(key: GitCredential.key(account: id)) == nil)
    }

    @Test func signingInAgainDuringARefreshKeepsTheNewSignIn() async throws {
        let keeper = keeper
        let reading = try await startRefresh(keeper)
        let again = GitCredential(provider: "github", username: "alice", token: "again")
        try await keeper.save(again, for: id)
        #expect(try await keeper.credential(for: id) == again)
        #expect(try await reading.value == again)
        #expect(try await store.load(key: GitCredential.key(account: id)) == again)
    }

    @Test func aSignInRemovedByAnotherDeviceDuringARefreshStaysRemoved() async throws {
        let reading = try await startRefresh(keeper)
        try await store.remove(key: GitCredential.key(account: id))
        #expect(try await reading.value == nil)
        #expect(try await store.load(key: GitCredential.key(account: id)) == nil)
    }

    @Test func anAccountWithNoTokenGivesNone() async throws {
        #expect(try await keeper.credential(for: UUID()) == nil)
    }
}

@Suite("Checking an account")
struct AccountCheckTests {
    @Test func aPastedTokenOrAMissingOneIsNotChecked() async throws {
        let store = MemoryCredentialStore()
        let client = SiteClient(
            dataDir: FileManager.default.temporaryDirectory, credentials: store,
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        #expect(await client.check(UUID(), provider: "token") == .unknown)
        #expect(await client.check(UUID(), provider: "github") == .unknown)
    }
}
