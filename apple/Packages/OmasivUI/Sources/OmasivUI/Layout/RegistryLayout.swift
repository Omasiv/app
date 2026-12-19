import SwiftUI

extension View {
    /// Lays this screen out as the registry gives it for the current target and orientation (ADR 0105). The screen's
    /// content is one column, `.single` or `.centred`; a registry split is not rendered here.
    func registryLayout<Screen: LayoutScreen & Sendable>(_ screen: Screen, in registry: LayoutRegistry<Screen>) -> some View {
        modifier(RegistryLayoutModifier(screen: screen, registry: registry))
    }
}

/// The margin a screen keeps on each side of its column. A centred column is a readable block inside a wider area, so it
/// keeps a margin; a full-width column keeps the list's own inset.
enum LayoutInset {
    static func horizontal(for shape: LayoutShape) -> CGFloat {
        if case .centred = shape { return 24 }
        return 0
    }
}

private struct RegistryLayoutModifier<Screen: LayoutScreen & Sendable>: ViewModifier {
    let screen: Screen
    let registry: LayoutRegistry<Screen>
    @Environment(\.layoutTarget) private var layoutTarget
    @State private var isLandscape = false

    @ViewBuilder
    func body(content: Content) -> some View {
        if layoutTarget == .iPad {
            // The iPad's sidebar (ADR 0107) has already given the screen its column. A centred frame would narrow the
            // scroll view and its nav bar background with it.
            content.background(Palette.page.ignoresSafeArea())
        } else {
            let shape = registry.shape(for: screen, target: layoutTarget, isLandscape: isLandscape) ?? .single
            AdaptiveScreen(shape: shape) {
                content.padding(.horizontal, LayoutInset.horizontal(for: shape))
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
