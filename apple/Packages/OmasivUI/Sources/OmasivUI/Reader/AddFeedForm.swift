import OmasivKit
import SwiftUI

/// Follows a site: its feed is found from the address, and the user chooses when it has more than one.
struct AddFeedForm: View {
    let reader: ReaderModel
    let onAdded: () -> Void

    @State private var address = ""
    /// What was found at `address`, when there is something to choose.
    @State private var found: [ReaderCandidate] = []
    @State private var chosen: String?
    @State private var problem: String?
    @State private var busy = false
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Form {
            Section {
                LabeledContent("Address") {
                    TextField(
                        "Address", text: $address, prompt: Text("example.com").foregroundStyle(.secondary)
                    )
                    .labelsHidden()
                    .plainEntry(url: true)
                    .onSubmit { if canAdd { Task { await add() } } }
                }
            } footer: {
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                } else {
                    Text("A blog, a news site or a feed. The feed is found for you.")
                }
            }
            .listRowBackground(Palette.sunk)
            .disabled(busy)
            if !found.isEmpty {
                Section("This site has more than one feed") {
                    ForEach(found, id: \.url) { feed in
                        Button {
                            chosen = feed.url
                        } label: {
                            HStack {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(feed.title.isEmpty ? feed.url : feed.title).foregroundStyle(Palette.text)
                                    if !feed.title.isEmpty {
                                        Text(feed.url).font(.footnote).foregroundStyle(Palette.muted).lineLimit(1)
                                    }
                                }
                                Spacer()
                                if chosen == feed.url {
                                    Image(systemName: "checkmark").foregroundStyle(Palette.accent)
                                        .accessibilityHidden(true)
                                }
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .accessibilityAddTraits(chosen == feed.url ? .isSelected : [])
                    }
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
        }
        .settingsForm()
        .formSheet(
            title: "Add a feed", state: FormSheetState(hasInput: !address.trimmed.isEmpty, isSaving: busy),
            height: .half,
            action: FormSheetAction(title: "Add", isEnabled: canAdd, isRunning: busy) { Task { await add() } }
        )
        .onChange(of: address) {
            (found, chosen, problem) = ([], nil, nil)
        }
    }

    private var canAdd: Bool { !busy && !address.trimmed.isEmpty && (found.isEmpty || chosen != nil) }

    private func add() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            if found.isEmpty {
                let feeds = try await reader.keeper.findFeeds(address.trimmed)
                guard feeds.count == 1 else {
                    (found, chosen) = (feeds, feeds.first?.url)
                    return
                }
                try await reader.follow(feeds[0])
            } else if let feed = found.first(where: { $0.url == chosen }) {
                try await reader.follow(feed)
            }
            onAdded()
            dismiss()
        } catch {
            problem = Self.describe(error)
        }
    }

    static func describe(_ error: any Error) -> String {
        switch (error as? OmasivError)?.code {
        case "notFound": "No feed was found there. Try the address of the feed itself."
        case "alreadyExists": "You follow this feed already."
        default: AppModel.describe(error)
        }
    }
}
