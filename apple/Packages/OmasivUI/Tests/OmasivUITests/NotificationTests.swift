import Foundation
import OmasivKit
import OmasivSync
import Testing

@testable import OmasivUI

@MainActor
private final class FakeNotifier: Notifier {
    var isInFront = false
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
        desk.takeAway(.crossPosts)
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
        desk.set(.crossPosts, false)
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
