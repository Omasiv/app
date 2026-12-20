import OmasivKit
import SwiftUI

/// The Library's forms, which open over its page (ADR 0130).
enum LibraryForm: Hashable, Identifiable {
    case save
    case note(id: String, text: String)
    /// The fields are a highlight's own. Its text and time say which one it is.
    case highlight(id: String, text: String, added: String, note: String)
    /// The key of an open note.
    case tags(String)
    case noteConflict(String)
    case newMap

    var id: Self { self }

    static func highlight(_ highlight: SavedHighlight, of id: String) -> LibraryForm {
        .highlight(id: id, text: highlight.text, added: highlight.added, note: highlight.note)
    }
}

extension View {
    @MainActor
    func libraryFormSheet(
        model: AppModel, form: Binding<LibraryForm?>, onMapMade: @escaping (String) -> Void = { _ in }
    ) -> some View {
        sheet(item: form) { form in
            switch form {
            case .save: SaveLinkForm(model: model)
            case .note(let id, let text): SavedNoteForm(model: model, id: id, text: text)
            case .highlight(let id, let text, let added, let note):
                HighlightForm(
                    model: model, id: id, highlight: SavedHighlight(text: text, added: added, note: note))
            case .tags(let key):
                if let session = model.noteSession(key) { NoteTagsForm(session: session) }
            case .noteConflict(let key):
                if let session = model.noteSession(key) { NoteConflictForm(model: model, session: session) }
            case .newMap: NewMapForm(model: model, onMade: onMapMade)
            }
        }
    }

    /// Asks before a saved link is deleted.
    @MainActor
    func confirmsDeleting(
        _ item: Binding<SavedItemSummary?>, model: AppModel, onDeleted: @escaping (String) -> Void
    ) -> some View {
        confirmationDialog(
            "Delete \u{201C}\(item.wrappedValue.map { SavedRow($0).title } ?? "")\u{201D}?",
            isPresented: Binding(get: { item.wrappedValue != nil }, set: { if !$0 { item.wrappedValue = nil } }),
            titleVisibility: .visible, presenting: item.wrappedValue
        ) { item in
            Button("Delete", role: .destructive) {
                Task {
                    // A failure shows on the Library's page.
                    guard (try? await model.deleteSavedItem(item.id)) != nil else { return }
                    onDeleted(item.id)
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: { _ in
            Text(
                model.repositories[.library]?.isLinked == true
                    ? "Its note, highlights and copy go too. The next sync deletes it on your other devices."
                    : "Its note, highlights and copy go too.")
        }
    }
}

private struct SaveLinkForm: View {
    let model: AppModel
    @Environment(\.dismiss) private var dismiss
    @State private var address = ""
    @State private var note = ""
    @State private var problem: String?
    @State private var busy = false
    /// The sheet was closed while the page was being read. It must not close one that was opened since.
    @State private var isClosed = false

    private var isSaved: Bool { model.savedItems?.contains { $0.url == address.trimmed } ?? false }

    var body: some View {
        Form {
            Section {
                LabeledContent("Link") {
                    TextField("Link", text: $address, prompt: Text("https://…").foregroundStyle(.secondary))
                        .labelsHidden()
                        .plainEntry(url: true)
                }
                LabeledContent("Note") {
                    TextField(
                        "Note", text: $note, prompt: Text("Why you keep it (optional)").foregroundStyle(.secondary),
                        axis: .vertical
                    )
                    .labelsHidden()
                    .lineLimit(1...5)
                }
            } footer: {
                if let problem {
                    Text(problem).foregroundStyle(Palette.red)
                } else if busy {
                    Text("Reading the page. You can close this, and it goes on.")
                } else if isSaved {
                    Text("This link is saved already. A new note takes the place of the old one.")
                } else {
                    Text("A copy of the page's text is kept, so you can read it offline.")
                }
            }
            .listRowBackground(Palette.sunk)
            .disabled(busy)
        }
        .settingsForm()
        .formSheet(
            title: "Save a link",
            state: FormSheetState(hasInput: busy || !address.trimmed.isEmpty || !note.trimmed.isEmpty), height: .half,
            closeTitle: busy ? "Close" : "Cancel",
            action: FormSheetAction(title: "Save", isEnabled: !address.trimmed.isEmpty, isRunning: busy) {
                Task { await save() }
            }
        )
        .onDisappear {
            isClosed = true
            // The failure was shown here, and the user has left it.
            if !busy, problem != nil { model.savedProblem = nil }
        }
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.saveLink(address, note: note)
            if !isClosed { dismiss() }
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

private struct SavedNoteForm: View {
    let model: AppModel
    let id: String
    let old: String
    @Environment(\.dismiss) private var dismiss
    @State private var text: String
    @State private var problem: String?
    @State private var busy = false

    init(model: AppModel, id: String, text: String) {
        self.model = model
        self.id = id
        old = text
        _text = State(initialValue: text)
    }

    var body: some View {
        Form {
            Section {
                TextField(
                    "Note", text: $text, prompt: Text("Why you keep it").foregroundStyle(.secondary), axis: .vertical
                )
                .labelsHidden()
                .lineLimit(4...12)
            } footer: {
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
            .disabled(busy)
        }
        .settingsForm()
        .formSheet(
            title: "Note", state: FormSheetState(hasInput: text != old, isSaving: busy), height: .half,
            action: FormSheetAction(title: "Save", isEnabled: text.trimmed != old.trimmed, isRunning: busy) {
                Task { await save() }
            })
    }

    private func save() async {
        busy = true
        problem = nil
        defer { busy = false }
        do {
            try await model.setSavedNote(id, note: text)
            dismiss()
        } catch {
            problem = AppModel.describe(error)
        }
    }
}

/// A highlight, with the user's note on it.
private struct HighlightForm: View {
    let model: AppModel
    let id: String
    let highlight: SavedHighlight
    @Environment(\.dismiss) private var dismiss
    @State private var note: String
    @State private var problem: String?
    @State private var busy = false

    init(model: AppModel, id: String, highlight: SavedHighlight) {
        self.model = model
        self.id = id
        self.highlight = highlight
        _note = State(initialValue: highlight.note)
    }

    private var isChanged: Bool { note.trimmed != highlight.note.trimmed }

    var body: some View {
        Form {
            Section {
                Text(highlight.text)
                    .readingText(model.appearance.reading)
                    .foregroundStyle(Palette.text)
                    .textSelection(.enabled)
                TextField(
                    "Note", text: $note, prompt: Text("A note on this passage").foregroundStyle(.secondary),
                    axis: .vertical
                )
                .labelsHidden()
                .lineLimit(2...8)
            } footer: {
                if let problem { Text(problem).foregroundStyle(Palette.red) }
            }
            .listRowBackground(Palette.sunk)
            Section {
                WrappingButtons {
                    if let item = model.savedItems?.first(where: { $0.id == id }) {
                        Button("Copy as quote") {
                            copyToPasteboard(SavedCopy.quote(highlight.text, title: item.title, url: item.url))
                            dismiss()
                        }
                        .disabled(isChanged)
                    }
                    Button("Remove", role: .destructive) {
                        run { try await model.removeHighlight(highlight, from: id) }
                    }
                }
                .pillStyle()
            }
            .listRowBackground(Palette.sunk)
        }
        .disabled(busy)
        .settingsForm()
        .formSheet(
            title: "Highlight", state: FormSheetState(hasInput: isChanged, isSaving: busy), height: .half,
            closeTitle: isChanged ? "Cancel" : "Close",
            action: FormSheetAction(title: "Save", isEnabled: isChanged, isRunning: busy) {
                run { try await model.setHighlightNote(highlight, note: note, in: id) }
            })
    }

    private func run(_ change: @escaping @MainActor () async throws -> Void) {
        busy = true
        problem = nil
        Task {
            defer { busy = false }
            do {
                try await change()
                dismiss()
            } catch {
                problem = AppModel.describe(error)
            }
        }
    }
}
