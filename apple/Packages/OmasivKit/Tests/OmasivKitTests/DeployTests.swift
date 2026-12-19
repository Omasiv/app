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
        #expect(DeployHost.netlify.credentialKey == "deploy:netlify")
    }

    @Test func aSiteRecordFromBeforeDeployHostsDecodesWithoutThem() throws {
        let old =
            #"{"id":"2A5225D3-CBF6-4788-AEE6-3EC174FDED8B","name":"blog","url":"https://github.com/a/blog.git","branch":"main","prefix":"omasiv"}"#
        let site = try JSONDecoder().decode(Site.self, from: Data(old.utf8))
        #expect(site.deployHost == nil)
        #expect(site.deployProject == nil)
    }

    @Test func aSiteWithNoDeployHostCannotBeChecked() async {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let client = SiteClient(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(name: "blog", url: "https://github.com/a/blog.git")
        await #expect(throws: OmasivError.self) { try await client.deployStatus(site) }
    }

    @Test func aSiteWithAHostNeedsATokenToBeChecked() async {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let client = SiteClient(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""))
        let site = Site(
            name: "blog", url: "https://github.com/a/blog.git",
            deployHost: DeployHost.netlify.rawValue, deployProject: "site-1")
        do {
            _ = try await client.deployStatus(site)
            Issue.record("a site with no saved token was checked")
        } catch let e as OmasivError {
            #expect(e.message.contains("Netlify token"))
        } catch {
            Issue.record("unexpected error \(error)")
        }
    }

    /// A DeployStatus from its JSON, the way the core sends it.
    private func decodeStatus(known: Bool, status: String) throws -> DeployStatus {
        let json =
            #"{"host":"netlify","known":\#(known),"buildId":"d1","stage":"deploy","status":"\#(status)","branch":"main","commitHash":"","commitMessage":"","createdAt":"","url":"","message":""}"#
        return try JSONDecoder().decode(DeployStatus.self, from: Data(json.utf8))
    }
}
