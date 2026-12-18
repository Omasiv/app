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
        return AppModel(dataDir: dir, credentials: MemoryCredentialStore(),
                        signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
                        cloud: MemoryKeyValueBacking(), namespace: "test")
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

    @Test func theDefaultNameIsTheRepositoryNameWithoutGit() throws {
        let url = try #require(URL(string: "https://github.com/alice/my-blog.git"))
        #expect(AppModel.defaultName(for: url) == "my-blog")
    }

    @Test func aCredentialIsKeptForItsHostAndRecordedAsAnAccount() async throws {
        let model = makeModel()
        await model.load()
        try await model.saveCredential(GitCredential(provider: "token", username: "alice", token: "t"), host: "git.example.com")
        #expect(try await model.credentials.load(host: "git.example.com")?.username == "alice")
        #expect(model.accounts.map(\.host) == ["git.example.com"])
    }

    @Test func aBadLiveAddressIsRefusedBeforeAnyClone() async throws {
        let model = makeModel()
        await model.load()
        do {
            _ = try await model.addSite(url: "https://github.com/alice/blog.git", name: "", liveURL: "blog.example.com") { _ in }
            Issue.record("a live address without a scheme was accepted")
        } catch let e as OmasivError {
            #expect(e.code == "invalid")
        }
    }
}
