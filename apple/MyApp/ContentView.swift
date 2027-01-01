import CoreSpotlight
import OmasivUI
import SwiftUI

/// The app's root. It takes the running app's model, then shows the first screen.
struct ContentView: View {
    @State private var model: AppModel?
    @State private var startupProblem: String?

    var body: some View {
        Group {
            if let model {
                OmasivRootView(model: model)
            } else if let startupProblem {
                ContentUnavailableView("Omasiv could not start", systemImage: "exclamationmark.triangle",
                                       description: Text(startupProblem))
            } else {
                LaunchLoader()
            }
        }
        .task { start() }
        // A tap on a result in Spotlight (ADR 0284). It can be what started the app.
        .onContinueUserActivity(CSSearchableItemActionType) { activity in
            if let id = SystemSpotlight.item(of: activity) { try? RunningApp.model().open(systemItem: id) }
        }
        // A tap on a widget (ADR 0285).
        .onOpenURL { try? RunningApp.model().open(link: $0) }
    }

    private func start() {
        guard model == nil else { return }
        do {
            let isRunning = RunningApp.isRunning
            let app = try RunningApp.model()
            model = app
            // It may have run without a window since it was read, so this window shows what other devices changed.
            if isRunning { Task { await app.refresh() } }
        } catch {
            startupProblem = error.localizedDescription
        }
    }
}
