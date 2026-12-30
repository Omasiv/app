import SwiftUI

/// The version, the licence, and where the project is.
struct AboutPage: View {
    let model: AppModel
    @State private var isWriting = false

    private var releases: ReleaseDesk { model.releases }

    var body: some View {
        Form {
            Section {
                LabeledContent("Version", value: AppVersion.current)
                    .textSelection(.enabled)
                NavigationLink("What's New", value: SettingsRoute.whatsNew)
                action("Send Feedback") { isWriting = true }
            }
            .listRowBackground(Palette.sunk)
            // Only the direct download: the stores update their own (ADR 0272).
            if releases.canCheck {
                Section {
                    Toggle(
                        "Check for updates",
                        isOn: Binding(get: { releases.checksForUpdates }, set: { releases.checksForUpdates = $0 })
                    )
                    .toggleStyle(.switch)
                } footer: {
                    Text("Asks GitHub once a day for the newest version. It sends nothing about you or your sites.")
                }
                .listRowBackground(Palette.sunk)
            }
            Section {
                link("Source", to: "https://github.com/omasiv/app")
                link("Licence: Mozilla Public License 2.0", to: "https://github.com/omasiv/app/blob/main/LICENSE")
                NavigationLink("Acknowledgements", value: SettingsRoute.acknowledgements)
                link("Release notes", to: "https://github.com/omasiv/app/releases")
            } header: {
                Text("Project")
            } footer: {
                Text("Bugs and ideas are welcome as issues.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .navigationTitle("About")
        .sheet(isPresented: $isWriting) { FeedbackSheet() }
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    /// A row that opens something here, in the look of the links below it.
    private func action(_ title: String, run: @escaping () -> Void) -> some View {
        Button(action: run) {
            Text(title).foregroundStyle(Palette.accent)
                .frame(maxWidth: .infinity, alignment: .leading)
                .contentShape(Rectangle())
        }
        .buttonStyle(.plain)
    }

    private func link(_ title: String, to address: String) -> some View {
        Link(destination: URL(string: address)!) { Text(title).foregroundStyle(Palette.accent) }
    }
}

enum AppVersion {
    static var current: String {
        let info = Bundle.main.infoDictionary
        return text(
            version: info?["CFBundleShortVersionString"] as? String, build: info?["CFBundleVersion"] as? String, full: full)
    }

    /// The release's version with its beta, which Apple's own field can't hold (ADR 0272). Empty in any other build.
    static var full: String { Bundle.main.infoDictionary?["OmasivVersion"] as? String ?? "" }

    static func text(version: String?, build: String?, full: String = "") -> String {
        guard let version = full.isEmpty ? version : full else { return "Unknown" }
        return build.map { "\(version) (\($0))" } ?? version
    }
}
