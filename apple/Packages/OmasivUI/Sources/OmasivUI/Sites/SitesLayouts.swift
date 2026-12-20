/// The sites screen laid out through the registry (ADR 0105): the sites list beside the open site in a split, and one
/// column otherwise. The Mac keeps its own sidebar (NavigationSplitView) and does not read this registry yet.
/// The `tablet` entries serve the Duo full-open posture only. The iPad's sidebar (ADR 0107, 0108) does not read them,
/// so the two have their own layouts now.
enum SitesLayoutScreen: LayoutScreen {
    case siteList
}

enum SitesLayouts {
    static let registry = LayoutRegistry<SitesLayoutScreen>([
        .siteList: [
            .mac: FamilyLayout(landscape: .split(.fraction(1.0 / 3.0)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            // As wide as the Library's, so the panel stays the same from tab to tab.
            .tablet: FamilyLayout(landscape: .split(.fraction(0.4)), portrait: .single),
        ]
    ])
}
