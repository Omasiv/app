import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@MainActor
final class FakeNotifier: Notifier {
    var isInFront = false
    var canLook = true
    var onOpen: ((NotificationPlace) -> Void)?
    var now: NotificationPermission
    /// What the user answers.
    var answer = NotificationPermission.allowed
    var asked = 0
    var shown: [AppNotification] = []

    init(_ now: NotificationPermission = .allowed) { self.now = now }

    func permission() async -> NotificationPermission { now }
    func ask() async -> NotificationPermission {
        asked += 1
        now = answer
        return now
    }
    func send(_ notification: AppNotification) async {
        takeAway(notification.id)
        shown.append(notification)
    }
    func takeAway(_ id: String) { shown.removeAll { $0.id == id } }
}

@MainActor
private final class FakeNotificationHost: NotificationHost {
    var notifiedSites: [Site]
    var hasReplyAccounts = true
    var isOnline = true
    /// How each site's publish ended. None is a host that can't be read.
    var outcomes: [UUID: String] = [:]
    var replies: [NewReplies] = []
    var asked: [String] = []

    init(_ sites: [Site] = []) { notifiedSites = sites }

    func canReach() async -> Bool { isOnline }
    func buildOutcome(_ watch: DeployWatch, of site: Site) async throws -> String {
        asked.append("build \(watch.commit)")
        guard let out = outcomes[site.id] else { throw OmasivError(code: "offline", message: "") }
        return out
    }
    func findNewReplies() async throws -> [NewReplies] {
        asked.append("replies")
        defer { replies = [] }
        return replies
    }
}

private func replies(_ key: String, _ count: Int, title: String = "A walk") -> NewReplies {
    NewReplies(
        subject: MyPostSubject(.myPost(key: key, site: "", collection: "", path: ""))!, title: title, count: count)
}

@Suite("Notifications of builds and replies")
@MainActor
struct LookTests {
    private let file = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true).appendingPathComponent("device-settings.json")
    private let start = Date(timeIntervalSince1970: 1_800_000_000)
    private let blog = Site(id: UUID(), name: "blog", url: "", deployHost: "netlify")

    private func desk(_ system: FakeNotifier, _ host: FakeNotificationHost) -> NotificationDesk {
        let desk = NotificationDesk(notifier: system, file: file)
        desk.host = host
        return desk
    }

    @Test(arguments: [
        ("success", "blog is live", "Your changes are on the site"),
        ("failure", "blog didn't build", "Open its log to see why"),
        ("canceled", "blog's build was cancelled", ""),
    ])
    func anEndedBuildIsToldOnce(status: String, title: String, body: String) async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost([blog]))
        let desk = desk(system, host)
        desk.watch(blog, commit: "c1", now: start)
        host.outcomes[blog.id] = "active"
        await desk.look([.builds], now: start)
        #expect(system.shown.isEmpty && desk.watches.count == 1)
        host.outcomes[blog.id] = status
        await desk.look([.builds], now: start)
        #expect(system.shown.map(\.title) == [title] && system.shown.map(\.body) == [body])
        #expect(system.shown.first?.place == .deploys(blog.id))
        #expect(desk.watches.isEmpty)
        desk.takeAway(.deploys(blog.id))
        #expect(system.shown.isEmpty)
    }

    @Test func aWatchOutlivesARestartAndALaterPublishReplacesIt() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost([blog]))
        let first = desk(system, host)
        first.watch(blog, commit: "c1", now: start)
        first.watch(blog, commit: "c2", now: start)
        let second = desk(system, host)
        #expect(second.watches.map(\.commit) == ["c2"])
        host.outcomes[blog.id] = "success"
        await second.look([.builds], now: start)
        #expect(desk(system, host).watches.isEmpty)
    }

    @Test func aHostThatCantBeReadIsAskedAgainForADay() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost([blog]))
        let desk = desk(system, host)
        desk.watch(blog, commit: "c1", now: start)
        await desk.look([.builds], now: start.addingTimeInterval(3600))
        #expect(desk.watches.count == 1)
        await desk.look([.builds], now: start.addingTimeInterval(25 * 3600))
        #expect(desk.watches.isEmpty && system.shown.isEmpty)
        #expect(host.asked == ["build c1"])
    }

    @Test func aSiteWithoutAHostOrWithItsKindOffIsNotWatched() {
        let host = FakeNotificationHost([blog])
        let desk = desk(FakeNotifier(), host)
        desk.watch(Site(id: UUID(), name: "plain", url: ""), commit: "c1", now: start)
        desk.watch(blog, commit: "", now: start)
        #expect(desk.watches.isEmpty)
        desk.watch(blog, commit: "c1", now: start)
        desk.set(.builds, false)
        #expect(desk.watches.isEmpty)
        desk.watch(blog, commit: "c1", now: start)
        #expect(desk.watches.isEmpty)
    }

    @Test func aRemovedSiteIsNoLongerWatched() async {
        let host = FakeNotificationHost([blog])
        let desk = desk(FakeNotifier(), host)
        desk.watch(blog, commit: "c1", now: start)
        host.notifiedSites = []
        await desk.look([.builds], now: start)
        #expect(desk.watches.isEmpty && host.asked.isEmpty)
    }

    @Test func whatIsFoundInFrontIsNotToldLater() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost([blog]))
        system.isInFront = true
        let desk = desk(system, host)
        desk.watch(blog, commit: "c1", now: start)
        host.outcomes[blog.id] = "success"
        host.replies = [replies("a", 1)]
        await desk.look(now: start)
        system.isInFront = false
        await desk.look(now: start)
        #expect(system.shown.isEmpty)
    }

    @Test func openingTheDeploysEndsItsWatch() async {
        let docs = Site(id: UUID(), name: "docs", url: "", deployHost: "netlify")
        let (system, host) = (FakeNotifier(), FakeNotificationHost([blog, docs]))
        system.isInFront = true
        let desk = desk(system, host)
        desk.watch(blog, commit: "c1", now: start)
        desk.watch(docs, commit: "c2", now: start)
        host.outcomes = [blog.id: "success", docs.id: "success"]
        await desk.lookAtBuild(of: blog.id, now: start)
        #expect(desk.watches.map(\.site) == [docs.id] && host.asked == ["build c1"])
    }

    @Test func eachPostWithRepliesHasItsNotification() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost())
        host.replies = [replies("a", 1), replies("b", 3, title: "Trains")]
        await desk(system, host).look([.replies], now: start)
        #expect(system.shown.map(\.title) == ["1 new reply", "3 new replies"])
        #expect(system.shown.map(\.body) == ["A walk", "Trains"])
        #expect(system.shown.first?.place == .myPost(key: "a", site: "", collection: "", path: ""))
    }

    @Test func manyPostsWithRepliesShareOne() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost())
        let desk = desk(system, host)
        host.replies = ["a", "b", "c"].map { replies($0, 1) }
        await desk.look([.replies], now: start)
        #expect(system.shown.count == 3)
        system.shown = []
        host.replies = ["a", "b", "c", "d"].map { replies($0, 3) }
        await desk.look([.replies], now: start)
        #expect(system.shown.map(\.title) == ["12 new replies on 4 posts"])
        #expect(system.shown.first?.place == .myPosts)
    }

    @Test func aKindThatIsOffOrOutOfReachIsNotLookedFor() async {
        let host = FakeNotificationHost([blog])
        let desk = desk(FakeNotifier(), host)
        desk.watch(blog, commit: "c1", now: start)
        host.isOnline = false
        #expect(await desk.look(now: start) == false)
        host.isOnline = true
        host.hasReplyAccounts = false
        await desk.look([.replies], now: start)
        host.hasReplyAccounts = true
        desk.set(.replies, false)
        await desk.look([.replies], now: start)
        #expect(host.asked.isEmpty)
    }

    @Test func turningRepliesOnStartsFromThen() async {
        let (system, host) = (FakeNotifier(), FakeNotificationHost())
        let desk = desk(system, host)
        desk.set(.replies, false)
        host.isOnline = false
        desk.set(.replies, true)
        host.isOnline = true
        host.replies = [replies("a", 5)]
        await desk.look([.replies], now: start)
        #expect(system.shown.isEmpty, "the first look after it only counts")
        host.replies = [replies("a", 1)]
        await desk.look([.replies], now: start)
        #expect(system.shown.map(\.title) == ["1 new reply"])
    }

    @Test func thePhonesNextTurnIsForWhatComesFirst() async {
        let host = FakeNotificationHost([blog])
        let desk = desk(FakeNotifier(), host)
        #expect(desk.nextTurn(now: start) == start.addingTimeInterval(15 * 60))
        await desk.look([.replies], now: start.addingTimeInterval(-300))
        #expect(desk.nextTurn(now: start) == start.addingTimeInterval(10 * 60))
        desk.watch(blog, commit: "c1", now: start)
        #expect(desk.nextTurn(now: start) == start.addingTimeInterval(120))
        #expect(desk.nextTurn(now: start.addingTimeInterval(600)) == start.addingTimeInterval(600))
        desk.set(.builds, false)
        host.hasReplyAccounts = false
        #expect(desk.nextTurn(now: start) == nil)
    }

    @Test func aTapIsKeptUntilTheAppCanGoThere() {
        let system = FakeNotifier()
        let desk = NotificationDesk(notifier: system, file: file)
        system.onOpen?(.deploys(blog.id))
        #expect(desk.placeToOpen == .deploys(blog.id))
    }

    @Test func aPlaceOutlivesItsNotification() throws {
        let post = NotificationPlace.myPost(key: "k", site: "s", collection: "c", path: "p")
        for place in [.activity, .deploys(blog.id), post, .myPosts] {
            #expect(NotificationPlace(info: place.info) == place)
        }
        #expect(NotificationPlace(info: [:]) == nil)
    }

    @Test func aPublishIsWatchedAndAskedFor() async throws {
        let system = FakeNotifier(.notAsked)
        let device = Device(notifier: system)
        let site = SyncedSite(id: UUID(), name: "blog", url: "https://github.com/a/blog", updatedAt: start)
        try device.seed(DeviceState(sites: [site]))
        let model = await device.launch()
        var blog = try #require(model.sites.first)
        blog.deployHost = "netlify"
        // Read at once: the Mac's own look drops it, as the site has no host in the app's list.
        model.published(blog, commit: "c1")
        #expect(model.notifications.watches.map(\.commit) == ["c1"])
        for _ in 0..<200 where system.asked == 0 { try? await Task.sleep(for: .milliseconds(5)) }
        #expect(system.asked == 1)
        // A site without a deploy host has no build to tell of.
        let other = FakeNotifier(.notAsked)
        let plain = await Device(notifier: other).launch()
        plain.published(Site(id: UUID(), name: "plain", url: ""), commit: "c1")
        try? await Task.sleep(for: .milliseconds(20))
        #expect(other.asked == 0)
    }
}

@Suite("Notifications")
@MainActor
struct NotificationTests {
    private let file = FileManager.default.temporaryDirectory
        .appendingPathComponent(UUID().uuidString, isDirectory: true).appendingPathComponent("device-settings.json")

    private func desk(_ notifier: FakeNotifier) -> NotificationDesk { NotificationDesk(notifier: notifier, file: file) }

    @Test(arguments: [
        (OutboxRun(sent: 1), "Cross-posts sent", "1 post is out"),
        (OutboxRun(sent: 3), "Cross-posts sent", "3 posts are out"),
        (OutboxRun(sent: 2, needsUser: 1), "Cross-posts need you", "2 sent, 1 needs you"),
        (OutboxRun(sent: 2, needsUser: 3), "Cross-posts need you", "2 sent, 3 need you"),
        (OutboxRun(needsUser: 1), "Cross-posts need you", "1 post needs you"),
        (OutboxRun(needsUser: 2), "Cross-posts need you", "2 posts need you"),
        (OutboxRun(paused: 1), "Cross-posts paused", "1 still waits. Open Omasiv to go on"),
        (OutboxRun(paused: 4), "Cross-posts paused", "4 still wait. Open Omasiv to go on"),
    ])
    func aRunHasItsWords(run: OutboxRun, title: String, body: String) {
        let words = NotificationText.words(run)
        #expect(words?.title == title && words?.body == body)
    }

    @Test func aRunWithNothingToSayHasNoWords() { #expect(NotificationText.words(OutboxRun()) == nil) }

    @Test func aLaterRunTakesThePlaceOfTheFirst() async {
        let system = FakeNotifier()
        let desk = desk(system)
        await desk.tell(OutboxRun(sent: 1))
        await desk.tell(OutboxRun(sent: 2))
        #expect(system.shown.map(\.body) == ["2 posts are out"])
        desk.takeAway(.activity)
        #expect(system.shown.isEmpty)
    }

    @Test func nothingIsToldInFront() async {
        let system = FakeNotifier()
        system.isInFront = true
        await desk(system).tell(OutboxRun(sent: 1))
        #expect(system.shown.isEmpty)
    }

    @Test func aKindThatIsOffIsNeitherToldNorAskedFor() async {
        let system = FakeNotifier(.notAsked)
        let desk = desk(system)
        desk.set(.crossPosts, false)
        await desk.askIfNeeded(for: .crossPosts)
        await desk.tell(OutboxRun(sent: 1))
        #expect(system.asked == 0 && system.shown.isEmpty)
    }

    @Test func aSwitchIsOnAtFirstAndIsKept() throws {
        #expect(desk(FakeNotifier()).isOn(.crossPosts))
        try DeviceSettingsStore(file: file).change { $0.notificationsOff = ["later"] }
        desk(FakeNotifier()).set(.crossPosts, false)
        #expect(!desk(FakeNotifier()).isOn(.crossPosts))
        // A kind this build does not know stays as it was.
        #expect(try DeviceSettingsStore(file: file).load().notificationsOff == ["crossPosts", "later"])
        desk(FakeNotifier()).set(.crossPosts, true)
        #expect(desk(FakeNotifier()).isOn(.crossPosts))
    }

    @Test func theUserIsAskedOnce() async {
        let system = FakeNotifier(.notAsked)
        system.answer = .refused
        let desk = desk(system)
        await desk.askIfNeeded(for: .crossPosts)
        await desk.askIfNeeded(for: .crossPosts)
        #expect(system.asked == 1)
        #expect(desk.permission == .refused)
        // The switch keeps its value.
        #expect(desk.isOn(.crossPosts))
    }

    @Test func theSettingsRowSaysWhereItStands() async {
        let system = FakeNotifier()
        let desk = desk(system)
        await desk.readPermission()
        #expect(desk.state == "On")
        system.now = .refused
        await desk.readPermission()
        #expect(desk.state == "Not allowed")
        for kind in NotificationKind.allCases { desk.set(kind, false) }
        #expect(desk.state == "Off")
    }

    @Test func theAppAsksWhenPostsAreSentAndTellsHowARunEnded() async {
        let system = FakeNotifier(.notAsked)
        let model = AppModel(
            dataDir: file.deletingLastPathComponent(), credentials: MemoryCredentialStore(),
            signIn: SignInClient(gitHubClientID: "", gitLabClientID: ""), cloud: MemoryStateBacking(),
            namespace: "test", notifier: system)
        model.outboxStarted()
        for _ in 0..<200 where system.asked == 0 { try? await Task.sleep(for: .milliseconds(5)) }
        #expect(system.asked == 1)
        await model.outboxEnded(OutboxRun(sent: 1))
        #expect(system.shown.map(\.title) == ["Cross-posts sent"])
    }
}
