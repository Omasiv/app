import SwiftUI

/// The first screen: the onboarding while there are no sites, then the site list. The same on the Mac, iPhone and iPad.
public struct OmasivRootView: View {
    let model: AppModel
    /// UIKit's hinge status as a raw value, nil until it reports one. Only folding iPhones report it.
    @State private var hingeStatus: Int?
    /// The middle of the window, in window coordinates: the crease of a half-open Duo.
    @State private var creaseX: CGFloat?
    /// What the menus can do in this window (ADR 0236).
    @State private var menus = MenuBoard()
    @Environment(\.horizontalSizeClass) private var sizeClass
    @Environment(\.scenePhase) private var scenePhase

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        content
            .background {
                if paintsWindow { Palette.page.ignoresSafeArea() }
            }
            .tint(Palette.accent)
            #if os(iOS)
                .background {
                    if #available(iOS 27.1, *) {
                        HingeReader(status: $hingeStatus)
                        .frame(width: 0, height: 0)
                    }
                }
            #endif
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.frame(in: .global).midX) { creaseX = proxy.frame(in: .global).midX }
                }
                .ignoresSafeArea()
            }
            .environment(\.layoutTarget, layoutTarget)
            .environment(menus)
            .focusedSceneValue(menus)
            .minding(sheets: menus)
            .environment(\.creaseX, creaseX)
            .onChange(of: scenePhase) { _, phase in
                // Another device may have changed the sites while this one was in the background (ADR 0109).
                if phase == .active {
                    // A window opened since then has the system's theme.
                    model.appearance.theme.apply()
                    // The user may have changed it in the system's settings.
                    Task { await model.notifications.readPermission() }
                    Task {
                        await model.refresh()
                        await model.takeSharedItems()
                        await model.checkIncoming()
                    }
                    Task { await model.sendSharedFiles() }
                    Task { await model.widgets.look(signsIn: true) }
                    startReleases()
                }
            }
            .onChange(of: model.loaded, initial: true) { startReleases() }
            .sheet(item: Bindable(model.releases).whatsNew) { entry in
                WhatsNewSheet(entry: entry) { model.releases.didShowWhatsNew() }
            }
            .task { await model.notifications.readPermission() }
            .keepsSystemInStep(model)
            .task(id: model.loaded) { if model.loaded { await model.takeSharedItems() } }
            .task(id: model.loaded) { if model.loaded { await model.sendSharedFiles() } }
            .onChange(of: model.sites.map { [$0.id.uuidString, $0.name] }) { model.fileShares.offerSites() }
            .onChange(of: scenePhase) { _, phase in
                if phase == .background {
                    Task {
                        await AppModel.finishingInBackground {
                            await model.saveNotes()
                            await model.readMarks.finish()
                            await model.spotlight.finish()
                            await model.widgets.finish()
                        }
                    }
                }
                #if os(iOS)
                    if phase == .background {
                        Task {
                            await AppModel.finishingInBackground {
                                await RefreshTask.ask(for: model.nextTurn())
                            }
                        }
                    }
                #endif
            }
            #if os(macOS)
                .onReceive(NotificationCenter.default.publisher(for: NSApplication.willTerminateNotification)) { _ in
                    model.keepNoteDrafts()
                }
            #endif
            .onChange(of: model.appearance.theme, initial: true) { _, theme in theme.apply() }
    }

    /// Shows what an update brought, and looks for the next one (ADR 0272).
    private func startReleases() {
        guard model.loaded, !model.stateUnreadable else { return }
        model.releases.started(
            hasSites: !model.sites.isEmpty, isWriting: model.openPosts.contains { $0.draft != nil })
        Task { await model.releases.look() }
    }

    /// The target every screen is laid out for: the window's platform (ADR 0108), and the hinge posture where UIKit
    /// reports one (ADR 0105).
    private var layoutTarget: LayoutTarget {
        let platform = LayoutPlatform.forWindow(LayoutPlatform.current, compactWidth: sizeClass == .compact)
        return LayoutTarget.resolve(platform: platform, posture: hingePosture)
    }

    private var hingePosture: HingePosture {
        #if os(iOS)
            if #available(iOS 27.1, *) { return HingePosture(hingeStatus: hingeStatus) }
        #endif
        return .none
    }

    /// On the Mac, the sites split view paints only its detail column, so the sidebar can show the window's translucent
    /// material (ADR 0115). Everything else paints the whole window.
    private var paintsWindow: Bool {
        #if os(macOS)
            return !(model.loaded && !model.sites.isEmpty)
        #else
            return true
        #endif
    }

    @ViewBuilder
    private var content: some View {
        if !model.loaded {
            LaunchLoader()
        } else if model.stateUnreadable, let problem = model.problem {
            ContentUnavailableView(
                "Could not read your sites", systemImage: "exclamationmark.triangle",
                description: Text(problem))
        } else if model.sites.isEmpty {
            OnboardingView(model: model)
        } else {
            SitesHome(model: model)
        }
    }
}
