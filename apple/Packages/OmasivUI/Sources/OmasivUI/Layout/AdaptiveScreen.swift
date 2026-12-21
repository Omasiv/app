import SwiftUI

#if os(iOS)
    import UIKit
#endif

/// The target a screen is laid out for. The root view sets it; the default is the build platform with no hinge.
extension LayoutPlatform {
    /// The platform the app runs on. Read on the main actor, where UIKit's device idiom is available.
    @MainActor
    public static var current: LayoutPlatform {
        #if os(macOS)
            return .mac
        #elseif os(iOS)
            return UIDevice.current.userInterfaceIdiom == .pad ? .pad : .phone
        #else
            return .phone
        #endif
    }
}

private struct LayoutTargetKey: EnvironmentKey {
    /// SwiftUI reads environment defaults on the main thread, so the main-actor platform check runs there.
    static var defaultValue: LayoutTarget {
        LayoutTarget.resolve(platform: MainActor.assumeIsolated { LayoutPlatform.current }, posture: .none)
    }
}

extension EnvironmentValues {
    public var layoutTarget: LayoutTarget {
        get { self[LayoutTargetKey.self] }
        set { self[LayoutTargetKey.self] = newValue }
    }

    /// Where a half-open Duo's crease is, in window coordinates: the middle of the window. The root view measures it. A
    /// split on the hinge ends there, whatever the side bars take from the screen.
    @Entry public var creaseX: CGFloat?
}

/// Renders a screen's content in the shape the registry gave it. The view does no layout decisions of its own: the
/// widths come from `LayoutShape.primaryWidth`.
public struct AdaptiveScreen<Primary: View, Secondary: View>: View {
    private let shape: LayoutShape
    private let primary: Primary
    private let secondary: Secondary
    private let gap: CGFloat

    /// - Parameter gap: the clear width on the split. None where each column keeps its own content away from it.
    public init(
        shape: LayoutShape,
        gap: CGFloat = 32,
        @ViewBuilder primary: () -> Primary,
        @ViewBuilder secondary: () -> Secondary = { EmptyView() }
    ) {
        self.shape = shape
        self.gap = gap
        self.primary = primary()
        self.secondary = secondary()
    }

    @Environment(\.creaseX) private var creaseX

    public var body: some View {
        GeometryReader { proxy in
            switch shape {
            case .single:
                primary
            case .split:
                // The gap is centred on the split, so neither column's content reaches the crease or the hinge.
                HStack(spacing: 0) {
                    primary
                        .padding(.trailing, gap / 2)
                        .frame(
                            width: shape.primaryWidth(
                                total: proxy.size.width, minX: proxy.frame(in: .global).minX, crease: creaseX) ?? 0)
                    secondary
                        .padding(.leading, gap / 2)
                        .frame(maxWidth: .infinity)
                }
            case .centred(let maxWidth):
                primary
                    .frame(maxWidth: maxWidth)
                    .frame(maxWidth: .infinity)
            }
        }
    }
}
