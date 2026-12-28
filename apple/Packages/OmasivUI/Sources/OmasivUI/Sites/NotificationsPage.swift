import SwiftUI

/// What the user is notified of on this device, and whether the system allows it (ADR 0259).
struct NotificationsPage: View {
    let model: AppModel
    @Environment(\.openURL) private var openURL

    private var desk: NotificationDesk { model.notifications }

    var body: some View {
        Form {
            Section {
                Toggle("Cross-posts", isOn: isOn(.crossPosts)).toggleStyle(.switch)
                Toggle("Builds after I publish", isOn: isOn(.builds)).toggleStyle(.switch)
                Toggle(isOn: isOn(.replies)) {
                    Text("New replies")
                    if !desk.isAvailable(.replies) { Text("Needs a Bluesky or Fediverse account.") }
                }
                .toggleStyle(.switch)
                .disabled(!desk.isAvailable(.replies))
            } header: {
                Text("Notify me about")
            } footer: {
                Text(Self.whenItLooks)
            }
            .listRowBackground(Palette.sunk)
            // Under the switches, so that they stay where they are when these go.
            if desk.permission != .allowed {
                Section { permission }.listRowBackground(Palette.sunk)
            }
            if desk.isRefreshOff {
                Section {
                    StatusNote(
                        text: "Background App Refresh is off for Omasiv, so it can't look for builds and replies.",
                        isProblem: true)
                }
                .listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .navigationTitle("Notifications")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
        .task { await desk.readPermission() }
    }

    private var permission: some View {
        let isRefused = desk.permission == .refused
        return RowWithActions {
            StatusNote(
                text: isRefused
                    ? "The system does not allow notifications from Omasiv."
                    : "The system has not asked you about notifications yet.",
                isProblem: isRefused)
        } actions: {
            if isRefused {
                Button("Open Settings") { if let url = Self.systemSettings { openURL(url) } }
            } else {
                Button("Allow") { Task { await desk.ask() } }
            }
        }
    }

    private func isOn(_ kind: NotificationKind) -> Binding<Bool> {
        Binding(get: { desk.isOn(kind) && desk.isAvailable(kind) }, set: { desk.set(kind, $0) })
    }

    private static var whenItLooks: String {
        #if os(macOS)
            "Omasiv looks while it is open, also with its window closed."
        #else
            "On \(UIDevice.current.userInterfaceIdiom == .pad ? "iPad" : "iPhone"), the system decides when Omasiv may look for builds and replies. They can come hours late, and not at all after you force-quit the app."
        #endif
    }

    /// The app's own page in the system's notification settings.
    private static var systemSettings: URL? {
        #if os(macOS)
            URL(
                string: "x-apple.systempreferences:com.apple.Notifications-Settings.extension?id="
                    + (Bundle.main.bundleIdentifier ?? ""))
        #else
            URL(string: UIApplication.openNotificationSettingsURLString)
        #endif
    }
}
