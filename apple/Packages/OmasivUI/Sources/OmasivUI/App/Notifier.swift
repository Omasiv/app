import Foundation

/// Whether the system lets the app notify.
public enum NotificationPermission: Sendable {
    case notAsked
    case refused
    case allowed
}

/// One notification. A later one with the same id takes its place.
public struct AppNotification: Equatable, Sendable {
    public let id: String
    public let title: String
    public let body: String
}

/// The system's notifications (ADR 0259). The app's is `SystemNotifier`; the tests have a stand-in.
@MainActor
public protocol Notifier: AnyObject {
    /// The user has the app in front of them, so it says nothing outside itself.
    var isInFront: Bool { get }
    func permission() async -> NotificationPermission
    /// Asks the user. The system shows the question once, and later answers with what was chosen.
    func ask() async -> NotificationPermission
    func send(_ notification: AppNotification) async
    /// Takes a notification away that was shown before.
    func takeAway(_ id: String)
}
