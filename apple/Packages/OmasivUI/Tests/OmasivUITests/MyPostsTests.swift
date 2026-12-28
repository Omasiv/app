import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

/// Answers with pages by "account from", and makes a row of each post, as the core does without links.
private actor FakeMyPosts: MyPostsKeeper {
    var pages: [String: MyPostsPage] = [:]
    var errors: [String: OmasivError] = [:]
    var listError: OmasivError?
    private(set) var asked: [String] = []
    private(set) var queries: [MyPostsQuery] = []
    private(set) var seen: [MyPostsSeen] = []
    private(set) var forgotten: [String] = []
    /// How many replies to a post are to be told of, and how many of them are the user's own.
    var fresh: [String: Int64] = [:]
    var own: [String: Int] = [:]
    var tellError: OmasivError?
    private(set) var told: [MyPostsTold] = []

    func set(_ change: @Sendable (isolated FakeMyPosts) -> Void) { change(self) }

    func myPosts(
        _ network: String, account: String, server: String, token: String, from: String
    ) async throws -> MyPostsPage {
        asked.append("\(account) \(server) \(token) \(from)")
        if let error = errors[account] { throw error }
        return pages["\(account) \(from)"] ?? page(network, account, [])
    }

    func myPostsLinks(_ site: Site) async throws -> [MyPostsLink] { [] }

    func myPostsList(_ query: MyPostsQuery) async -> PostOutcome<MyPostsList> {
        queries.append(query)
        let posts = query.pages.filter { page in
            query.accounts.isEmpty || query.accounts.contains { $0.account == page.account }
        }.flatMap(\.posts)
        let rows = posts.map {
            MyPostsRow(
                key: $0.item.id, site: "", collection: "", path: "", title: "", at: $0.item.published,
                posts: [$0.item.id],
                replies: $0.replies, likes: 0, boosts: 0, new: 0)
        }
        let more = query.pages.contains { !$0.next.isEmpty }
        return PostOutcome(
            value: MyPostsList(rows: rows, until: more ? "2026-12-01T00:00:00Z" : "", new: 0), error: listError)
    }

    func seeMyPosts(_ seen: [MyPostsSeen]) async throws { self.seen += seen }
    func myPostsLinksHere(_ site: Site) async throws -> [MyPostsLink] { [] }
    func untoldMyPosts(_ query: MyPostsQuery) async throws -> [MyPostsUntold] {
        await myPostsList(query).value!.rows.compactMap { row in
            guard let new = fresh[row.key], new > 0 else { return nil }
            return MyPostsUntold(row: row, posts: [MyPostsFresh(id: row.key, new: new)])
        }
    }
    func tellMyPosts(_ told: [MyPostsTold]) async throws {
        if let tellError { throw tellError }
        self.told += told
        for one in told { fresh[one.id] = nil }
    }
    func ownReplies(
        _ network: String, account: String, server: String, token: String, id: String, fresh: Int
    ) async throws -> Int {
        guard let own = own[id] else { throw OmasivError(code: "offline", message: "") }
        return own
    }
    func forgetMyPosts(_ network: String, account: String) async throws { forgotten.append("\(network) \(account)") }
}

private func page(_ network: String, _ account: String, _ posts: [MyPost], next: String = "") -> MyPostsPage {
    MyPostsPage(network: network, account: account, posts: posts, next: next, oldest: "", read: "")
}

private func mine(_ id: String, _ text: String = "Hello", ref: String = "", replies: Int64 = 0) -> MyPost {
    MyPost(item: post(id, "", title: "", summary: text, ref: ref), replies: replies, likes: 0, boosts: 0)
}

@Suite("My Posts")
@MainActor
struct MyPostsTests {
    private let fake = FakeMyPosts()
    private let me = "did:plc:me"
    private let sid = "sid@social.example"

    private func launch(_ device: Device? = nil, signsIn: Bool = true) async throws -> AppModel {
        var device = device ?? Device()
        device.myPosts = fake
        let model = await device.launch()
        if signsIn {
            _ = try await model.keepService(
                .bluesky, identity: me, label: "@me.example",
                secret: GitCredential(provider: "bluesky", username: "meta", token: "creds"))
            _ = try await model.keepService(
                .fediverse, identity: sid, label: "@sid", address: "https://social.example",
                secret: GitCredential(provider: "fediverse", username: "sid", token: "tok"))
        }
        await fake.set {
            $0.pages["did:plc:me "] = page(
                "bluesky", "did:plc:me", [mine("b1", ref: "at://b1", replies: 1)], next: "older")
            $0.pages["did:plc:me older"] = page("bluesky", "did:plc:me", [mine("b2")])
            $0.pages["sid@social.example "] = page("fediverse", "sid@social.example", [mine("f1", ref: "41")])
        }
        return model
    }

    private func keys(_ model: AppModel) -> [String] { (model.myPosts.list?.rows ?? []).map(\.key) }
    private func account(_ service: Service, in model: AppModel) throws -> SyncedServiceAccount {
        try #require(model.myPosts.accounts.first { $0.service == service.rawValue })
    }

    @Test func everyAccountIsReadAndBlueskysSessionIsNotUsed() async throws {
        let model = try await launch()
        await model.myPosts.open()
        #expect(keys(model) == ["b1", "f1"] && !model.myPosts.isReading)
        #expect(await fake.asked.sorted() == ["did:plc:me   ", "sid@social.example https://social.example tok "])
        await model.myPosts.open()
        #expect(await fake.asked.count == 2, "it was read a moment ago")
    }

    @Test func olderPostsAreAskedOnlyWhereThereAreMore() async throws {
        let model = try await launch()
        await model.myPosts.read()
        #expect(model.myPosts.hasOlder)
        await model.myPosts.readOlder()
        #expect(keys(model) == ["b1", "b2", "f1"])
        let asked = await fake.asked
        #expect(asked.count == 3 && asked.last == "did:plc:me   older")
        await model.myPosts.read()
        #expect(keys(model) == ["b1", "f1"], "a refresh starts again")
    }

    @Test func oneAccountThatFailsLeavesTheOthers() async throws {
        let model = try await launch()
        await fake.set { $0.errors["sid@social.example"] = OmasivError(code: "signedOut", message: "") }
        await model.myPosts.read()
        let fediverse = try account(.fediverse, in: model)
        #expect(keys(model) == ["b1"] && model.myPosts.problems[fediverse.id]?.code == "signedOut")
        await fake.set { $0.errors = [:] }
        await model.myPosts.read()
        #expect(keys(model) == ["b1", "f1"] && model.myPosts.problems.isEmpty)
    }

    @Test func anAccountThatIsNotChosenIsNotAsked() async throws {
        let device = Device()
        let model = try await launch(device)
        let bluesky = try account(.bluesky, in: model)
        await model.myPosts.choose(bluesky, true)
        await model.myPosts.read()
        #expect(await fake.asked.allSatisfy { $0.hasPrefix(me) } && model.myPosts.filterText == "@me.example")
        await model.myPosts.choose(.omasiv)
        #expect(model.myPosts.filterText == "@me.example · Omasiv")
        #expect(await fake.queries.last?.from == "omasiv")

        // It is kept on the device.
        let saved = try DeviceSettingsStore(file: device.dir.appendingPathComponent("shell/device-settings.json"))
            .load()
        #expect(saved.myPosts == MyPostsFilter(accounts: [bluesky.id], from: "omasiv"))

        await model.myPosts.clearFilter()
        #expect(!model.myPosts.isFiltered && model.myPosts.filterText.isEmpty)
        #expect(await fake.asked.contains { $0.hasPrefix(sid) }, "the other account is asked now")
    }

    @Test func aRemovedAccountLeavesTheFilterAndItsCounts() async throws {
        let model = try await launch()
        await model.myPosts.read()
        let bluesky = try account(.bluesky, in: model)
        await model.myPosts.choose(bluesky, true)
        #expect(keys(model) == ["b1"])
        try await model.removeService(bluesky)
        #expect(await fake.forgotten == ["bluesky did:plc:me"])
        #expect(!model.myPosts.isFiltered && keys(model) == ["f1"], "nothing chosen is every account")
    }

    @Test func aSiteAndElsewhereAreNotChosenTogether() async throws {
        let model = try await launch()
        let site = UUID()
        await model.myPosts.choose(site: site)
        await model.myPosts.choose(.elsewhere)
        #expect(model.myPosts.filter == MyPostsFilter(from: "elsewhere"))
        await model.myPosts.choose(site: site)
        #expect(model.myPosts.filter == MyPostsFilter(site: site))
    }

    @Test func repliesThatWereShownAreSeen() async throws {
        let model = try await launch()
        await model.myPosts.read()
        let place = try #require(model.myPosts.places("b1").first)
        #expect(place.id == "at://b1" && place.identity == me && place.dest == .bluesky)
        await model.myPosts.see([SeenReplies(place: place, at: "2026-12-20T08:00:00Z", count: 4)])
        #expect(
            await fake.seen == [
                MyPostsSeen(
                    network: "bluesky", account: me, server: "", id: "at://b1", published: "2026-12-20T08:00:00Z",
                    replies: 4)
            ])
        #expect(model.myPosts.list?.rows.first?.replies == 4, "the list has the same count")
    }

    @Test func aListWhoseMarksCantBeKeptIsShown() async throws {
        let model = try await launch()
        await fake.set { $0.listError = OmasivError(code: "io", message: "No room.") }
        await model.myPosts.read()
        #expect(keys(model) == ["b1", "f1"] && model.myPosts.problem != nil)
    }

    @Test func aRowSaysWhatAndWhere() async throws {
        let model = try await launch()
        await model.myPosts.read()
        func row(_ posts: [String], site: String = "", title: String = "", replies: Int64 = 0, new: Int64 = 0)
            -> MyPostsRow
        {
            MyPostsRow(
                key: "k", site: site, collection: "", path: "", title: title, at: "", posts: posts, replies: replies,
                likes: 1, boosts: 0, new: new)
        }
        #expect(model.myPosts.about(row(["f1"])) == "Fediverse · @sid")
        #expect(model.myPosts.title(row(["f1"])) == "Hello")
        #expect(model.myPosts.about(row(["f1", "b1"], site: UUID().uuidString)) == "Bluesky, Fediverse")
        #expect(model.myPosts.title(row(["f1"], title: "A walk")) == "A walk")
        #expect(MyPostCounts.words(row([], replies: 2, new: 1)) == "2 replies, 1 like, 1 new")
    }

    @Test func anEntrysSubjectHasTheKeyOfItsRow() {
        let site = UUID()
        let subject = MyPostSubject(site: site, collection: "posts", path: "posts/a.md", dest: .fediverse)
        #expect(subject.key == "entry|\(site.uuidString)|posts/a.md")
        let place = NotificationPlace.myPost(
            key: subject.key, site: subject.site, collection: "posts", path: "posts/a.md")
        #expect(MyPostSubject(place)?.key == subject.key)
        #expect(PlaceText.place(PlaceText.text(.myPosts)) == .myPosts)
    }

    @Test func aLookTellsOfRepliesThatAreNotTheUsersOwn() async throws {
        let model = try await launch()
        await model.myPosts.choose(try account(.fediverse, in: model), true)
        await fake.set {
            $0.fresh = ["b1": 3, "f1": 1]
            $0.own = ["at://b1": 1, "41": 1]
        }
        let found = try await model.myPosts.look()
        // Every account is looked at, also one the filter leaves out.
        #expect(found.map(\.subject.key) == ["b1"] && found.map(\.count) == [2])
        #expect(found.first?.title == "Hello")
        let told = await fake.told.sorted { $0.id < $1.id }
        #expect(told.map(\.id) == ["b1", "f1"] && told.map(\.own) == [1, 1] && told.map(\.replies) == [1, 0])
        #expect(try await model.myPosts.look().isEmpty)
    }

    @Test func aConversationThatCantBeReadLeavesTheCountAsItIs() async throws {
        let model = try await launch()
        await fake.set { $0.fresh = ["b1": 3] }
        #expect(try await model.myPosts.look().map(\.count) == [3])
    }

    @Test func nothingIsToldThatCantBeKept() async throws {
        let model = try await launch()
        await fake.set {
            $0.fresh = ["b1": 3]
            $0.tellError = OmasivError(code: "io", message: "")
        }
        await #expect(throws: OmasivError.self) { try await model.myPosts.look() }
    }

    @Test func aLookKeepsTheOlderPostsThatAreShown() async throws {
        let model = try await launch()
        await model.myPosts.read()
        await model.myPosts.readOlder()
        await fake.set {
            $0.pages["did:plc:me "] = page(
                "bluesky", "did:plc:me", [mine("b1", ref: "at://b1", replies: 4)], next: "older")
        }
        _ = try await model.myPosts.look()
        #expect(keys(model) == ["b1", "b2", "f1"])
        #expect(model.myPosts.list?.rows.first?.replies == 4)
    }

    @Test func whatIsReadInFrontIsNotToldLater() async throws {
        let system = FakeNotifier()
        system.isInFront = true
        let model = try await launch(Device(notifier: system))
        await fake.set { $0.fresh = ["b1": 3] }
        await model.myPosts.read()
        #expect(await fake.told.map(\.id) == ["b1"])
        #expect(await fake.told.map(\.own) == [0])
    }

    @Test func theListIsForAccountsThatPost() async throws {
        let model = try await launch(signsIn: false)
        #expect(model.myPosts.accounts.isEmpty)
        _ = try await model.keepService(
            .devto, identity: "me", label: "me", secret: GitCredential(provider: "devto", username: "", token: "k"))
        #expect(model.myPosts.accounts.isEmpty)
    }
}
