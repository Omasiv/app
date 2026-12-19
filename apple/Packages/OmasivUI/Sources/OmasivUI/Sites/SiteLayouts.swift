import SwiftUI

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

    /// Health is one full-width list on the phone and every Duo posture (ADR 0124). The Mac and the iPad take its column
    /// from the split view, and do not read this (ADR 0111).
    private static let fullWidth = Dictionary(
        uniqueKeysWithValues: LayoutFamily.allCases.map { ($0, FamilyLayout(landscape: .single, portrait: .single)) })

    static let registry = LayoutRegistry<SiteLayoutScreen>([
        .overview: page,
        .health: fullWidth,
        .deploys: page,
    ])
}

/// The margin a site page keeps from the window's edge, shared by the overview and the site list so their edges line up
/// (ADR 0118). The iPad's windows are narrower than the Mac's, so the margin is smaller there.
enum SitePageMetrics {
    static func margin(for target: LayoutTarget) -> CGFloat {
        target == .iPad ? 20 : 24
    }

    /// On the iPad the page starts at the title's edge, so the content is left-aligned. The Mac centres it.
    static func alignment(for target: LayoutTarget) -> Alignment {
        target == .iPad ? .leading : .center
    }
}
