import OmasivInbox
import OmasivUI
import SwiftUI

@main struct MyApp: App {
    #if os(iOS)
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    #else
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    #endif

    init() { Self.takeControls() }

    // One main window on the Mac: a second one would have its own copy of the sites and the settings (ADR 0236).
    #if os(macOS)
    var body: some Scene {
        Window("Omasiv", id: "main") {
            ContentView()
        }
        .commands { AppCommands() }
        // The live preview (ADR 0267). A post opens it, so it is not in the Window menu.
        Window("Site Preview", id: SitePreviewWindow.id) {
            if let model = try? RunningApp.model() { SitePreviewWindow(model: model) }
        }
        .defaultSize(width: 1000, height: 760)
        .commandsRemoved()
    }
    #else
    var body: some Scene {
        WindowGroup {
            ContentView()
        }
        .commands { AppCommands() }
    }
    #endif

    /// Goes where a control leads (ADR 0285). It can be what started the app, so this is before anything else.
    private static func takeControls() {
        WidgetLink.open = { try? RunningApp.model().open($0) }
    }
}

#if os(iOS)
import UIKit

/// Registers for the CloudKit pushes that announce a change to the device state (ADR 0122).
final class AppDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        application.registerForRemoteNotifications()
        // Both before the launch ends: a tap or a turn in the background can be what started the app (ADR 0259).
        _ = SystemNotifier.shared
        RefreshTask.register {
            // Before the first unlock the app can't read its data yet.
            guard let app = try? RunningApp.model() else { return Date().addingTimeInterval(15 * 60) }
            return await app.lookInBackground()
        }
        return true
    }

    func application(_ application: UIApplication, didReceiveRemoteNotification userInfo: [AnyHashable: Any],
                     fetchCompletionHandler completionHandler: @escaping (UIBackgroundFetchResult) -> Void) {
        Task { @MainActor in
            CloudChanges.received()
            completionHandler(.newData)
        }
    }
}
#else
import AppKit
import CoreSpotlight

/// Registers for the CloudKit pushes that announce a change to the device state (ADR 0122).
final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        NSWindow.allowsAutomaticWindowTabbing = false
        NSApplication.shared.registerForRemoteNotifications()
        // Before the launch ends: a tap can be what started the app (ADR 0259).
        _ = SystemNotifier.shared
    }

    /// An app with one window would quit when it closes. This one stays, as it did, and its Dock icon opens the window again.
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { false }

    /// A click on a result in Spotlight (ADR 0284), which may not reach the window's own handler on the Mac.
    func application(_ application: NSApplication, continue activity: NSUserActivity,
                     restorationHandler: @escaping ([any NSUserActivityRestoring]) -> Void) -> Bool {
        guard activity.activityType == CSSearchableItemActionType, let id = SystemSpotlight.item(of: activity),
              let app = try? RunningApp.model() else { return false }
        app.open(systemItem: id)
        return true
    }

    /// A click on a widget (ADR 0285), which may not reach the window's own handler either.
    func application(_ application: NSApplication, open urls: [URL]) {
        for url in urls { try? RunningApp.model().open(link: url) }
    }

    func application(_ application: NSApplication, didReceiveRemoteNotification userInfo: [String: Any]) {
        Task { @MainActor in CloudChanges.received() }
    }
}
#endif
