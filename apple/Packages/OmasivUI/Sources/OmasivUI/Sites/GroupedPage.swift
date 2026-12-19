import SwiftUI

extension View {
    /// A grouped page, as System Settings and the iPad's Settings lay out: a card for each group, on the app's page
    /// colour (ADR 0116).
    func groupedPage() -> some View {
        formStyle(.grouped)
            .scrollContentBackground(.hidden)
            .background(Palette.page.ignoresSafeArea())
    }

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
