import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private let past = Date(timeIntervalSince1970: 1_000)

/// iCloud Keychain says nothing when a key arrives, so an open page looks for the ones it misses.
@Suite("A key that arrives while its page is open")
@MainActor
struct LateKeyTests {
    // No sign-in host, so that nobody is asked about the account over the network.
    private let account = SyncedAccount(host: "git.example.com", provider: "token", username: "sid", updatedAt: past)
    private let token = SyncedDeployToken(id: UUID(), host: "netlify", label: "Netlify", updatedAt: past)
    private let secret = GitCredential(provider: "token", username: "sid", token: "t")

    private func launch(_ device: Device, syncs: Bool = true) async throws -> AppModel {
        try device.seed(DeviceState(accounts: [account], deployTokens: [token]), syncs: syncs)
        return await device.launch()
    }

    private func needsSignIn(_ status: GitAccountStatus, _ model: AppModel) -> Bool {
        status.rows(model).first?.state == .missing
    }

    private func needsToken(_ status: DeployTokenStatus, _ model: AppModel) -> Bool {
        status.tokens(model).sections.flatMap(\.rows).first?.needsToken == true
    }

    @Test(.timeLimit(.minutes(1))) func aGitSignInIsFound() async throws {
        let device = Device()
        let model = try await launch(device)
        let status = GitAccountStatus()
        let open = Task { await status.follow(model, every: .milliseconds(10)) }
        while !needsSignIn(status, model) { await Task.yield() }
        try await device.store.save(secret, key: GitCredential.key(account: account.id))
        await open.value
        #expect(!needsSignIn(status, model))
    }

    @Test(.timeLimit(.minutes(1))) func aDeployTokenIsFound() async throws {
        let device = Device()
        let model = try await launch(device)
        let status = DeployTokenStatus()
        let open = Task { await status.follow(model, every: .milliseconds(10)) }
        while !needsToken(status, model) { await Task.yield() }
        try await device.store.save(secret, key: GitCredential.key(deployToken: token.id))
        await open.value
        #expect(!needsToken(status, model))
    }

    @Test(.timeLimit(.minutes(1))) func nothingIsWaitedForWithSyncOff() async throws {
        let model = try await launch(Device(), syncs: false)
        let (git, deploy) = (GitAccountStatus(), DeployTokenStatus())
        await git.follow(model, every: .milliseconds(10))
        await deploy.follow(model, every: .milliseconds(10))
        #expect(needsSignIn(git, model))
        #expect(needsToken(deploy, model))
    }
}
