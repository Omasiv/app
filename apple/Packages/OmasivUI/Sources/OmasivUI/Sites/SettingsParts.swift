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

    var body: some View {
        ViewThatFits(in: .horizontal) {
            HStack(spacing: 8) { content.fixedSize() }
            VStack(alignment: .leading, spacing: 8) { content }
        }
    }
}
