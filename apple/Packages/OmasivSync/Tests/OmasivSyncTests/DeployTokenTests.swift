import Foundation
import Testing

@testable import OmasivSync

private let early = Date(timeIntervalSince1970: 1_000)
private let late = Date(timeIntervalSince1970: 2_000)

private func token(
    _ label: String, host: String = "netlify", id: UUID = UUID(), accounts: [DeployAccountRef] = [],
    accountID: String = "", at date: Date = early, removed: Bool = false
) -> SyncedDeployToken {
    SyncedDeployToken(
        id: id, host: host, label: label, accounts: accounts, accountID: accountID, updatedAt: date, removed: removed)
}

private func site(
    _ name: String = "blog", host: String? = "netlify", token: UUID? = nil, project: String = "p1",
    projectName: String? = nil, at date: Date = early
) -> SyncedSite {
    let url = "https://github.com/a/\(name).git"
    var site = SyncedSite(
        id: SiteIdentity.id(url: url, branch: "main", prefix: "omasiv"), name: name, url: url, deployHost: host,
        deployProject: host == nil ? nil : project, updatedAt: date)
    site.deployTokenID = token
    site.deployProjectName = projectName
    return site
}

@Suite("Which deploy token a site uses")
struct DeployTokenChoiceTests {
    private let work = token("Work")
    private let home = token("Home")
    private let other = token("Other", host: "vercel")

    private func used(_ site: SyncedSite, _ tokens: [SyncedDeployToken]) -> UUID? {
        DeviceState(sites: [site], deployTokens: tokens).deployTokenID(for: site)
    }

    @Test func aSiteUsesTheTokenItNames() {
        #expect(used(site(token: home.id), [work, home]) == home.id)
    }

    @Test func aSiteThatNamesNoneUsesTheOnlyTokenOnItsHost() {
        #expect(used(site(), [work, other]) == work.id)
        #expect(used(site(), [work, home]) == nil)
        #expect(used(site(), []) == nil)
        #expect(used(site(host: nil), [work]) == nil)
    }

    @Test func aTokenForAnotherHostIsNeverUsed() {
        #expect(used(site(token: other.id), [work, other]) == nil)
        #expect(used(site(), [other]) == nil)
    }

    @Test func aSiteDoesNotMoveWhenItsTokenIsRemoved() {
        var gone = work
        gone.removed = true
        #expect(used(site(token: work.id), [gone, home]) == work.id)
        #expect(used(site(), [gone, home]) == home.id)
    }

    @Test func namingATokenLeavesOtherSitesAlone() {
        let state = DeviceState(
            sites: [site("a"), site("b", token: home.id), site("c", host: "vercel"), site("d", host: nil)],
            deployTokens: [work, home])
        let named = state.namingDeployTokens(on: "netlify", as: work.id, now: late)
        #expect(named.activeSites.map(\.deployTokenID) == [work.id, home.id, nil, nil])
        #expect(named.activeSites.map(\.updatedAt) == [late, early, early, early])
    }

    @Test func theLegacyIDIsTheSameOnEveryDevice() {
        #expect(SyncedDeployToken.legacyID(host: "netlify") == SyncedDeployToken.legacyID(host: "netlify"))
        #expect(SyncedDeployToken.legacyID(host: "netlify") != SyncedDeployToken.legacyID(host: "vercel"))
        #expect(SyncedDeployToken.legacyID(host: "netlify").uuidString == "3E9C3158-4257-51B6-8B5C-4E947B529714")
    }
}

@Suite("Merging deploy tokens")
struct DeployTokenMergeTests {
    @Test func aListWithoutTokensDecodes() throws {
        let json = """
            {"accounts":[],"sites":[{"id":"\(UUID().uuidString)","name":"blog","url":"https://github.com/a/blog.git",
            "branch":"main","prefix":"omasiv","updatedAt":0,"removed":false,"deployHost":"netlify","deployProject":"p"}]}
            """
        let state = try JSONDecoder().decode(DeviceState.self, from: Data(json.utf8))
        #expect(state.deployTokens.isEmpty)
        #expect(state.activeSites.map(\.name) == ["blog"])
        #expect(state.activeSites[0].deployTokenID == nil)
    }

    @Test func tokensAreKeptWhenSaved() throws {
        let state = DeviceState(
            sites: [site(projectName: "Blog")],
            deployTokens: [token("Work", accounts: [DeployAccountRef(id: "u", name: "A")], accountID: "acc")])
        #expect(try JSONDecoder().decode(DeviceState.self, from: JSONEncoder().encode(state)) == state)
    }

    @Test func tokensMergeInAnyOrder() {
        let id = UUID()
        let variants = [
            token("A", id: id), token("B", id: id), token("A", id: id, accountID: "x"),
            token("A", id: id, accounts: [DeployAccountRef(id: "u", name: "U")]), token("A", id: id, removed: true),
            token("C", id: id, at: late), token("Z"),
        ].map { DeviceState(deployTokens: [$0]) }
        for a in variants {
            for b in variants {
                let merged = DeviceState.merged(a, b)
                #expect(merged == DeviceState.merged(b, a))
                #expect(DeviceState.merged(merged, b) == merged)
                for c in variants {
                    #expect(DeviceState.merged(merged, c) == DeviceState.merged(a, DeviceState.merged(b, c)))
                }
            }
        }
    }

    @Test func sitesThatDifferOnlyInTokenOrProjectNameMergeInAnyOrder() {
        for other in [site(token: UUID()), site(projectName: "Blog")] {
            let a = DeviceState(sites: [site()])
            let b = DeviceState(sites: [other])
            #expect(DeviceState.merged(a, b) == DeviceState.merged(b, a))
        }
    }

    /// What an older build saves: the same list without the fields it does not know.
    private func savedByAnOlderBuild(_ state: DeviceState) throws -> DeviceState {
        var json = try #require(
            try JSONSerialization.jsonObject(with: JSONEncoder().encode(state)) as? [String: Any])
        json["deployTokens"] = nil
        json["sites"] = (json["sites"] as? [[String: Any]])?.map { site in
            site.filter { !["deployTokenID", "deployProjectName"].contains($0.key) }
        }
        return try JSONDecoder().decode(DeviceState.self, from: JSONSerialization.data(withJSONObject: json))
    }

    @Test func anOlderBuildsListDoesNotLoseTokens() throws {
        let work = token("Work")
        let mine = DeviceState(
            sites: [site(token: work.id, projectName: "Blog")], deployTokens: [work, token("Home")])
        let older = try savedByAnOlderBuild(mine)
        #expect(older != mine)
        #expect(DeviceState.mergedKeepingChoices(mine, older) == mine)
        #expect(DeviceState.mergedKeepingChoices(older, mine) == mine)
    }

    @Test func anEditFromAnOlderBuildKeepsTheToken() throws {
        let work = token("Work")
        let mine = DeviceState(
            sites: [site(token: work.id, projectName: "Blog")], deployTokens: [work, token("Home")])
        var edited = site(at: late)
        edited.name = "Renamed"
        let merged = DeviceState.mergedKeepingChoices(mine, DeviceState(sites: [edited]))
        #expect(merged.activeSites[0].name == "Renamed")
        #expect(merged.activeSites[0].deployTokenID == work.id)
        #expect(merged.activeSites[0].deployProjectName == "Blog")
    }

    @Test func anotherProjectDoesNotTakeTheOldName() {
        let mine = DeviceState(sites: [site(projectName: "Blog")])
        let theirs = DeviceState(sites: [site(project: "p2", at: late)])
        #expect(DeviceState.mergedKeepingChoices(mine, theirs).activeSites[0].deployProjectName == nil)
    }

    @Test func aSiteMovedToAnotherHostDoesNotTakeTheOldToken() {
        let work = token("Work")
        let mine = DeviceState(sites: [site(token: work.id)], deployTokens: [work])
        let theirs = DeviceState(sites: [site(host: "vercel", at: late)])
        let moved = DeviceState.mergedKeepingChoices(mine, theirs).activeSites[0]
        #expect(moved.deployHost == "vercel")
        #expect(moved.deployTokenID == nil)
    }

    @Test func aMergeThatBringsASecondTokenKeepsTheFirstOnItsSites() {
        let work = token("Work")
        let home = token("Home")
        let mine = DeviceState(sites: [site("a")], deployTokens: [work])
        let theirs = DeviceState(sites: [site("b")], deployTokens: [home])
        let merged = DeviceState.mergedKeepingChoices(mine, theirs)
        #expect(merged.activeSites.map(\.deployTokenID) == [work.id, home.id])
        #expect(merged.activeSites.map(\.updatedAt) == [early, early])
    }
}
