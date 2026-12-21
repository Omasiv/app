import CoreGraphics

/// Where a split falls (ADR 0105, decision 4).
public enum SplitPoint: Equatable, Sendable {
    /// The crease of a half-open Duo: the middle of the width until the hinge's reserved region is measured.
    case hinge
    /// A share of the width for the primary (sidebar or list) column, from 0 to 1.
    case fraction(CGFloat)
}

/// How a screen's content is arranged on a target (ADR 0105, decision 3).
public enum LayoutShape: Equatable, Sendable {
    /// One column. Navigation pushes.
    case single
    /// A primary column beside a detail column.
    case split(SplitPoint)
    /// One column of a readable maximum width, centred.
    case centred(maxWidth: CGFloat)

    /// The width of the primary column in a split, or nil when the shape has no split.
    /// A non-positive total gives 0, and a fraction is clamped to 0...1.
    /// - Parameters:
    ///   - minX: where the screen's leading edge is in the window.
    ///   - crease: where the hinge's crease is in the window. A hinge split then ends on it, also when bars at the side
    ///     make the screen narrower than the window. Without it, the middle of the width.
    public func primaryWidth(total: CGFloat, minX: CGFloat = 0, crease: CGFloat? = nil) -> CGFloat? {
        guard case .split(let point) = self else { return nil }
        guard total > 0 else { return 0 }
        switch point {
        case .hinge:
            guard let crease else { return total / 2 }
            return min(max(crease - minX, 0), total)
        case .fraction(let share):
            return total * min(max(share, 0), 1)
        }
    }
}
