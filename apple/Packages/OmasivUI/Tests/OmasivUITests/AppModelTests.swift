import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("App model")
@MainActor
struct AppModelTests {
    private func makeModel() -> AppModel {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        return AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
    }

    @Test func anEmptyDataFolderHasNoSitesAndIsLoaded() async {
        let model = makeModel()
        #expect(!model.loaded)
        await model.load()
        #expect(model.loaded)
        #expect(model.sites.isEmpty)
        #expect(model.problem == nil)
    }

    @Test func anAddressThatIsNotHTTPSIsRefusedBeforeAnyClone() async throws {
        let model = makeModel()
        await model.load()
        do {
            _ = try await model.addSite(url: "http://example.com/site.git", name: "", liveURL: "") { _ in }
            Issue.record("an http address was accepted")
        } catch let e as OmasivError {
            #expect(e.code == "invalid")
        }
        #expect(model.sites.isEmpty)
    }

    @Test func aBlankAddressIsRefused() async throws {
        let model = makeModel()
        await model.load()
        do {
            _ = try await model.addSite(url: "   ", name: "", liveURL: "") { _ in }
            Issue.record("a blank address was accepted")
        } catch let e as OmasivError {
            #expect(e.code == "invalid")
        }
    }

    @Test func aFailedAddIsLoggedAsAnAdd() async throws {
        let model = makeModel()
        await model.load()
        // Nothing listens on this port of the local machine, so the clone is refused at once.
        await #expect(throws: (any Error).self) {
            _ = try await model.addSite(url: "https://127.0.0.1:1/alice/blog.git", name: "", liveURL: "") { _ in }
        }
        #expect(model.activity.last?.action == .add)
        #expect(model.activity.last?.ok == false)
    }

    @Test func theDefaultNameIsTheRepositoryNameWithoutGit() throws {
        let url = try #require(URL(string: "https://github.com/alice/my-blog.git"))
        #expect(AppModel.defaultName(for: url) == "my-blog")
    }

    @Test func aCredentialIsKeptForItsHostAndRecordedAsAnAccount() async throws {
        let model = makeModel()
        await model.load()
        try await model.saveCredential(
            GitCredential(provider: "token", username: "alice", token: "t"), host: "git.example.com")
        #expect(try await model.credentials.load(host: "git.example.com")?.username == "alice")
        #expect(model.accounts.map(\.host) == ["git.example.com"])
    }

    @Test func aBadLiveAddressIsRefusedBeforeAnyClone() async throws {
        let model = makeModel()
        await model.load()
        do {
            _ = try await model.addSite(url: "https://github.com/alice/blog.git", name: "", liveURL: "blog.example.com")
            { _ in }
            Issue.record("a live address without a scheme was accepted")
        } catch let e as OmasivError {
            #expect(e.code == "invalid")
        }
    }
}

@Suite("Site health on this device")
@MainActor
struct SiteHealthModelTests {
    @Test func aSiteNotSetUpHereReportsWhy() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let legacy = Site(name: "blog", url: "https://github.com/a/blog.git")
        try SiteStore(file: dir.appendingPathComponent("shell/sites.json")).save([legacy])
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        // The site moves to the id derived from its repository (ADR 0109).
        let site = try #require(model.sites.first)
        #expect(site.id == SiteIdentity.id(url: legacy.url, branch: legacy.branch, prefix: legacy.prefix))
        await model.refreshHealth()
        guard case .unavailable(let reason) = model.health[site.id] else {
            Issue.record("a site with no clone reported counts")
            return
        }
        #expect(!reason.isEmpty)
    }
}

@Suite("Timed reads")
struct TimedReadTests {
    @Test func aSlowReadGivesTheFallbackInsteadOfWaiting() async {
        let value = await SiteHealthReader.race(.milliseconds(50), fallback: "late") {
            try? await Task.sleep(for: .seconds(5))
            return "done"
        }
        #expect(value == "late")
    }

    @Test func aFastReadGivesItsResult() async {
        let value = await SiteHealthReader.race(.seconds(5), fallback: "late") { "done" }
        #expect(value == "done")
    }
}

@Suite("Deploy settings")
@MainActor
struct DeploySettingsTests {
    @Test func aHostNeedsAProjectAndAFirstTokenToBeSaved() async throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let legacy = Site(name: "blog", url: "https://github.com/a/blog.git")
        try SiteStore(file: dir.appendingPathComponent("shell/sites.json")).save([legacy])
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        await model.load()
        let site = try #require(model.sites.first)
        do {
            try await model.setDeploy(for: site, host: .netlify, project: "", token: "t")
            Issue.record("a host with no project was saved")
        } catch let e as OmasivError {
            #expect(e.message.contains("site id"))
        }
        do {
            try await model.setDeploy(for: site, host: .netlify, project: "site-1", token: "")
            Issue.record("a host with no token was saved")
        } catch let e as OmasivError {
            #expect(e.message.contains("Netlify access token"))
        }
        #expect(await model.hasDeployToken(for: .netlify) == false)
        try await model.setDeploy(for: site, host: .netlify, project: "site-1", token: "t")
        #expect(await model.hasDeployToken(for: .netlify))
        #expect(model.sites.first?.deployProject == "site-1")
    }
}
