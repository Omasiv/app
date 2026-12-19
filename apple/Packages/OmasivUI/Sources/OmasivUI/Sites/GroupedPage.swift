import SwiftUI

extension View {
    /// The main action in a toolbar. Glass where the system has it (ADR 0116); a bordered prominent button otherwise.
    @ViewBuilder
    func prominentActionStyle() -> some View {
        if #available(macOS 26.0, iOS 26.0, *) {
            buttonStyle(.glassProminent)
        } else {
            buttonStyle(.borderedProminent)
        }
    }
}
