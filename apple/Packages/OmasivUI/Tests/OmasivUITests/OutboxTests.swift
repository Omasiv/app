import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

private func job(
    _ id: String, _ state: String, site: UUID = UUID(), dest: String = "fediverse", code: String = "", reason: String = "",
    holder: String = "", url: String = ""
) -> OutboxJob {
    OutboxJob(
        id: id, site: site.uuidString, collection: "posts", path: "\(id).md", title: id, dest: dest, account: "me", text: id,
        state: state, code: code, reason: reason, url: url, device: "mac", holder: holder, linkProblem: "", at: "")
}

/// Keeps the queue as the core does, without its rules on time: what waits is due at once. Payloads are "id state holder".
private actor FakeOutboxKeeper: OutboxKeeper {
    var jobs: [OutboxJob]
    var unsaved: Set<String> = []
    var sent: [String] = []
    var recovered = 0
    var sendProblem: OmasivError?
    /// The posts their service refuses.
    var refused: Set<String> = []
    private(set) var asked: [(accounts: [String], sites: [String])] = []

    init(_ jobs: [OutboxJob]) { self.jobs = jobs }

    func failSending(_ error: OmasivError) { sendProblem = error }

    func refuse(_ ids: Set<String>) { refused = ids }

    private func set(_ id: String, _ state: String, holder: String = "", dirty: Bool = true) {
        guard let i = jobs.firstIndex(where: { $0.id == id }) else { return }
        let old = jobs[i]
        jobs[i] = OutboxJob(
            id: old.id, site: old.site, collection: old.collection, path: old.path, title: old.title, dest: old.dest,
            account: old.account, text: old.text, state: state, code: "", reason: "", url: "", device: old.device,
            holder: holder, linkProblem: "", at: "")
        if dirty { unsaved.insert(id) } else { unsaved.remove(id) }
    }

    func outbox() -> Outbox { Outbox(jobs: jobs.filter { $0.state != "done" }, seconds: 0) }
    func outboxAdd(_ items: [OutboxItem], first: Bool, device: String) -> Int {
        for item in items {
            jobs.append(
                OutboxJob(
                    id: item.path, site: item.site, collection: item.collection, path: item.path, title: item.title,
                    dest: item.dest, account: item.account, text: item.text, state: "waiting", code: "", reason: "",
                    url: "", device: device, holder: "", linkProblem: "", at: ""))
            unsaved.insert(item.path)
        }
        return items.count
    }
    func outboxNext(device: String, accounts: [String], sites: [String]) -> OutboxDue {
        asked.append((accounts, sites))
        let due = jobs.first {
            $0.state == "waiting" && accounts.contains("\($0.dest)|\($0.account)") && sites.contains($0.site)
        }
        if let due {
            set(due.id, "sending", holder: device)
            return OutboxDue(jobs: jobs.filter { $0.id == due.id }, links: [], wait: 0)
        }
        let links = Set(jobs.filter { $0.state == "posted" }.map(\.site))
        return OutboxDue(jobs: [], links: Array(links), wait: links.isEmpty ? -1 : 0)
    }
    func outboxPutBack(_ id: String) { set(id, "waiting") }
    func outboxSend(_ id: String, site: Site, address: String, secret: String) throws -> OutboxSent {
        if let sendProblem { throw sendProblem }
        sent.append(id)
        set(id, refused.contains(id) ? "failed" : "posted", holder: "me")
        return OutboxSent(jobs: jobs.filter { $0.id == id }, found: false, leftOut: "", metadata: "", credentials: "")
    }
    func outboxSaveLinks(
        _ site: Site, session: (metadata: String, credentials: String), author: (name: String, email: String)
    ) -> OutboxLinked {
        for job in jobs where job.state == "posted" && job.site == site.id.uuidString { set(job.id, "done") }
        return OutboxLinked(saved: 1, held: 0, records: [], metadata: "", credentials: "")
    }
    func outboxReleaseLinks(site: String) {}
    func outboxStop() { for job in jobs where job.state == "waiting" { set(job.id, "paused") } }
    func outboxResume() { for job in jobs where job.state == "paused" { set(job.id, "waiting") } }
    func outboxRetry(_ ids: [String], device: String) { for id in ids { set(id, "waiting") } }
    func outboxRemove(_ ids: [String]) { for id in ids { set(id, "done") } }
    func outboxRemoveSite(_ site: String) { for job in jobs where job.site == site { set(job.id, "done") } }
    func outboxRecover(device: String) {
        recovered += 1
        for job in jobs where job.state == "sending" && job.holder == device { set(job.id, "unknown") }
    }
    func outboxUnsaved() -> [OutboxRecord] {
        jobs.filter { unsaved.contains($0.id) }
            .map { OutboxRecord(id: $0.id, rev: 1, payload: "\($0.id) \($0.state) \($0.holder)") }
    }
    func outboxSaved(_ id: String, rev: Int64) { unsaved.remove(id) }
    func outboxMerge(_ payloads: [String]) { payloads.forEach(take) }
    func outboxYield(_ payload: String) { take(payload) }
    private func take(_ payload: String) {
        let parts = payload.split(separator: " ", omittingEmptySubsequences: false).map(String.init)
        set(parts[0], parts[1], holder: parts[2], dirty: false)
    }
}

@MainActor
private final class FakeOutboxHost: OutboxHost {
    var sharesOutbox = true
    var outboxSites: [Site]
    var signedIn = true
    var posted: [String] = []
    var started = 0
    var runs: [OutboxRun] = []
    /// Runs while a post is being sent.
    var whileSending: (() async -> Void)?
    let keeper: FakeOutboxKeeper

    init(_ site: Site, _ keeper: FakeOutboxKeeper) { (outboxSites, self.keeper) = ([site], keeper) }

    func outboxSignIn(dest: String, account: String) async -> (address: String, secret: String)? { signedIn ? ("", "k") : nil }
    func outboxUsing(dest: String, account: String, _ call: @MainActor () async throws -> Void) async throws {
        let act = whileSending
        whileSending = nil
        await act?()
        try await call()
    }
    func outboxStarted() { started += 1 }
    func outboxEnded(_ run: OutboxRun) async { runs.append(run) }
    func outboxSent(_ job: OutboxJob, _ sent: OutboxSent) async { posted.append(job.id) }
    func outboxSaveLinks(_ site: Site) async throws {
        _ = await keeper.outboxSaveLinks(site, session: ("", ""), author: ("", ""))
    }
}

@Suite("The Outbox runner")
@MainActor
struct OutboxRunnerTests {
    private let site = Site(id: UUID(), name: "blog", url: "")
    /// A runner does not keep its host, as the app model owns the runner.
    private static var hosts: [FakeOutboxHost] = []

    private func make(_ states: [(String, String)], records: (any SharedRecords)? = nil, device: String = "me")
        -> (OutboxRunner, FakeOutboxKeeper, FakeOutboxHost)
    {
        let keeper = FakeOutboxKeeper(states.map { job($0.0, $0.1, site: site.id) })
        let host = FakeOutboxHost(site, keeper)
        let runner = OutboxRunner(keeper: keeper, records: records, background: nil, device: { device })
        runner.host = host
        Self.hosts.append(host)
        return (runner, keeper, host)
    }

    @Test func itSendsWhatWaitsThenSavesTheLinks() async {
        let (runner, keeper, host) = make([("a", "waiting"), ("b", "waiting"), ("c", "paused")])
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent == ["a", "b"])
        #expect(host.posted == ["a", "b"])
        #expect(runner.jobs.map(\.id) == ["c"])
        await runner.resume()
        await runner.settled()
        #expect(await keeper.sent == ["a", "b", "c"])
        #expect(runner.jobs.isEmpty)
    }

    @Test func aRunSaysHowManyAreOutAndHowManyNeedTheUser() async {
        let (runner, keeper, host) = make([("a", "waiting"), ("b", "waiting"), ("c", "waiting"), ("old", "failed")])
        await keeper.refuse(["b"])
        await runner.start()
        await runner.settled()
        #expect(host.runs == [OutboxRun(sent: 2, needsUser: 1)])
        // The next run counts from nothing.
        await keeper.refuse([])
        await runner.retry(["b"])
        await runner.settled()
        #expect(host.runs.dropFirst() == [OutboxRun(sent: 1)])
    }

    @Test func aRunThatSentNothingSaysNothing() async {
        let (runner, _, host) = make([("old", "failed"), ("c", "paused")])
        await runner.start()
        await runner.settled()
        runner.wake()
        await runner.settled()
        #expect(host.runs.isEmpty)
    }

    @Test func aRunTheSystemEndsSaysOnlyWhatStillWaits() async {
        let (runner, keeper, host) = make([("a", "waiting"), ("b", "waiting"), ("c", "waiting")])
        host.whileSending = { [unowned runner] in await runner.endEarly() }
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent == ["a"])
        #expect(host.runs == [OutboxRun(paused: 2)])
        await runner.resume()
        await runner.settled()
        #expect(host.runs.dropFirst() == [OutboxRun(sent: 2)])
    }

    @Test func aRunTheSystemEndsAtItsLastPostSaysHowItWent() async {
        let (runner, _, host) = make([("a", "waiting")])
        host.whileSending = { [unowned runner] in await runner.endEarly() }
        await runner.start()
        await runner.settled()
        #expect(host.runs == [OutboxRun(sent: 1)])
    }

    @Test func theUsersOwnStopSaysNothing() async {
        let (runner, _, host) = make([("a", "waiting"), ("b", "waiting")])
        host.whileSending = { [unowned runner] in await runner.stop() }
        await runner.start()
        await runner.settled()
        #expect(runner.jobs.map(\.state) == ["paused"])
        #expect(host.runs.isEmpty)
    }

    @Test func theAppLearnsWhenTheUserSendsPosts() async {
        let (runner, _, host) = make([("a", "paused")])
        await runner.start()
        await runner.settled()
        #expect(host.started == 0)
        await runner.resume()
        await runner.settled()
        #expect(host.started == 1)
        // Nothing is left to send.
        await runner.resume()
        #expect(host.started == 1)
    }

    @Test func nothingIsSentBeforeWhatAQuitLeftIsSettled() async throws {
        let (runner, keeper, _) = make([])
        try await runner.add(
            [OutboxItem(site: site.id.uuidString, collection: "posts", path: "a", title: "a", dest: "devto", account: "me", text: "", anyway: false, embed: "")],
            first: true)
        await runner.settled()
        #expect(await keeper.sent.isEmpty)
        await runner.start()
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent == ["a"])
        #expect(await keeper.recovered == 1)
    }

    @Test func aSiteOrAnAccountThatIsNotHereIsNotAskedFor() async {
        let (runner, keeper, host) = make([("a", "waiting")])
        host.signedIn = false
        host.outboxSites = []
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent.isEmpty)
        #expect(await keeper.asked.allSatisfy { $0.accounts.isEmpty && $0.sites.isEmpty })
    }

    @Test func aPostWithNoAnswerFromTheCoreIsInDoubt() async {
        let (runner, keeper, host) = make([("a", "waiting")])
        await keeper.failSending(OmasivError(code: "internal", message: "no"))
        await runner.start()
        await runner.settled()
        #expect(runner.jobs.map(\.state) == ["unknown"])
        #expect(host.posted.isEmpty && runner.problem != nil)
    }

    @Test func twoDevicesSendEachPostOnce() async {
        let store = MemoryRecords.Store()
        let states = (0..<6).map { ("p\($0)", "waiting") }
        let (one, first, _) = make(states, records: MemoryRecords(store))
        // Each device has its own id: a claim under the same one is taken for an earlier one of its own.
        let (two, second, _) = make(states, records: MemoryRecords(store), device: "other")
        async let a: Void = one.start()
        async let b: Void = two.start()
        _ = await (a, b)
        await one.settled()
        await two.settled()
        let sent = await first.sent + second.sent
        #expect(sent.sorted() == states.map(\.0))
    }

    @Test func aJobAnotherDeviceTookIsNotSent() async throws {
        let store = MemoryRecords.Store()
        let other = MemoryRecords(store)
        let (runner, keeper, _) = make([("a", "waiting")], records: Interfering(MemoryRecords(store)) {
            _ = try await other.changes()
            _ = try await other.save(["a": "a sending other"])
        })
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent.isEmpty)
        #expect(runner.jobs.map(\.holder) == ["other"])
    }

    @Test func postsWaitWhileICloudCannotBeReached() async {
        let store = MemoryRecords.Store()
        await store.setAway(true)
        let (runner, keeper, _) = make([("a", "waiting")], records: MemoryRecords(store))
        await runner.start()
        for _ in 0..<200 where !runner.waitsForICloud { try? await Task.sleep(for: .milliseconds(5)) }
        #expect(runner.waitsForICloud)
        #expect(await keeper.sent.isEmpty)
        await store.setAway(false)
        runner.wake()
        await runner.settled()
        #expect(await keeper.sent == ["a"])
        #expect(!runner.waitsForICloud)
    }

    @Test func withoutAnAccountOrWithSyncOffTheQueueIsThisDevices() async {
        let (runner, keeper, _) = make([("a", "waiting")], records: NoAccount())
        await runner.start()
        await runner.settled()
        #expect(await keeper.sent == ["a"])
        let store = MemoryRecords.Store()
        await store.setAway(true)
        let (off, kept, host) = make([("a", "waiting")], records: MemoryRecords(store))
        host.sharesOutbox = false
        await off.start()
        await off.settled()
        #expect(await kept.sent == ["a"])
    }
}

/// Another device changes a record just before this one's claim of it.
private actor Interfering: SharedRecords {
    private let records: any SharedRecords
    private let act: @Sendable () async throws -> Void
    private var isDone = false

    init(_ records: any SharedRecords, _ act: @escaping @Sendable () async throws -> Void) {
        (self.records, self.act) = (records, act)
    }
    func changes() async throws -> [String] { try await records.changes() }
    func save(_ payloads: [String: String]) async throws -> [String: String] {
        if !isDone, payloads.values.contains(where: { $0.contains(" sending ") }) {
            isDone = true
            try await act()
        }
        return try await records.save(payloads)
    }
    func startOver() async { await records.startOver() }
}

private struct NoAccount: SharedRecords {
    func changes() async throws -> [String] { throw NoCloudAccount() }
    func save(_ payloads: [String: String]) async throws -> [String: String] { throw NoCloudAccount() }
    func startOver() async {}
}

@Suite("The Outbox on screen")
struct OutboxTextTests {
    @Test(arguments: [(0, "less than a minute"), (60, "about 1 min"), (61, "about 2 min"), (3600, "about 1 h"), (3700, "about 1 h 2 min")])
    func aDurationIsShort(seconds: Int, text: String) { #expect(OutboxText.duration(seconds) == text) }

    @Test func theHeadingCountsWhatIsLeft() {
        let jobs = [job("a", "sending"), job("b", "waiting"), job("c", "paused")]
        #expect(OutboxText.summary(jobs, seconds: 60, waitsForICloud: false) == "2 left, about 1 min")
        #expect(OutboxText.summary(jobs, seconds: 60, waitsForICloud: true) == "2 left, waiting for iCloud")
        #expect(OutboxText.summary([jobs[2]], seconds: 0, waitsForICloud: false) == "1 paused")
    }

    @Test func aJobSaysWhereItStandsAndWhy() {
        #expect(OutboxText.status(job("a", "sending", holder: "me"), device: "me") == "Sending")
        #expect(OutboxText.status(job("a", "sending", holder: "mac"), device: "me") == "Sending from another device")
        #expect(OutboxText.reason(job("a", "waiting", reason: "slow down")) == nil)
        #expect(OutboxText.reason(job("a", "failed", reason: "too long")) == "too long")
        #expect(OutboxText.reason(job("a", "signedOut", dest: "devto")) == "Signed out of dev.to.")
        #expect(OutboxText.reason(job("a", "leftOut", code: "skipped")) == "The post is marked not to go to Fediverse.")
        #expect(OutboxText.retry(job("a", "unknown")) == "Post Again")
    }

    @Test func thePartsListAFewAndHideWhatIsPosted() {
        let (one, two) = (UUID(), UUID())
        var jobs = (0..<7).map { job("w\($0)", "waiting", site: one) }
        jobs += [job("s", "sending", site: one), job("p", "posted", site: one), job("f", "failed", site: two)]
        let parts = OutboxPart.make(jobs, site: nil, showsAll: false)
        #expect(parts.map(\.id) == [.goingOut, .needsUser])
        #expect(parts[0].jobs.map(\.id) == ["s", "w0", "w1", "w2", "w3"] && parts[0].hidden == 3)
        #expect(OutboxPart.make(jobs, site: nil, showsAll: true)[0].hidden == 0)
        #expect(OutboxPart.make(jobs, site: two, showsAll: false).map(\.id) == [.needsUser])
        #expect(OutboxPart.make([jobs[8]], site: nil, showsAll: false).isEmpty)
        #expect(OutboxText.removal(jobs, of: one) == " 8 posts in the Outbox won't be sent.")
        #expect(OutboxText.removal([jobs[8]], of: one) == "")
    }

    @Test func waitingMovesTheProgressButNeverFinishesIt() {
        #expect(OutboxProgress(done: 1, total: 4, waited: 0.5).fraction == 0.375)
        #expect(OutboxProgress(done: 3, total: 4, waited: 1).fraction < 1)
        #expect(OutboxProgress(done: 12, total: 40).subtitle == "12 of 40")
        #expect(OutboxProgress().fraction == 0)
    }

    private func post(_ path: String, _ dest: String, images: Int64 = 0, warnings: [String] = []) -> OutboxReviewPost {
        OutboxReviewPost(
            collection: "posts", path: path, title: path, dest: dest, account: "me", text: "", count: 0, limit: 0, images: images,
            whole: false, draft: false, warnings: warnings)
    }

    @Test func aPostOfPicturesSaysHowManyGo() {
        #expect(post("a", "bluesky", images: 1).content == "1 picture")
        #expect(post("a", "bluesky", images: 3, warnings: ["a.png is left out"]).content == "2 pictures")
    }

    @Test func aReviewSaysWhatGoesAndWhatStays() {
        let review = OutboxReview(
            posts: [post("a", "bluesky"), post("a", "devto"), post("b", "bluesky"), post("c", "bluesky")], posted: 3,
            queued: 0, skipped: 1, drafts: 0, tooLong: 0)
        let plan = OutboxPlan(review, signedOut: ["devto|me"], skipped: ["bluesky|c"])
        #expect(plan.posts.count == 3 && plan.chosen.map(\.path) == ["a", "b"])
        #expect(plan.summary == "2 to Bluesky, in less than a minute.")
        #expect(plan.leftOut == ["3 already posted", "1 marked not to be posted there", "1 with no sign-in on this device"])
        #expect(OutboxPlan.queueTitle(1) == "Queue 1 Post" && OutboxPlan.queueTitle(38) == "Queue 38 Posts")
    }

    @Test func aFediverseAccountIsMatchedWithItsServer() {
        let form = CrossPostForm(
            FediverseSettings(acct: "sid", instance: "https://mastodon.social", url: "", key: "", collections: []))
        #expect(form.identity == "sid@mastodon.social")
    }

    @Test func aDeviceKeepsItsID() throws {
        let folder = FileManager.default.temporaryDirectory.appendingPathComponent(UUID().uuidString)
        let id = OutboxDevice.id(in: folder)
        #expect(OutboxDevice.id(in: folder) == id)
        let file = folder.appendingPathComponent("outbox-device")
        #expect(try file.resourceValues(forKeys: [.isExcludedFromBackupKey]).isExcludedFromBackup == true)
    }
}
