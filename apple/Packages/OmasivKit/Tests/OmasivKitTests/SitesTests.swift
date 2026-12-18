import Foundation
import Testing
@testable import OmasivKit

@Suite("Site list and credentials")
struct SitesTests {
    private func tempDir() -> URL {
        FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
    }

    @Test func aMissingSiteFileIsAnEmptyList() throws {
        let store = SiteStore(file: tempDir().appendingPathComponent("sites.json"))
        #expect(try store.load().isEmpty)
    }

    @Test func sitesRoundTripThroughTheFile() throws {
        let store = SiteStore(file: tempDir().appendingPathComponent("sites.json"))
        let site = Site(name: "Blog", url: "https://github.com/alice/blog.git")
        try store.save([site])
        let back = try store.load()
        #expect(back == [site])
        #expect(back.first?.host == "github.com")
    }

    @Test func aSiteWithNoHostHasAnEmptyHost() {
        #expect(Site(name: "x", url: "not a url").host == "")
    }

    @Test func memoryCredentialsSaveLoadAndRemove() async throws {
        let store = MemoryCredentialStore()
        let c = GitCredential(provider: "github", username: "alice", token: "t", refresh: "r")
        try await store.save(c, host: "github.com")
        #expect(try await store.load(host: "github.com") == c)
        try await store.remove(host: "github.com")
        #expect(try await store.load(host: "github.com") == nil)
    }

    @Test func signInWithoutAClientIDIsInvalidAndMakesNoNetworkCall() async throws {
        let sign = SignInClient(gitHubClientID: "", gitLabClientID: "")
        do {
            _ = try await sign.start(.github)
            Issue.record("GitHub sign-in started with no client ID")
        } catch let e as OmasivError {
            #expect(e.code == "invalid")
        }
    }

    @Test func aSiteWithoutACloneHasNoOverview() async throws {
        let client = SiteClient(dataDir: tempDir(), credentials: MemoryCredentialStore(),
                                signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(name: "Blog", url: "file:///nonexistent/blog.git")
        do {
            _ = try await client.overview(site)
            Issue.record("an overview of a site that was never cloned")
        } catch let e as OmasivError {
            #expect(!e.code.isEmpty)
        }
    }
}

@Suite("Data folder")
struct DataFolderTests {
    @Test func aDebugBuildUsesTheDevelopmentFolder() {
        #if DEBUG
        #expect(OmasivPaths.folderName == "omasiv-dev")
        #else
        #expect(OmasivPaths.folderName == "Omasiv")
        #endif
    }
}
