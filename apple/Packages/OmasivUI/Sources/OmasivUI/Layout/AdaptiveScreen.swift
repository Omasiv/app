import SwiftUI
#if os(iOS)
import UIKit
#endif

/// The target a screen is laid out for. The root view sets it; the default is the build platform with no hinge.
private struct LayoutTargetKey: EnvironmentKey {
    /// SwiftUI reads environment defaults on the main thread, so the main-actor device check runs there.
    static var defaultValue: LayoutTarget {
        MainActor.assumeIsolated { platformTarget }
    }

    @MainActor
    private static var platformTarget: LayoutTarget {
        #if os(macOS)
        return .mac
        #elseif os(iOS)
        return UIDevice.current.userInterfaceIdiom == .pad ? .iPad : .iPhone
        #else
        return .iPhone
        #endif
    }
}

extension EnvironmentValues {
    public var layoutTarget: LayoutTarget {
        get { self[LayoutTargetKey.self] }
        set { self[LayoutTargetKey.self] = newValue }
    }
}

/// Renders a screen's content in the shape the registry gave it. The view does no layout decisions of its own: the
/// widths come from `LayoutShape.primaryWidth`.
public struct AdaptiveScreen<Primary: View, Secondary: View>: View {
    private let shape: LayoutShape
    private let primary: Primary
    private let secondary: Secondary

    public init(
        shape: LayoutShape,
        @ViewBuilder primary: () -> Primary,
        @ViewBuilder secondary: () -> Secondary = { EmptyView() }
    ) {
        self.shape = shape
        self.primary = primary()
        self.secondary = secondary()
    }

    public var body: some View {
        GeometryReader { proxy in
            switch shape {
            case .single:
                primary
            case .split:
                HStack(spacing: 0) {
                    primary.frame(width: shape.primaryWidth(total: proxy.size.width) ?? 0)
                    secondary.frame(maxWidth: .infinity)
                }
            case .centred(let maxWidth):
                primary
                    .frame(maxWidth: maxWidth)
                    .frame(maxWidth: .infinity)
            }
        }
    }
}
