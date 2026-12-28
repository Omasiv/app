import Foundation
import Observation
import OmasivSync

/// What the user can be notified about. Kept as text in the device's settings.
enum NotificationKind: String {
    case crossPosts
}

/// Decides what the user is notified of, and in which words (ADR 0259).
@MainActor
@Observable
final class NotificationDesk {
    /// What the system allowed when it was last asked.
    private(set) var permission = NotificationPermission.notAsked
    private var off: Set<String>
    @ObservationIgnored private let notifier: (any Notifier)?
    @ObservationIgnored private let settings: DeviceSettingsStore

    init(notifier: (any Notifier)?, file: URL) {
        self.notifier = notifier
        settings = DeviceSettingsStore(file: file)
        off = (try? settings.load())?.notificationsOff ?? []
    }

    // MARK: What the settings show

    func isOn(_ kind: NotificationKind) -> Bool { !off.contains(kind.rawValue) }

    /// It holds also when it can't be saved, and is then gone at the next start.
    func set(_ kind: NotificationKind, _ on: Bool) {
        if on { off.remove(kind.rawValue) } else { off.insert(kind.rawValue) }
        let off = off
        try? settings.change { $0.notificationsOff = off.isEmpty ? nil : off }
    }

    /// How the settings' row stands.
    var state: String {
        if !isOn(.crossPosts) { return "Off" }
        return permission == .refused ? "Not allowed" : "On"
    }

    // MARK: The permission

    func readPermission() async {
        guard let notifier else { return }
        permission = await notifier.permission()
    }

    func ask() async {
        guard let notifier else { return }
        permission = await notifier.ask()
    }

    /// Asks when the user first does what can lead to a notification, if they were never asked.
    func askIfNeeded(for kind: NotificationKind) async {
        guard isOn(kind) else { return }
        await readPermission()
        if permission == .notAsked { await ask() }
    }

    // MARK: Telling

    /// What is found in front shows in the app, and is not told later.
    func tell(_ run: OutboxRun) async {
        guard let notifier, isOn(.crossPosts), !notifier.isInFront, let words = NotificationText.words(run)
        else { return }
        await notifier.send(
            AppNotification(id: NotificationKind.crossPosts.rawValue, title: words.title, body: words.body))
    }

    /// The user opened the page that says it.
    func takeAway(_ kind: NotificationKind) { notifier?.takeAway(kind.rawValue) }
}

enum NotificationText {
    /// Nil when there is nothing to tell of.
    static func words(_ run: OutboxRun) -> (title: String, body: String)? {
        if run.paused > 0 {
            let wait = run.paused == 1 ? "waits" : "wait"
            return ("Cross-posts paused", "\(run.paused) still \(wait). Open Omasiv to go on")
        }
        if run.needsUser > 0 {
            let need = run.needsUser == 1 ? "needs you" : "need you"
            return (
                "Cross-posts need you",
                run.sent > 0
                    ? "\(run.sent) sent, \(run.needsUser) \(need)"
                    : "\(run.needsUser) \(run.needsUser == 1 ? "post" : "posts") \(need)"
            )
        }
        guard run.sent > 0 else { return nil }
        return ("Cross-posts sent", run.sent == 1 ? "1 post is out" : "\(run.sent) posts are out")
    }
}
