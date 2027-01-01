import OSLog
import UserNotifications

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// The system's notifications (ADR 0259).
@MainActor
public final class SystemNotifier: NSObject, Notifier {
    /// Read at each use: it needs the app's bundle, which tests don't have.
    private var center: UNUserNotificationCenter { .current() }
    private static let log = Logger(subsystem: "app.omasiv", category: "notifications")

    /// Touch it before the launch ends: the system tells the delegate of then of the tap that started the app.
    public static let shared = SystemNotifier()

    private override init() {
        super.init()
        center.delegate = self
    }

    /// The Mac's app can be the active one with its window closed, and then nothing shows what happened.
    public var isInFront: Bool {
        #if os(macOS)
            NSApplication.shared.isActive && NSApplication.shared.windows.contains { $0.isVisible && $0.canBecomeMain }
        #else
            UIApplication.shared.applicationState == .active
        #endif
    }

    public var canLook: Bool {
        #if os(macOS)
            true
        #else
            UIApplication.shared.backgroundRefreshStatus == .available
        #endif
    }

    public var onOpen: ((NotificationPlace) -> Void)? {
        didSet {
            guard let onOpen, let place = tapped else { return }
            tapped = nil
            onOpen(place)
        }
    }
    /// Where a tap leads that came before the app could go there.
    private var tapped: NotificationPlace?

    private func open(_ place: NotificationPlace) {
        if let onOpen { onOpen(place) } else { tapped = place }
        Self.bringWindowBack()
    }

    /// With its window closed the Mac's app is opened again, as from the Dock, which brings the window back.
    static func bringWindowBack() {
        #if os(macOS)
            if !NSApplication.shared.windows.contains(where: { $0.isVisible && $0.canBecomeMain }) {
                NSWorkspace.shared.openApplication(at: Bundle.main.bundleURL, configuration: .init())
            }
        #endif
    }

    public func permission() async -> NotificationPermission {
        switch await center.notificationSettings().authorizationStatus {
        case .notDetermined: .notAsked
        case .denied: .refused
        default: .allowed
        }
    }

    public func ask() async -> NotificationPermission {
        do {
            _ = try await center.requestAuthorization(options: [.alert, .sound])
        } catch {
            Self.log.error("the permission was not asked: \(error.localizedDescription, privacy: .public)")
        }
        return await permission()
    }

    public func send(_ notification: AppNotification) async {
        let content = UNMutableNotificationContent()
        content.title = notification.title
        content.body = notification.body
        content.sound = .default
        content.userInfo = notification.place.info
        do {
            try await center.add(UNNotificationRequest(identifier: notification.id, content: content, trigger: nil))
        } catch {
            Self.log.error("a notification was not sent: \(error.localizedDescription, privacy: .public)")
        }
    }

    public func takeAway(_ id: String) { center.removeDeliveredNotifications(withIdentifiers: [id]) }
}

extension SystemNotifier: UNUserNotificationCenterDelegate {
    /// `NotificationDesk` sends nothing in front, so what comes here is for an app without a window, or one just opened.
    public nonisolated func userNotificationCenter(
        _ center: UNUserNotificationCenter, willPresent notification: UNNotification
    ) async -> UNNotificationPresentationOptions { [.banner, .list, .sound] }

    public nonisolated func userNotificationCenter(
        _ center: UNUserNotificationCenter, didReceive response: UNNotificationResponse,
        withCompletionHandler completionHandler: @escaping () -> Void
    ) {
        if let place = NotificationPlace(info: response.notification.request.content.userInfo) {
            Task { @MainActor in SystemNotifier.shared.open(place) }
        }
        completionHandler()
    }
}
