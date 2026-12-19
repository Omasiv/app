import Foundation
import Testing

@testable import OmasivKit

@Suite("Deploy status on this device")
struct DeployTests {
    @Test func aFailedBuildOfThePublishBranchIsFailed() throws {
        let failed = try decodeStatus(known: true, status: "failure")
        #expect(DeployHealth.status(failed).failed)
    }

    @Test func aSuccessOrAnUnknownBuildIsNotFailed() throws {
        #expect(!DeployHealth.status(try decodeStatus(known: true, status: "success")).failed)
        #expect(!DeployHealth.status(try decodeStatus(known: false, status: "")).failed)
        #expect(!DeployHealth.unavailable("no token").failed)
    }

    @Test func hostsHaveTheProviderIDsTheCoreUses() {
        #expect(DeployHost.allCases.map(\.rawValue) == ["netlify", "vercel", "cloudflare-pages"])
    }

    @Test func aSiteRecordFromBeforeDeployHostsDecodesWithoutThem() throws {
        let old =
            #"{"id":"2A5225D3-CBF6-4788-AEE6-3EC174FDED8B","name":"blog","url":"https://github.com/a/blog.git","branch":"main","prefix":"omasiv"}"#
        let site = try JSONDecoder().decode(Site.self, from: Data(old.utf8))
        #expect(site.deployHost == nil)
        #expect(site.deployProject == nil)
        #expect(site.deployTokenID == nil)
        #expect(site.deployProjectName == nil)
    }

    @Test func aSiteWithNoDeployHostCannotBeChecked() async {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let client = SiteClient(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(name: "blog", url: "https://github.com/a/blog.git")
        await #expect(throws: OmasivError.self) { try await client.deployStatus(site) }
    }

    /// What checking a site says when it cannot be done. Every case stops before the network.
    private func problem(
        _ host: DeployHost, project: String, token: UUID?, saved: String? = nil
    ) async throws -> String {
        let store = MemoryCredentialStore()
        if let token, let saved {
            try await store.save(
                GitCredential(provider: "deploy", username: "", token: saved),
                key: GitCredential.key(deployToken: token))
        }
        let client = SiteClient(
            dataDir: FileManager.default.temporaryDirectory, credentials: store,
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(
            name: "blog", url: "https://github.com/a/blog.git", deployHost: host.rawValue, deployProject: project,
            deployTokenID: token)
        do {
            _ = try await client.deployStatus(site)
            return ""
        } catch let e as OmasivError {
            return e.message
        }
    }

    @Test func aSiteThatCannotBeCheckedSaysWhatToDo() async throws {
        let id = UUID()
        #expect(
            try await problem(.netlify, project: "s1", token: nil) == "Choose a deploy token in this site's settings.")
        #expect(try await problem(.netlify, project: "s1", token: id) == "This device has no token for Netlify.")
        #expect(
            try await problem(.cloudflarePages, project: "blog", token: id, saved: "t")
                == "Choose this site's project again.")
    }

    @Test func aPlainCloudflareNameIsAskedForAgain() {
        #expect(DeployHost.cloudflarePages.needsProjectAgain("blog"))
        #expect(!DeployHost.cloudflarePages.needsProjectAgain("pages/a/blog"))
        #expect(!DeployHost.cloudflarePages.needsProjectAgain("worker/a/t"))
        #expect(!DeployHost.netlify.needsProjectAgain("2a5225d3"))
    }

    @Test func hostsHaveANameAndATokenPage() {
        #expect(DeployHost.allCases.map(\.title) == ["Netlify", "Vercel", "Cloudflare"])
        #expect(
            DeployHost.allCases.map(\.tokenPage.absoluteString) == [
                "https://app.netlify.com/user/applications#personal-access-tokens",
                "https://vercel.com/account/settings/tokens", "https://dash.cloudflare.com/profile/api-tokens",
            ])
    }

    @Test func aFailedCheckNamesTheHostAndWhatToDo() {
        let refused = DeployHost.cloudflarePages.explained(OmasivError(code: "auth", message: "host refused"))
        #expect(refused.message == "Cloudflare refused the token. Check it and its permissions.")
        #expect(refused.code == "auth")
        let offline = DeployHost.netlify.explained(OmasivError(code: "network", message: "no route to host"))
        #expect(offline.message == "Could not read from Netlify: no route to host")
        let other = OmasivError(code: "invalid", message: "enter the account ID too")
        #expect(DeployHost.netlify.explained(other) == other)
    }

    @Test func eachTokenHasItsOwnKey() {
        let id = UUID(uuidString: "2A5225D3-CBF6-4788-AEE6-3EC174FDED8B")!
        #expect(GitCredential.key(deployToken: id) == "deploy:2a5225d3-cbf6-4788-aee6-3ec174fded8b")
        #expect(DeployHost.netlify.legacyCredentialKey == "deploy:netlify")
    }

    /// A DeployStatus from its JSON, the way the core sends it.
    private func decodeStatus(known: Bool, status: String) throws -> DeployStatus {
        let json =
            #"{"host":"netlify","known":\#(known),"buildId":"d1","stage":"deploy","status":"\#(status)","branch":"main","commitHash":"","commitMessage":"","createdAt":"","url":"","message":""}"#
        return try JSONDecoder().decode(DeployStatus.self, from: Data(json.utf8))
    }
}
