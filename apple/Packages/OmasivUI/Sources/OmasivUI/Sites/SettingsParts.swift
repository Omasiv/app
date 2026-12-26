import SwiftUI

// Parts the settings pages share.

/// A name with a short word after it, or under it when they do not fit on one line.
struct NameAndBadge: View {
    let name: String
    let badge: String?
    let color: Color

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(alignment: .firstTextBaseline, spacing: 8) { parts }
            VStack(alignment: .leading, spacing: 2) { parts }
        }
    }

    @ViewBuilder
    private var parts: some View {
        Text(name)
            .fontWeight(.semibold)
            .foregroundStyle(Palette.text)
        if let badge {
            Text(badge)
                .font(.caption.weight(.semibold))
                .foregroundStyle(color)
        }
    }
}

/// A row's text with its buttons at the end, or under the text when the row is too narrow for both. Two or more buttons
/// in one form row need this, or a style of their own: on iOS, plain ones all run on one tap.
struct RowWithActions<Content: View, Actions: View>: View {
    @ViewBuilder let content: Content
    @ViewBuilder let actions: Actions

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) {
                content.frame(maxWidth: .infinity, alignment: .leading)
                actions.fixedSize()
            }
            VStack(alignment: .leading, spacing: 10) {
                content.frame(maxWidth: .infinity, alignment: .leading)
                WrappingButtons { actions }
            }
        }
        .pillStyle()
    }
}

/// Buttons in a line, or one under the other when the line is too short for them.
struct WrappingButtons<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View { WrappingLayout { content } }
}

/// Views in rows, each at its own size, with a new row where the next does not fit.
struct WrappingLayout: Layout {
    var spacing: CGFloat = 8
    /// A form can ask for the height of a row it has given no width yet. Buttons as narrow as that would be tall.
    static let leastWidth: CGFloat = 120

    /// Where each view goes in a width, and the room they take.
    static func places(_ sizes: [CGSize], width: CGFloat, spacing: CGFloat) -> (points: [CGPoint], size: CGSize) {
        var (x, y, row, widest): (CGFloat, CGFloat, CGFloat, CGFloat) = (0, 0, 0, 0)
        var points: [CGPoint] = []
        for size in sizes {
            if x > 0, x + size.width > width {
                (x, y, row) = (0, y + row + spacing, 0)
            }
            points.append(CGPoint(x: x, y: y))
            widest = max(widest, x + size.width)
            x += size.width + spacing
            row = max(row, size.height)
        }
        return (points, CGSize(width: widest, height: y + row))
    }

    private func sizes(_ subviews: Subviews, _ width: CGFloat) -> [CGSize] {
        subviews.map { view in
            let ideal = view.sizeThatFits(.unspecified)
            return ideal.width <= width ? ideal : view.sizeThatFits(ProposedViewSize(width: width, height: nil))
        }
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let width = max(proposal.width ?? .infinity, Self.leastWidth)
        return Self.places(sizes(subviews, width), width: width, spacing: spacing).size
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        let width = max(bounds.width, Self.leastWidth)
        let sizes = sizes(subviews, width)
        let points = Self.places(sizes, width: width, spacing: spacing).points
        for (index, view) in subviews.enumerated() {
            view.place(
                at: CGPoint(x: bounds.minX + points[index].x, y: bounds.minY + points[index].y),
                proposal: ProposedViewSize(sizes[index]))
        }
    }
}
