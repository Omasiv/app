import SwiftUI

/// The first screen: the onboarding while there are no sites, then the site list. The same on the Mac, iPhone and iPad.
public struct OmasivRootView: View {
    let model: AppModel
    /// UIKit's hinge status as a raw value, nil until it reports one. Only folding iPhones report it.
    @State private var hingeStatus: Int?

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        content
            .background(Palette.page.ignoresSafeArea())
            .tint(Palette.accent)
            #if os(iOS)
            .background {
                if #available(iOS 27.1, *) {
                    HingeReader(status: $hingeStatus)
                        .frame(width: 0, height: 0)
                }
            }
            #endif
            .environment(\.layoutTarget, layoutTarget)
    }

    /// The target every screen is laid out for: the platform, and the hinge posture where UIKit reports one (ADR 0105).
    private var layoutTarget: LayoutTarget {
        LayoutTarget.resolve(platform: LayoutPlatform.current, posture: hingePosture)
    }

    private var hingePosture: HingePosture {
        #if os(iOS)
        if #available(iOS 27.1, *) { return HingePosture(hingeStatus: hingeStatus) }
        #endif
        return .none
    }

    @ViewBuilder
    private var content: some View {
        if !model.loaded {
            ProgressView()
        } else if let problem = model.problem, model.sites.isEmpty {
            ContentUnavailableView("Could not read your sites", systemImage: "exclamationmark.triangle",
                                   description: Text(problem))
        } else if model.sites.isEmpty {
            OnboardingView(model: model)
        } else {
            SitesHome(model: model)
        }
    }
}
