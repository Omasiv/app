import Foundation
import OmasivKit
import SwiftUI

extension AppModel: NotificationHost {
    var notifiedSites: [Site] { sites }
    var hasReplyAccounts: Bool { !myPosts.accounts.isEmpty }
    func canReach() async -> Bool { await isOnline() }

    func buildOutcome(_ watch: DeployWatch, of site: Site) async throws -> String {
        try await client.deployOutcome(site, commit: watch.commit, since: watch.since).status
    }

    func findNewReplies() async throws -> [NewReplies] { try await myPosts.look() }

    /// A site was published from here: its build is awaited, and the user is asked whether to be told of it.
    func published(_ site: Site, commit: String) {
        guard site.deployHost != nil else { return }
        notifications.watch(site, commit: commit)
        Task { await notifications.askIfNeeded(for: .builds) }
    }

    /// One turn in the background, in a start that may have no window. It returns when the next should be.
    public func lookInBackground() async -> Date? {
        await untilLoaded()
        async let told = notifications.look()
        async let marked: Void = readMarks.sync()
        // The system gives a turn about 30 seconds.
        await widgets.look(signsIn: false, upTo: .seconds(15))
        _ = await (told, marked)
        // What was read on another device leaves them.
        await widgets.finish()
        return nextTurn()
    }
}

extension View {
    /// Takes away the notification that led here, also when the app comes back with the page on screen. A page in a tab
    /// that is not shown leaves it.
    func answers(_ place: NotificationPlace?, in model: AppModel) -> some View {
        modifier(AnswersNotification(model: model, place: place))
    }
}

private struct AnswersNotification: ViewModifier {
    let model: AppModel
    let place: NotificationPlace?
    @Environment(\.scenePhase) private var scenePhase
    @State private var isShown = false

    func body(content: Content) -> some View {
        content
            .onAppear { isShown = true }
            .onDisappear { isShown = false }
            .onChange(of: isShown && scenePhase == .active) { _, isSeen in
                if isSeen, let place { model.notifications.takeAway(place) }
            }
    }
}
