import SwiftUI

extension View {
    /// The main action in a toolbar. Glass where the system has it (ADR 0116); a bordered prominent button otherwise.
    @ViewBuilder
    func prominentActionStyle() -> some View {
        if #available(anyAppleOS 26, *) {
            buttonStyle(.glassProminent)
        } else {
            buttonStyle(.borderedProminent)
        }
    }
}

/// The label of a page's main action in its bar: words, or a symbol on the Duo. The Duo's rail takes symbols only, and puts a
/// button in words above it, away from the others.
struct BarActionLabel: View {
    let title: String
    let symbol: String
    /// What the title says while the action runs; nil when it is not running. The Duo shows a spinner.
    var running: String?
    @Environment(\.layoutTarget) private var layoutTarget

    var body: some View {
        if [.duoCover, .duoBook, .duoFull].contains(layoutTarget) {
            if let running {
                ProgressView().controlSize(.small).accessibilityLabel(running)
            } else {
                Label(title, systemImage: symbol).labelStyle(.iconOnly)
            }
        } else {
            Text(running ?? title).padding(.horizontal, 8)
        }
    }
}
