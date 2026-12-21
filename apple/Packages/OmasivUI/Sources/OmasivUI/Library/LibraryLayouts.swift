import SwiftUI

/// The Library laid out through the registry (ADR 0105, 0132): the list beside the open item, or one column.
enum LibraryLayoutScreen: LayoutScreen {
    case saved
}

enum LibraryLayouts {
    static let registry = LayoutRegistry<LibraryLayoutScreen>([
        .saved: [
            .mac: FamilyLayout(landscape: .split(.fraction(0.38)), portrait: .single),
            .phone: FamilyLayout(landscape: .single, portrait: .single),
            .book: FamilyLayout(landscape: .split(.hinge), portrait: .single),
            .tablet: FamilyLayout(landscape: .split(.fraction(0.4)), portrait: .single),
        ]
    ])

    /// The narrowest space that holds two columns. A Mac window can be wider than tall and still be too small.
    static let splitMinimum: CGFloat = 640

    /// The width of the list beside the open item. Nil with one column.
    static func listWidth(_ shape: LayoutShape, total: CGFloat, minX: CGFloat = 0, crease: CGFloat? = nil) -> CGFloat? {
        guard case .split = shape else { return nil }
        return shape.primaryWidth(total: total, minX: minX, crease: crease)
    }

    static func shape(target: LayoutTarget, size: CGSize) -> LayoutShape {
        guard size.width >= splitMinimum else { return .single }
        return registry.shape(for: .saved, target: target, isLandscape: size.width > size.height) ?? .single
    }
}
