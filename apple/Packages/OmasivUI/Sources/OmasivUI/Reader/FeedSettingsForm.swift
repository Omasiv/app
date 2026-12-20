import OmasivKit
import SwiftUI

/// What the user can change about a feed.
struct FeedDraft: Equatable {
    var title: String
    var folder: String
    var paused: Bool
    var readable: Bool
    var everyMinutes: Int64

    init(_ feed: ReaderSource) {
        title = ReaderModel.name(feed)
        folder = feed.folder
        paused = feed.paused
        readable = feed.readable
        everyMinutes = feed.everyMinutes
    }

    /// Only what differs, so that what another device changed stays.
    func change(from old: FeedDraft) -> ReaderSourceChange {
        ReaderSourceChange(
            title: title.trimmed == old.title ? nil : title.trimmed,
            folder: folder.trimmed == old.folder ? nil : folder.trimmed,
            paused: paused == old.paused ? nil : paused, readable: readable == old.readable ? nil : readable,
            everyMinutes: everyMinutes == old.everyMinutes ? nil : everyMinutes)
    }
}

/// A feed's name, folder and how it is read (ADR 0150).
struct FeedSettingsForm: View {
    let reader: ReaderModel
    let feed: ReaderSource

    private let old: FeedDraft
    @State private var draft: FeedDraft
    @State private var isNewFolder = false
    @State private var problem: String?
    @State private var busy = false
    @Environment(\.dismiss) private var dismiss

    init(reader: ReaderModel, feed: ReaderSource) {
        self.reader = reader
        self.feed = feed
        old = FeedDraft(feed)
        _draft = State(initialValue: old)
    }

    private var change: ReaderSourceChange { draft.change(from: old) }
    private var canSave: Bool {
        !busy && !draft.title.trimmed.isEmpty && !change.fields.isEmpty
            && !(isNewFolder && draft.folder.trimmed.isEmpty)
    }

    var body: some View {
        Form {
            Group {
                Section {
                    LabeledContent("Name") {
                        TextField("Name", text: $draft.title).labelsHidden()
                    }
                    Picker("Folder", selection: folder) {
                        Text("None").tag(Folder.named(""))
                        ForEach(reader.folders, id: \.self) { Text($0).tag(Folder.named($0)) }
                        Text("New folder\u{2026}").tag(Folder.new)
                    }
                    if isNewFolder {
                        LabeledContent("Folder name") {
                            TextField("Folder name", text: $draft.folder).labelsHidden()
                        }
                    }
                } footer: {
                    if let problem { Text(problem).foregroundStyle(Palette.red) }
                }
                Section {
                    Toggle("Pause", isOn: $draft.paused)
                    Picker("Check for posts", selection: $draft.everyMinutes) {
                        ForEach(FeedText.intervals(with: old.everyMinutes), id: \.self) {
                            Text(FeedText.every($0)).tag($0)
                        }
                    }
                    .disabled(draft.paused)
                    Toggle("Always read the whole page", isOn: $draft.readable)
                } footer: {
                    Text("Read the whole page when the feed has only the start of each post.")
                }
                Section("Address") {
                    Text(feed.url).font(.footnote).foregroundStyle(Palette.muted).textSelection(.enabled)
                    if let state = FeedText.state(feed), state.isProblem {
                        Text(state.text).font(.footnote).foregroundStyle(Palette.red)
                    }
                }
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .disabled(busy)
        .formSheet(
            title: "Feed settings", state: FormSheetState(hasInput: draft != old, isSaving: busy),
            action: FormSheetAction(title: "Save", isEnabled: canSave, isRunning: busy) { Task { await save() } })
    }

    private enum Folder: Hashable {
        case named(String)
        case new
    }

    private var folder: Binding<Folder> {
        Binding(
            get: { isNewFolder ? .new : .named(draft.folder) },
            set: { choice in
                switch choice {
                case .named(let name): (isNewFolder, draft.folder) = (false, name)
                case .new: (isNewFolder, draft.folder) = (true, "")
                }
            })
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await reader.change([feed.id], change)
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}
