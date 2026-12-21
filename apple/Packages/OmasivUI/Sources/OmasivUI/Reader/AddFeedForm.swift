import OmasivKit
import SwiftUI
import UniformTypeIdentifiers

/// Follows feeds: by the address of a site, from a file, or from a curated list or the Standard.site directory (ADR 0151,
/// 0159). A site's feed is found from its
/// address, and the user chooses when it has more than one.
struct AddFeedForm: View {
    let reader: ReaderModel
    /// The accounts whose people can be followed here.
    let following: [ReaderCandidate]
    let onAdded: (ReaderPlace) -> Void

    @State private var address = ""
    /// What was found at `address`, when there is something to choose.
    @State private var found: [ReaderCandidate] = []
    @State private var chosen: String?
    @State private var problem: String?
    @State private var busy = false
    @State private var lists: [ExploreSource] = []
    @State private var opened: FeedListChoice?
    @State private var isImporting = false
    /// What an import did.
    @State private var imported: String?
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        content
            .task { lists = ((try? await reader.keeper.feedLists()) ?? []) + [FeedListChoice.directory] }
            // Other readers save the file as either kind.
            .fileImporter(
                isPresented: $isImporting,
                allowedContentTypes: [UTType(filenameExtension: "opml"), .xml].compactMap(\.self)
            ) { picked in
                guard case .success(let file) = picked else { return }
                Task {
                    busy = true
                    imported = await reader.importFeeds(from: file)
                    busy = false
                }
            }
            .alert(
                "Import feeds", isPresented: Binding(get: { imported != nil }, set: { if !$0 { imported = nil } }),
                presenting: imported
            ) { _ in
                Button("OK") {}
            } message: {
                Text($0)
            }
    }

    #if os(macOS)
        // The dialog has no navigation, so a list takes the form's place.
        @ViewBuilder
        private var content: some View {
            if let opened {
                FeedListForm(reader: reader, list: opened.list, onBack: { self.opened = nil }, onFollowed: { finish() })
            } else {
                form
            }
        }
    #else
        private var content: some View { form }
    #endif

    private var form: some View {
        Form {
            Section {
                LabeledContent("Find") {
                    TextField(
                        "Address or topic", text: $address,
                        prompt: Text("example.com or photography").foregroundStyle(.secondary)
                    )
                    .labelsHidden()
                    .plainEntry(url: true)
                    .onSubmit { if canAdd { Task { await add() } } }
                }
            } footer: {
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                } else {
                    Text("The address of a blog or a news site, a Bluesky name such as @name.bsky.social, or a topic.")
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
            if address.trimmed.isEmpty, !following.isEmpty {
                Section {
                    ForEach(following, id: \.url) { feed in
                        Button(feed.title, systemImage: "person.2") { Task { await follow(feed) } }
                    }
                } header: {
                    Text("People you follow")
                } footer: {
                    Text("Posts from everyone the account follows, in a list of their own. They don't count as unread.")
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
            if address.trimmed.isEmpty {
                Section {
                    Button("Import from a file", systemImage: "square.and.arrow.down") { isImporting = true }
                } footer: {
                    Text("Another reader can export your feeds as an OPML file.")
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
            if !matching.isEmpty {
                Section("Lists of feeds") {
                    ForEach(matching, id: \.id) { list in
                        Button {
                            opened = FeedListChoice(list: list)
                        } label: {
                            HStack {
                                Text(list.title).foregroundStyle(Palette.text)
                                Spacer()
                                Image(systemName: "chevron.forward").font(.footnote.weight(.semibold))
                                    .foregroundStyle(Palette.muted).accessibilityHidden(true)
                            }
                            .contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                    }
                }
                .listRowBackground(Palette.sunk)
                .disabled(busy)
            }
        }
        .settingsForm()
        #if os(macOS)
            .frame(height: 460)
        #else
            .navigationDestination(item: $opened) { choice in
                FeedListForm(reader: reader, list: choice.list, onBack: {}, onFollowed: { finish() })
            }
        #endif
        .formSheet(
            title: "Add a feed",
            state: FormSheetState(hasInput: !address.trimmed.isEmpty || opened != nil, isSaving: busy),
            action: FormSheetAction(title: "Add", isEnabled: canAdd, isRunning: busy) { Task { await add() } }
        )
        .onChange(of: address) {
            (found, chosen, problem) = ([], nil, nil)
        }
    }

    private var canAdd: Bool { !busy && Self.isAddress(address) && (found.isEmpty || chosen != nil) }

    /// The lists that what was typed is about. All of them before that.
    private var matching: [ExploreSource] { Self.lists(lists, about: address) }

    static func lists(_ lists: [ExploreSource], about text: String) -> [ExploreSource] {
        text.trimmed.isEmpty ? lists : lists.filter { $0.title.localizedStandardContains(text.trimmed) }
    }

    /// Whether it can be a site or a handle. A topic has no dot.
    static func isAddress(_ text: String) -> Bool {
        let text = text.trimmed
        return !text.contains(where: \.isWhitespace) && text.contains { $0 == "." || $0 == ":" }
    }

    private func finish(_ place: ReaderPlace = .everything) {
        onAdded(place)
        dismiss()
    }

    private func follow(_ feed: ReaderCandidate) async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            finish(.feed(try await reader.follow(feed)))
        } catch {
            problem = Self.describe(error)
        }
    }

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
            finish()
        } catch {
            problem = Self.describe(error, address: address)
        }
    }

    static func describe(_ error: any Error, address: String = "") -> String {
        switch (error as? OmasivError)?.code {
        case "notFound" where address.trimmed.hasPrefix("@"): "No Bluesky account has that name."
        case "notFound": "No feed was found there. Try the address of the feed itself."
        case "alreadyExists": "You follow this feed already."
        default: AppModel.describe(error)
        }
    }
}
