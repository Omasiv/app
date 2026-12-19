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
