import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Site groups")
struct SiteGroupsTests {
    private let blog = Site(name: "blog", url: "https://github.com/a/blog.git")
    private let notes = Site(name: "Notes", url: "https://github.com/a/notes.git")
    private let archive = Site(name: "archive", url: "https://github.com/a/archive.git")

    @Test func conflictsAreFirstThenHealthThenTheRest() {
        let health: [UUID: SiteHealth] = [
            blog.id: .measured(SiteStatus(drafts: 0, conflicts: 0, issues: 2)),
            notes.id: .measured(SiteStatus(drafts: 0, conflicts: 1, issues: 0)),
            archive.id: .measured(SiteStatus(drafts: 3, conflicts: 0, issues: 0)),
        ]
        let groups = SiteGroups.make(sites: [blog, notes, archive], health: health)
        #expect(groups.map(\.title) == ["Needs attention", "Other sites"])
        #expect(groups[0].sites.map(\.name) == ["Notes", "blog"])
        #expect(groups[1].sites.map(\.name) == ["archive"])
    }

    @Test func sitesWithUnavailableCountsAreInOtherSites() {
        let health: [UUID: SiteHealth] = [blog.id: .unavailable("not set up on this device")]
        let groups = SiteGroups.make(sites: [blog], health: health)
        #expect(groups.map(\.title) == ["Other sites"])
    }

    @Test func noSitesGiveNoGroups() {
        #expect(SiteGroups.make(sites: [], health: [:]).isEmpty)
    }

    @Test func aSectionWithNoSitesIsLeftOut() {
        let health: [UUID: SiteHealth] = [blog.id: .measured(SiteStatus(drafts: 0, conflicts: 0, issues: 0))]
        let groups = SiteGroups.make(sites: [blog], health: health)
        #expect(groups.map(\.title) == ["Other sites"])
    }

    @Test func aFailedLastDeployNeedsAttentionEvenWhenCountsAreUnavailable() throws {
        let json =
            #"{"host":"netlify","known":true,"buildId":"d1","stage":"build","status":"failure","branch":"main","commitHash":"","commitMessage":"","createdAt":"","url":"","message":""}"#
        let failed = try JSONDecoder().decode(DeployStatus.self, from: Data(json.utf8))
        let groups = SiteGroups.make(
            sites: [blog, notes], health: [blog.id: .unavailable("not set up here")],
            deploy: [blog.id: .status(failed)])
        #expect(groups.map(\.title) == ["Needs attention", "Other sites"])
        #expect(groups[0].sites.map(\.name) == ["blog"])
    }
}
