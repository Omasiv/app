import SwiftUI

/// The version, the licence, and where the project is.
struct AboutPage: View {
    var body: some View {
        Form {
            Section {
                LabeledContent("Version", value: AppVersion.current)
                    .textSelection(.enabled)
            }
            .listRowBackground(Palette.sunk)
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
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }

    private func link(_ title: String, to address: String) -> some View {
        Link(destination: URL(string: address)!) { Text(title).foregroundStyle(Palette.accent) }
    }
}

enum AppVersion {
    static var current: String {
        let info = Bundle.main.infoDictionary
        return text(
            version: info?["CFBundleShortVersionString"] as? String, build: info?["CFBundleVersion"] as? String)
    }

    static func text(version: String?, build: String?) -> String {
        guard let version else { return "Unknown" }
        return build.map { "\(version) (\($0))" } ?? version
    }
}
