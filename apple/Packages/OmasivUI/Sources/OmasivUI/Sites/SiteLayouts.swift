/// The site's health and deploys pages, laid out through the registry (ADR 0105). They are one column. On the wide
/// targets they read at a readable width rather than stretching across the detail column.
/// The `tablet` entries serve the Duo full-open posture only; the iPad's sidebar (ADR 0107, 0108) has its own layout.
enum SiteLayoutScreen: LayoutScreen {
    case overview
    case health
    case deploys
}

enum SiteLayouts {
    private static let page: [LayoutFamily: FamilyLayout] = [
        .mac: FamilyLayout(landscape: .centred(maxWidth: 640), portrait: .centred(maxWidth: 640)),
        .phone: FamilyLayout(landscape: .single, portrait: .single),
        .book: FamilyLayout(landscape: .centred(maxWidth: 560), portrait: .single),
        .tablet: FamilyLayout(landscape: .centred(maxWidth: 640), portrait: .centred(maxWidth: 640)),
    ]

    static let registry = LayoutRegistry<SiteLayoutScreen>([
        .overview: page,
        .health: page,
        .deploys: page,
    ])
}
