import SwiftUI

/// The first screen: the onboarding while there are no sites, then the site list. The same on the Mac, iPhone and iPad.
public struct OmasivRootView: View {
    let model: AppModel

    public init(model: AppModel) {
        self.model = model
    }

    public var body: some View {
        content
            .background(Palette.page.ignoresSafeArea())
            .tint(Palette.accent)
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
