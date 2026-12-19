import SwiftUI

/// A note on a screen: a problem the user should act on, or information that needs no action (ADR 0121). It sits in a
/// card with its own icon and text size, so it reads at a glance; a caption under a button does not.
struct StatusNote: View {
    let text: String
    var isProblem = false
    /// Shown as a close button when the note can be dismissed.
    var onDismiss: (() -> Void)?

    var body: some View {
        HStack(alignment: .top, spacing: 10) {
            Image(systemName: isProblem ? "exclamationmark.triangle.fill" : "info.circle.fill")
                .foregroundStyle(isProblem ? Palette.red : Palette.accent)
                .padding(.top, 2)
            Text(text)
                .font(.callout)
                .foregroundStyle(Palette.text)
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, alignment: .leading)
            if let onDismiss {
                Button(action: onDismiss) {
                    Image(systemName: "xmark")
                        .font(.footnote.weight(.semibold))
                        .foregroundStyle(Palette.muted)
                        .frame(width: 28, height: 28)
                        .contentShape(Rectangle())
                }
                .buttonStyle(.plain)
                .accessibilityLabel("Dismiss")
            }
        }
        .padding(12)
        .frame(maxWidth: .infinity, alignment: .leading)
        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
    }
}
