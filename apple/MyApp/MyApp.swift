import OmasivUI
import SwiftUI

@main struct MyApp: App {
    #if os(iOS)
    @UIApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    #else
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var appDelegate
    #endif

    // One window on the Mac: a second one would have its own copy of the sites and the settings (ADR 0236).
    #if os(macOS)
    var body: some Scene {
        Window("Omasiv", id: "main") {
            ContentView()
        }
        .commands { AppCommands() }
    }
    #else
    var body: some Scene {
        WindowGroup {
            ContentView()
        }
        .commands { AppCommands() }
    }
    #endif
}

#if os(iOS)
import UIKit

/// Registers for the CloudKit pushes that announce a change to the device state (ADR 0122).
final class AppDelegate: NSObject, UIApplicationDelegate {
    func application(_ application: UIApplication, didFinishLaunchingWithOptions options: [UIApplication.LaunchOptionsKey: Any]? = nil) -> Bool {
        application.registerForRemoteNotifications()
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

/// Registers for the CloudKit pushes that announce a change to the device state (ADR 0122).
final class AppDelegate: NSObject, NSApplicationDelegate {
    func applicationDidFinishLaunching(_ notification: Notification) {
        NSWindow.allowsAutomaticWindowTabbing = false
        NSApplication.shared.registerForRemoteNotifications()
    }

    /// An app with one window would quit when it closes. This one stays, as it did, and its Dock icon opens the window again.
    func applicationShouldTerminateAfterLastWindowClosed(_ sender: NSApplication) -> Bool { false }

    func application(_ application: NSApplication, didReceiveRemoteNotification userInfo: [String: Any]) {
        Task { @MainActor in CloudChanges.received() }
    }
}
#endif
