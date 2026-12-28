import Foundation

/// Whether the system lets the app notify.
public enum NotificationPermission: Sendable {
    case notAsked
    case refused
    case allowed
}

/// Where a tap on a notification leads. It is kept in the notification, so it also works after a quit.
public enum NotificationPlace: Codable, Equatable, Sendable {
    case activity
    /// A site's Deploys.
    case deploys(UUID)
    /// One row of My Posts. `site` is "" for a post from elsewhere.
    case myPost(key: String, site: String, collection: String, path: String)
    case myPosts
}

/// One notification. A later one with the same id takes its place.
public struct AppNotification: Equatable, Sendable {
    public let id: String
    public let title: String
    public let body: String
    public let place: NotificationPlace
}

/// The system's notifications (ADR 0259). The app's is `SystemNotifier`; the tests have a stand-in.
@MainActor
public protocol Notifier: AnyObject {
    /// The user has the app in front of them, so it says nothing outside itself.
    var isInFront: Bool { get }
    /// The system can start the app to look for builds and replies. Always so on the Mac, where the app looks while it is open.
    var canLook: Bool { get }
    /// Called with where a tap leads. A tap from before this was set is kept for it.
    var onOpen: ((NotificationPlace) -> Void)? { get set }
    func permission() async -> NotificationPermission
    /// Asks the user. The system shows the question once, and later answers with what was chosen.
    func ask() async -> NotificationPermission
    func send(_ notification: AppNotification) async
    /// Takes a notification away that was shown before.
    func takeAway(_ id: String)
}
