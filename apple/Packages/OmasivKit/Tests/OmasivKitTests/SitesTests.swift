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
        try await store.save(c, key: "github.com")
        #expect(try await store.load(key: "github.com") == c)
        try await store.remove(key: "github.com")
        #expect(try await store.load(key: "github.com") == nil)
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

    @Test func aSiteIsOnThisDeviceOnlyOnceItsFolderIsThere() throws {
        let client = SiteClient(
            dataDir: tempDir(), credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(name: "Blog", url: "file:///nonexistent/blog.git")
        #expect(client.hasClone(site) == false)
        try FileManager.default.createDirectory(at: client.folder(for: site), withIntermediateDirectories: true)
        #expect(client.hasClone(site) == false)
        try Data().write(to: client.folder(for: site).appendingPathComponent("HEAD"))
        #expect(client.hasClone(site))
    }

    @Test func aSiteWithoutACloneHasNoOverview() async throws {
        let client = SiteClient(
            dataDir: tempDir(), credentials: MemoryCredentialStore(),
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

@Suite("Site branch and folder")
struct SiteBranchTests {
    @Test func aRecordWithoutABranchPublishesFromMainWithTheOmasivFolder() throws {
        let json = #"{"id":"00000000-0000-0000-0000-00000000000A","name":"blog","url":"https://github.com/a/b.git"}"#
        let site = try JSONDecoder().decode(Site.self, from: Data(json.utf8))
        #expect(site.branch == "main")
        #expect(site.prefix == "omasiv")
    }

    @Test func aRecordWithAnEmptyBranchGetsTheDefault() throws {
        let json =
            #"{"id":"00000000-0000-0000-0000-00000000000A","name":"blog","url":"https://github.com/a/b.git","branch":"  ","prefix":""}"#
        let site = try JSONDecoder().decode(Site.self, from: Data(json.utf8))
        #expect(site.branch == "main")
        #expect(site.prefix == "omasiv")
    }
}

@Suite("A site's account")
struct SiteAccountRecordTests {
    @Test func anOlderSiteRecordHasNoAccount() throws {
        let json = #"{"id":"00000000-0000-0000-0000-00000000000A","name":"blog","url":"https://github.com/a/b.git"}"#
        #expect(try JSONDecoder().decode(Site.self, from: Data(json.utf8)).accountID == nil)
    }
}
