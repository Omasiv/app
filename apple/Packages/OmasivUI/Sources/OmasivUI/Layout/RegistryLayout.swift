import SwiftUI

extension View {
    /// Lays this screen out as the registry gives it for the current target and orientation (ADR 0105). The screen's
    /// content is one column, `.single` or `.centred`; a registry split is not rendered here.
    func registryLayout<Screen: LayoutScreen & Sendable>(_ screen: Screen, in registry: LayoutRegistry<Screen>)
        -> some View
    {
        modifier(RegistryLayoutModifier(screen: screen, registry: registry))
    }
}

/// Set on the split view's detail column: a page there already has its column, so the registry does not frame it again
/// (ADR 0111).
private struct InSplitColumnKey: EnvironmentKey {
    static let defaultValue = false
}

extension EnvironmentValues {
    public var inSplitColumn: Bool {
        get { self[InSplitColumnKey.self] }
        set { self[InSplitColumnKey.self] = newValue }
    }
}

/// The margin a screen keeps on each side of its column. A centred column is a readable block inside a wider area, so it
/// keeps a margin; a full-width column keeps the list's own inset.
enum LayoutInset {
    static func horizontal(for shape: LayoutShape) -> CGFloat {
        if case .centred = shape { return 24 }
        return 0
    }

    /// Beside a panel the system gives a form no side margin, so a full-width column's cards would touch the line between
    /// them. This lines them up with the site's tabs. Nil keeps the system's margin.
    static func besidePanel(for shape: LayoutShape, isBesidePanel: Bool) -> CGFloat? {
        isBesidePanel && shape == .single ? 16 : nil
    }
}

extension View {
    /// Gives a form beside a panel its side margin, as `horizontal(for:)` does for a centred column: space around the form.
    /// Never set the form's content margins here. They are counted from the screen's edge, so the cards go under the Duo's
    /// rail, and at zero the form draws its cards square, with no space around their text.
    func marginBesidePanel(_ margin: CGFloat?) -> some View {
        padding(.horizontal, margin ?? 0)
    }
}

private struct RegistryLayoutModifier<Screen: LayoutScreen & Sendable>: ViewModifier {
    let screen: Screen
    let registry: LayoutRegistry<Screen>
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.inSplitColumn) private var inSplitColumn
    @Environment(\.isBesidePanel) private var isBesidePanel
    @State private var isLandscape = false

    @ViewBuilder
    func body(content: Content) -> some View {
        if layoutTarget == .iPad || inSplitColumn {
            // The split view's detail column (the iPad's and the Mac's sidebar layout, ADR 0107, 0111) has already
            // given the screen its column. A centred frame would narrow the scroll view and its nav bar background.
            content.background(Palette.page.ignoresSafeArea())
        } else {
            let shape = registry.shape(for: screen, target: layoutTarget, isLandscape: isLandscape) ?? .single
            AdaptiveScreen(shape: shape) {
                content
                    .marginBesidePanel(LayoutInset.besidePanel(for: shape, isBesidePanel: isBesidePanel))
                    .padding(.horizontal, LayoutInset.horizontal(for: shape))
            }
            .background(Palette.page.ignoresSafeArea())
            .background {
                GeometryReader { proxy in
                    Color.clear.task(id: proxy.size) { isLandscape = proxy.size.width > proxy.size.height }
                }
            }
        }
    }
}
