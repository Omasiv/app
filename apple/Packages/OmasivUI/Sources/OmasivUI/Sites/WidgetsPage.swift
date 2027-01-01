import SwiftUI

/// Whether the widgets show the user's writing and feeds on this device (ADR 0285).
struct WidgetsPage: View {
    let model: AppModel

    var body: some View {
        Form {
            Section {
                Toggle(
                    "Show in widgets",
                    isOn: Binding(get: { model.widgets.isOn }, set: { model.widgets.set($0) })
                )
                .toggleStyle(.switch)
            } footer: {
                Text(
                    "Shows the titles of your latest drafts and notes, and new posts from your feeds. Never a note's text. Anyone who can see this screen can read them."
                )
            }
            .listRowBackground(Palette.sunk)
            if let problem = model.widgets.problem {
                Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .navigationTitle("Widgets")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }
}
