import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@Suite("A site's sync and its versions")
@MainActor
struct SiteSyncTests {
    private func version(_ text: String, exists: Bool = true, binary: Bool = false, size: Int64 = 0) -> PathVersion {
        PathVersion(exists: exists, binary: binary, size: size, text: text, truncated: false)
    }

    private func file(_ path: String, _ token: String) -> PathChoice {
        PathChoice(path: path, mine: version("a\nmine"), theirs: version("a\ntheirs"), token: token)
    }

    private func draft(_ name: String, _ touched: [String]) -> Draft {
        Draft(name: name, tip: "t", base: "", touched: touched, when: "")
    }

    private func conflict(_ draft: String, _ paths: [String]) throws -> OmasivError {
        let detail = try JSONEncoder().encode(ConflictDetail(paths: paths.map { file($0, "1") }))
        return OmasivError(code: "conflict", message: "", draft: draft, detail: String(decoding: detail, as: UTF8.self))
    }

    @Test func theButtonShowsOnlyWithSomethingToDo() {
        #expect(!SiteSync().showsButton)
        #expect(SiteSync(unsent: 1).showsButton)
        #expect(SiteSync(incoming: true).showsButton)
        #expect(SiteSync(isWorking: true).showsButton)
        #expect(SiteSync(problem: "No").showsButton)
        #expect(SiteSync(clashes: [DraftDetail(draft: "posts/a", paths: [])]).showsButton)
        #expect(SiteSync(unsent: 2).glance.waiting == "2 drafts to send")
        #expect(SiteSync(unsent: 1, incoming: true).glance.symbol == "arrow.up.arrow.down")
    }

    @Test func anErrorCarriesTheVersionsToChoose() throws {
        #expect(try conflict("posts/a", ["a.md"]).versionsToChoose == [DraftDetail(draft: "posts/a", paths: [file("a.md", "1")])])
        let detail = try JSONEncoder().encode(SyncDetail(drafts: [DraftDetail(draft: "posts/b", paths: [file("b.md", "2")])]))
        let sync = OmasivError(code: "syncConflict", message: "", detail: String(decoding: detail, as: UTF8.self))
        #expect(sync.versionsToChoose?.first?.draft == "posts/b")
        // The Library's own conflict has no versions, and a refused sign-in is not one.
        #expect(OmasivError(code: "conflict", message: "").versionsToChoose == nil)
        #expect(OmasivError(code: "auth", message: "", detail: "{}").versionsToChoose == nil)
    }

    @Test func everyFileNeedsAChoiceThatCarriesItsToken() {
        var picks = VersionPicks([DraftDetail(draft: "posts/a", paths: [file("a.md", "1"), file("b.png", "2")])])
        #expect(!picks.isComplete)
        picks.choose(picks.rows[0].id, mine: true)
        #expect(picks.hasChoice && !picks.isComplete)
        picks.choose(picks.rows[1].id, mine: false)
        #expect(picks.isComplete)
        #expect(
            picks.choices == [
                "posts/a": ["a.md": VersionChoice(side: "mine", token: "1"), "b.png": VersionChoice(side: "theirs", token: "2")]
            ])
    }

    @Test func aFileThatChangedAgainLosesOnlyItsOwnChoice() {
        var picks = VersionPicks([DraftDetail(draft: "posts/a", paths: [file("a.md", "1"), file("b.md", "2")])])
        for row in picks.rows { picks.choose(row.id, mine: true) }
        picks.take([DraftDetail(draft: "posts/a", paths: [file("b.md", "3")])])
        #expect(picks.rows.map(\.keepsMine) == [true, nil])
        #expect(picks.rows[1].file.token == "3")
    }

    @Test func aDraftIsDiscardedOnlyWhenNoneOfItIsKept() {
        var picks = VersionPicks([DraftDetail(draft: "posts/a", paths: [file("a.md", "1")])])
        picks.choose(picks.rows[0].id, mine: false)
        #expect(picks.keepsNothing(of: draft("posts/a", ["a.md"])))
        // The picture did not clash, so it still goes on the site.
        #expect(!picks.keepsNothing(of: draft("posts/a", ["a.md", "new.png"])))
        picks.choose(picks.rows[0].id, mine: true)
        #expect(!picks.keepsNothing(of: draft("posts/a", ["a.md"])))
    }

    @Test func aVersionSaysWhatItIs() {
        #expect(VersionPicks.excerpt(version("a\nb"), other: version("a\nc")) == "b")
        #expect(VersionPicks.excerpt(version("", exists: false), other: version("a")) == "Deleted")
        #expect(VersionPicks.excerpt(version("", binary: true, size: 2000), other: version("")).hasPrefix("Not a text file"))
    }

    @Test func aBatchOffersVersionsOnlyForAClashWithTheSite() throws {
        let a = draft("posts/a", ["a.md"])
        let b = draft("posts/b", ["b.md"])
        #expect(ChangesToPublishSheet.versions(try conflict("posts/a", ["a.md"]), in: [a, b])?.draft == a)
        // The same file in two waiting drafts: the other version is not on the site yet.
        let same = draft("posts/c", ["a.md"])
        #expect(ChangesToPublishSheet.versions(try conflict("posts/a", ["a.md"]), in: [a, same]) == nil)
        #expect(ChangesToPublishSheet.versions(OmasivError(code: "auth", message: ""), in: [a]) == nil)
    }

    private func model() -> AppModel {
        AppModel(
            dataDir: FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString, isDirectory: true),
            credentials: MemoryCredentialStore(), signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""),
            cloud: MemoryStateBacking(), namespace: "test")
    }

    private func post(_ onSave: @escaping @Sendable (String?) -> Void) -> PostDraft {
        let entry = Entry(
            ref: EntryRef(collection: "posts", path: "a.md"), slug: "a", fieldsJSON: "{}", keys: [], body: "old",
            format: "yaml-frontmatter", source: "draft", base: "1", readOnly: false, readOnlyReason: "", pending: "", locked: [])
        return PostDraft(entry: entry, fields: []) { _, _, _, _, body in
            onSave(body)
            return Saved(draft: "posts/a", rev: "2", changed: true, path: "")
        }
    }

    private final class Bodies: @unchecked Sendable { var all: [String?] = [] }

    @Test func aPublishHoldsTheOpenPostsOfItsSite() async throws {
        let model = model()
        let site = Site(id: UUID(), name: "blog", url: "https://github.com/a/blog.git")
        let other = Site(id: UUID(), name: "notes", url: "https://github.com/a/notes.git")
        let (mine, theirs) = (Bodies(), Bodies())
        let (open, elsewhere) = (post { mine.all.append($0) }, post { theirs.all.append($0) })
        model.postOpened(open, of: site)
        model.postOpened(elsewhere, of: other)

        try await model.holdingPosts(of: site) {
            open.text = "typed"
            elsewhere.text = "typed"
            await open.flush()
            await elsewhere.flush()
            #expect(mine.all.isEmpty && theirs.all == ["typed"])
        }
        #expect(mine.all == ["typed"])

        await #expect(throws: OmasivError.self) {
            try await model.holdingPosts(of: site) {
                open.text = "typed more"
                throw OmasivError(code: "auth", message: "")
            }
        }
        #expect(mine.all == ["typed", "typed more"])
    }

    @Test func aSyncSavesTheOpenPostFirstAndKeepsWhatWentWrong() async throws {
        let model = model()
        let site = Site(id: UUID(), name: "blog", url: "https://github.com/a/blog.git")
        let saved = Bodies()
        let post = post { saved.all.append($0) }
        model.postOpened(post, of: site)
        post.text = "typed"

        // There is no clone and no sign-in, so the sync itself fails.
        await model.syncSite(site)

        #expect(saved.all == ["typed"])
        #expect(post.state == .saved && post.base == "2")
        let state = try #require(model.siteSyncs[site.id])
        #expect(state.problem != nil && !state.isWorking && !state.justSynced && state.syncedAt == nil)
        #expect(model.fetching.isEmpty)
        #expect(model.activity.last?.action == .sync && model.activity.last?.ok == false)
    }

    @Test func theListsButtonSpeaksForEverySite() {
        let clash = [DraftDetail(draft: "posts/a", paths: [])]
        let waiting = SitesSync([("blog", SiteSync(unsent: 1)), ("notes", SiteSync(unsent: 2, incoming: true))])
        #expect(waiting.glance(isWorking: false, justSynced: false).waiting == "3 drafts to send, and changes from another device")
        #expect(waiting.isClean && waiting.problem == nil && waiting.ending == "Updated just now")

        let mixed = SitesSync([("blog", SiteSync(problem: "No sign-in.")), ("notes", SiteSync(clashes: clash)), ("shop", SiteSync())])
        #expect(!mixed.isClean && mixed.ending == "Couldn't sync blog")
        #expect(mixed.problem == "blog: No sign-in.\nnotes: changed on two devices")
        #expect(mixed.glance(isWorking: false, justSynced: false).hasConflicts)
        #expect(SitesSync([("a", SiteSync(clashes: clash)), ("b", SiteSync(clashes: clash))]).ending == "Choose versions for 2 sites")
    }

    @Test func everyDownloadedSiteIsSyncedAlsoAfterOneFails() async throws {
        let model = model()
        await model.load()
        for name in ["a", "b", "c", "d", "away"] {
            model.state.upsert(SyncedSite(id: UUID(), name: name, url: "https://example.invalid/x/\(name).git", branch: "main", prefix: "", updatedAt: Date()))
        }
        try await model.keepChange()
        for site in model.sites where site.name != "away" {
            // A folder that is no repository: the sync fails before any network.
            let folder = model.client.folder(for: site)
            try FileManager.default.createDirectory(at: folder, withIntermediateDirectories: true)
            try Data("x".utf8).write(to: folder.appendingPathComponent("x"))
        }
        await model.syncSites()
        #expect(!model.isSyncingSites && model.fetching.isEmpty)
        let tried = Set(model.activity.filter { $0.action == .sync && !$0.ok }.map(\.siteName))
        #expect(tried == ["a", "b", "c", "d"])
        #expect(model.sitesSync.ending == "Couldn't sync 4 sites")
    }
}
