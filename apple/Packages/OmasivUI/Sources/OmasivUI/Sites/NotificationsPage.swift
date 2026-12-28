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
            } header: {
                Text("Notify me about")
            } footer: {
                Text(
                    "When posts have gone out, need you or are paused, and Omasiv is not in front. This applies to this device only."
                )
            }
            .listRowBackground(Palette.sunk)
            // Under the switches, so that they stay where they are when it goes.
            if desk.permission != .allowed {
                Section { permission }.listRowBackground(Palette.sunk)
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
        Binding(get: { desk.isOn(kind) }, set: { desk.set(kind, $0) })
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
