import SwiftUI

/// Whether a row is picked, while a list is being selected from.
struct SelectionMark: View {
    let isPicked: Bool

    var body: some View {
        Image(systemName: isPicked ? "checkmark.circle.fill" : "circle")
            .foregroundStyle(isPicked ? Palette.accent : Palette.muted)
            .imageScale(.large)
            .accessibilityHidden(true)
    }
}

extension View {
    /// What can be done to the selected rows, floating at the foot of their list (ADR 0216, 0250): in words where they
    /// fit, else as symbols.
    func selectionCapsule(isShown: Bool, @ViewBuilder buttons: () -> some View) -> some View {
        safeAreaInset(edge: .bottom) {
            if isShown {
                SelectionCapsule(buttons: buttons())
                    .padding(.bottom, 12)
                    .transition(.move(edge: .bottom).combined(with: .opacity))
            }
        }
        .animation(.snappy(duration: 0.2), value: isShown)
    }
}

private struct SelectionCapsule<Buttons: View>: View {
    let buttons: Buttons

    var body: some View {
        ViewThatFits(in: .horizontal) {
            capsule.labelStyle(.titleOnly)
            capsule.labelStyle(.iconOnly)
        }
        .padding(.horizontal, 12)
    }

    private var capsule: some View {
        HStack(spacing: 2) { buttons }
            .buttonStyle(InCapsuleButtonStyle())
            .padding(4)
            .modifier(GlassCapsule())
            .shadow(color: .black.opacity(0.18), radius: 12, y: 4)
    }
}
