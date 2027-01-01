import SwiftUI

/// Whether the system's search finds the user's writing on this device (ADR 0284).
struct SpotlightPage: View {
    let model: AppModel

    var body: some View {
        Form {
            Section {
                Toggle(
                    "Show in Spotlight",
                    isOn: Binding(get: { model.spotlight.isOn }, set: { model.spotlight.set($0) })
                )
                .toggleStyle(.switch)
            } footer: {
                Text(
                    "Finds your notes with their text, and your saved links, maps, sites and posts, drafts included. It stays on this device. Anyone using it unlocked can see it."
                )
            }
            .listRowBackground(Palette.sunk)
            if let problem = model.spotlight.problem {
                Section { StatusNote(text: problem, isProblem: true) }.listRowBackground(Palette.sunk)
            }
        }
        .settingsForm()
        .navigationTitle("Spotlight")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }
}
