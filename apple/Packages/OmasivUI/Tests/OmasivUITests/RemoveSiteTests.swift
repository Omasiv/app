import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("Removing a site")
@MainActor
struct RemoveSiteTests {
    /// A data folder whose device state already lists one site, so the model loads it.
    private func modelWithSite() throws -> (AppModel, Site, URL) {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true)
        let url = "https://github.com/a/blog.git"
        // The id is derived from the repository (ADR 0109), so a seeded site uses the id load() would give it.
        let id = SiteIdentity.id(url: url, branch: SyncedSite.defaultBranch, prefix: SyncedSite.defaultPrefix)
        let site = SyncedSite(id: id, name: "blog", url: url, updatedAt: Date(timeIntervalSince1970: 1_000))
        let file = dir.appendingPathComponent("shell/device-state.json")
        try FileManager.default.createDirectory(at: file.deletingLastPathComponent(), withIntermediateDirectories: true)
        try JSONEncoder().encode(DeviceState(sites: [site])).write(to: file)
        let model = AppModel(
            dataDir: dir, credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
        return (model, Site(id: site.id, name: site.name, url: site.url), file)
    }

    @Test func aRemovedSiteLeavesTheListAndIsRecordedAsRemoved() async throws {
        let (model, site, file) = try modelWithSite()
        await model.load()
        #expect(model.sites.map(\.id) == [site.id])

        await model.removeSite(site)

        #expect(model.sites.isEmpty)
        #expect(model.problem == nil)
        let saved = try JSONDecoder().decode(DeviceState.self, from: Data(contentsOf: file))
        let record = try #require(saved.sites.first { $0.id == site.id })
        #expect(record.removed)
        #expect(record.updatedAt > Date(timeIntervalSince1970: 1_000))
    }

    @Test func removingASiteDeletesItsCloneFolder() async throws {
        let (model, site, _) = try modelWithSite()
        await model.load()
        let folder = model.client.folder(for: site)
        try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
        try Data("draft".utf8).write(to: folder.appendingPathComponent("draft.md"))

        await model.removeSite(site)

        #expect(!FileManager.default.fileExists(atPath: folder.path))
        #expect(model.problem == nil)
    }

    @Test func removingASiteTwiceLeavesTheListEmpty() async throws {
        let (model, site, _) = try modelWithSite()
        await model.load()
        await model.removeSite(site)
        await model.removeSite(site)
        #expect(model.sites.isEmpty)
        #expect(model.problem == nil)
    }

    @Test func aRemovalIsLoggedAsARemoval() async throws {
        let (model, site, _) = try modelWithSite()
        await model.load()
        await model.removeSite(site)
        #expect(model.activity.last?.action == .remove)
    }

    @Test func aFailedFetchIsLoggedAsAFetch() async throws {
        let (model, site, _) = try modelWithSite()
        await model.load()
        // The site has no clone here, so the fetch fails before it reaches the network.
        await model.fetchSite(site)
        #expect(model.activity.last?.action == .fetch)
        #expect(model.activity.last?.ok == false)
    }

    @Test func aSiteIsMarkedFetchingOnlyWhileItsFetchRuns() async throws {
        let (model, site, _) = try modelWithSite()
        await model.load()
        let fetch = Task { await model.fetchSite(site) }
        while !model.fetching.contains(site.id), model.activity.isEmpty { await Task.yield() }
        #expect(model.fetching == [site.id])
        await fetch.value
        #expect(model.fetching.isEmpty)
    }
}
