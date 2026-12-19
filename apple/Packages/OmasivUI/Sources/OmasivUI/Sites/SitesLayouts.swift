/// The sites screen laid out through the registry (ADR 0105): the sites list beside the open site in a split, and one
/// column otherwise. The Mac keeps its own sidebar (NavigationSplitView) and does not read this registry yet.
enum SitesLayoutScreen: LayoutScreen {
    case siteList
}

enum SitesLayouts {
    static let registry = LayoutRegistry<SitesLayoutScreen>([
        .siteList: [
            .mac: FamilyLayout(landscape: .split(.fraction(1.0 / 3.0)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            .tablet: FamilyLayout(landscape: .split(.fraction(1.0 / 3.0)), portrait: .single),
        ],
    ])
}
