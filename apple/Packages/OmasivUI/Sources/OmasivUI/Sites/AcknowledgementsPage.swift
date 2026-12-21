import Foundation
import SwiftUI

/// The code from others that is built into the app, each with its licence (ADR 0158).
struct AcknowledgementsPage: View {
    private let notices = Acknowledgement.bundled

    var body: some View {
        Form {
            Section {
                ForEach(notices) { notice in
                    DisclosureGroup {
                        Text(notice.text)
                            .font(.caption.monospaced())
                            .textSelection(.enabled)
                    } label: {
                        LabeledContent(notice.name, value: notice.version)
                    }
                }
            } footer: {
                Text("Omasiv is built with this code. Thank you to everyone who wrote it.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .navigationTitle("Acknowledgements")
        #if os(iOS)
            .navigationBarTitleDisplayMode(.inline)
        #endif
    }
}

/// One third-party notice, as `scripts/gen-acknowledgements.py` writes it.
struct Acknowledgement: Decodable, Identifiable, Equatable {
    let name: String
    let version: String
    let text: String

    var id: String { name }

    /// The notices shipped with the app. Empty only if the file is missing, which a test catches.
    static let bundled: [Acknowledgement] = {
        guard let url = Bundle.module.url(forResource: "Acknowledgements", withExtension: "json"),
            let data = try? Data(contentsOf: url)
        else { return [] }
        return (try? JSONDecoder().decode([Acknowledgement].self, from: data)) ?? []
    }()
}
