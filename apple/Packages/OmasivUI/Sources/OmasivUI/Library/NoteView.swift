import OmasivEditor
import OmasivKit
import SwiftUI

/// A note, or the scratchpad, being written. There is nothing to press to save it (ADR 0135).
struct NoteView: View {
    let model: AppModel
    let key: String
    let onOpen: (LibraryPlace) -> Void
    let onClose: () -> Void

    @State private var session: NoteSession?
    @State private var problem: String?

    var body: some View {
        Group {
            if let session {
                if session.isGone {
                    ContentUnavailableView("This note was deleted", systemImage: "note.text")
                } else {
                    NotePage(model: model, session: session, onOpen: onOpen, onClose: onClose)
                }
            } else if let problem {
                ContentUnavailableView(
                    "This note can't be shown", systemImage: "note.text", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        .task(id: key) { await open() }
        .onDisappear {
            guard let session else { return }
            self.session = nil
            Task { await model.closeNote(session) }
        }
    }

    private func open() async {
        guard session == nil else { return }
        do {
            let opened = try await model.openNote(key)
            // The view went away while the note was being read.
            if Task.isCancelled { await model.closeNote(opened) } else { session = opened }
        } catch {
            problem =
                (error as? OmasivError)?.code == "notFound"
                ? "It was deleted from your Library." : AppModel.describe(error)
        }
    }
}

private struct NotePage: View {
    let model: AppModel
    let session: NoteSession
    let onOpen: (LibraryPlace) -> Void
    let onClose: () -> Void

    @State private var isPreview = false
    /// Find is at the right, on the Mac and the iPad (ADR 0281).
    @State private var showsFind = false
    @State private var isPicking = false
    @State private var pictureProblem: String?
    @State private var form: LibraryForm?
    @State private var deleting: NoteToDelete?
    @State private var editor = MarkdownEditorController()
    @FocusState private var isTitleFocused: Bool
    @Environment(\.dynamicTypeSize) private var typeSize
    @Environment(\.layoutTarget) private var layoutTarget

    private var reading: ReadingStyle { model.appearance.reading }

    var body: some View {
        VStack(alignment: .leading, spacing: 0) {
            VStack(alignment: .leading, spacing: 8) {
                notices
                VStack(alignment: .leading, spacing: 4) {
                    title
                    if !details.isEmpty {
                        Text(details).font(.subheadline).foregroundStyle(Palette.muted)
                    }
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .padding(.horizontal, MarkdownEditor.sideMargin)
            .padding(.top, 12)
            .frame(maxWidth: reading.width.points + 2 * MarkdownEditor.sideMargin, alignment: .leading)
            .frame(maxWidth: .infinity)
            if isPreview {
                NotePreview(
                    note: session.content, isScratchpad: session.isScratchpad, reading: reading, onOpen: onOpen,
                    pictures: model.notePictures)
            } else {
                writing
            }
        }
        .inspector(isPresented: $showsFind) {
            FindPanel(
                editor: editor, text: session.content.body,
                title: session.isScratchpad ? "Scratchpad" : session.content.title.trimmed.isEmpty ? NoteRow.untitled : session.content.title,
                showText: { isPreview = false }, onClose: { showsFind = false }
            )
            .padding(.top, 8)
            .inspectorColumnWidth(min: 260, ideal: 300, max: 400)
        }
        .toolbar {
            bar
        }
        .offers(.post, menuActions)
        .libraryFormSheet(model: model, form: $form)
        .confirmsDeletingNote($deleting, model: model) { _ in onClose() }
        .alert(
            "No note was made",
            isPresented: Binding(
                get: { session.passageProblem != nil }, set: { if !$0 { session.passageProblem = nil } }),
            presenting: session.passageProblem
        ) { _ in
            Button("OK") {}
        } message: { problem in
            Text(problem)
        }
        .onAppear {
            editor.onPicture = { data in Task { await add(data) } }
            if !session.isMade, session.content.isBlank { isTitleFocused = true }
        }
        .onChange(of: model.startsWriting, initial: true) { _, starts in
            guard starts, session.isScratchpad else { return }
            model.startsWriting = false
            isPreview = false
            // The text is in its window only after this update.
            Task { editor.focus() }
        }
    }

    private var bar: some ToolbarContent {
        PageBar(hasMore: hasFindRow || !session.isScratchpad) {
            ToolbarItem(placement: .primaryAction) {
                Button {
                    isPreview.toggle()
                } label: {
                    Label(isPreview ? "Edit" : "Preview", systemImage: isPreview ? "pencil" : "eye")
                }
                .help(isPreview ? "Go back to writing" : "See the finished page")
            }
            .barPriority(.high)
            ToolbarItem(placement: .primaryAction) { ReadingButton(model: model) }
        } more: {
            if hasFindRow {
                Button("Find…", systemImage: "text.magnifyingglass") { find() }
            }
            if !session.isScratchpad {
                Button("Tags", systemImage: "tag") { form = .tags(session.key) }
                Divider()
                Button("Delete", systemImage: "trash", role: .destructive) {
                    deleting = NoteToDelete(key: session.key, title: session.content.title)
                }
            }
        }
    }

    private var menuActions: MenuBoard.Actions {
        var actions = isPreview ? [:] : MenuBoard.formatting(editor)
        actions[.find] = { find() }
        return actions
    }

    /// On the Mac it is in the Edit menu.
    private var hasFindRow: Bool {
        #if os(iOS)
            true
        #else
            false
        #endif
    }

    /// Opens find and replace (ADR 0281). It is for the text, so the finished page gives way to it.
    private func find() {
        isPreview = false
        #if os(iOS)
            guard isSplit else { return editor.findByKeyboard() }
        #endif
        editor.search.open()
        showsFind = true
    }

    private var isSplit: Bool { [.mac, .iPad].contains(layoutTarget) }

    /// When it changed, and its tags.
    private var details: String {
        guard !session.isScratchpad else { return "" }
        let updated = model.notes?.first { $0.id == session.noteID }?.updated ?? ""
        return ([SavedRow.day(updated, now: Date())] + session.content.tags).filter { !$0.isEmpty }
            .joined(separator: " · ")
    }

    @ViewBuilder
    private var title: some View {
        if session.isScratchpad {
            Text("Scratchpad")
                .font(.title.weight(.bold))
                .foregroundStyle(Palette.text)
                .accessibilityAddTraits(.isHeader)
        } else {
            TextField(
                "Title", text: Binding(get: { session.content.title }, set: { new in session.edit { $0.title = new } }),
                prompt: Text(NoteRow.untitled).foregroundStyle(.secondary)
            )
            .labelsHidden()
            .textFieldStyle(.plain)
            .font(.title.weight(.bold))
            .foregroundStyle(Palette.text)
            .focused($isTitleFocused)
            .submitLabel(.next)
            .onSubmit { editor.focus() }
            .disabled(isPreview)
        }
    }

    private var writing: some View {
        MarkdownEditor(
            text: Binding(get: { session.content.body }, set: { new in session.edit { $0.body = new } }),
            prompt: session.isScratchpad ? "Think out loud…" : "Start writing…",
            theme: .app(model.appearance, size: typeSize), controller: editor,
            bar: isSplit ? .top : .keyboard,
            actions: session.isScratchpad ? [makeNote, addPicture] : [addPicture])
        .sheet(isPresented: $isPicking) {
            LibraryPictureChooser(model: model, onChoose: insert) { await add($0) }
        }
        .alert(
            "The picture wasn't added", isPresented: Binding(get: { pictureProblem != nil }, set: { if !$0 { pictureProblem = nil } })
        ) {
            Button("OK", role: .cancel) {}
        } message: {
            Text(pictureProblem ?? "")
        }
    }

    private var addPicture: EditorAction {
        EditorAction("Add a picture", symbol: "photo", needsSelection: false) { isPicking = true }
    }

    /// Puts a picture of the Library at the cursor.
    private func insert(_ link: String) {
        insertLine(NotePictures.markdown(link: link, isScratchpad: session.isScratchpad))
    }

    private func insertLine(_ line: String) {
        if !editor.insertBlock(line) {
            session.edit { $0.body += ($0.body.isEmpty || $0.body.hasSuffix("\n") ? "" : "\n") + "\n" + line + "\n" }
        }
    }

    /// Keeps the picture in the Library (ADR 0166). A placeholder line is at the cursor while it is kept, as GitHub does,
    /// and is then swapped for the picture's line, or taken away when the picture could not be kept (ADR 0170).
    private func add(_ data: Data) async {
        let placeholder = NotePictures.placeholder()
        insertLine(placeholder)
        var line = ""
        do {
            if let link = try await model.addLibraryPicture(data) {
                line = NotePictures.markdown(link: link, isScratchpad: session.isScratchpad)
            }
        } catch {
            pictureProblem = (error as? OmasivError)?.message ?? error.localizedDescription
        }
        if !editor.replace(placeholder, with: line) {
            session.edit { $0.body = NotePictures.swap(placeholder, with: line, in: $0.body) }
        }
    }

    private var makeNote: EditorAction {
        EditorAction("Make a note", symbol: "note.text.badge.plus") {
            guard let range = editor.selection else { return }
            Task { await model.makeNote(from: range, of: session) }
        }
    }

    @ViewBuilder
    private var notices: some View {
        if session.conflict != nil {
            VStack(alignment: .leading, spacing: 8) {
                Text(
                    session.conflict == .deleted
                        ? "This note was deleted while you were writing. Your text is kept on this device."
                        : "This was changed somewhere else while you were writing. Your text is kept on this device.")
                Button("Choose a version") { form = .noteConflict(session.key) }.pillStyle()
            }
            .padding(14)
            .frame(maxWidth: .infinity, alignment: .leading)
            .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
        } else if let problem = session.problem {
            Text("Not saved yet: \(problem)").foregroundStyle(Palette.red)
        }
    }
}

/// A note the user asked to delete.
struct NoteToDelete: Equatable {
    let key: String
    let title: String
}

extension View {
    /// Asks before a note is deleted.
    @MainActor
    func confirmsDeletingNote(
        _ note: Binding<NoteToDelete?>, model: AppModel, onDeleted: @escaping (String) -> Void
    ) -> some View {
        let title = note.wrappedValue?.title.trimmed ?? ""
        return confirmationDialog(
            "Delete \u{201C}\(title.isEmpty ? NoteRow.untitled : title)\u{201D}?",
            isPresented: Binding(get: { note.wrappedValue != nil }, set: { if !$0 { note.wrappedValue = nil } }),
            titleVisibility: .visible, presenting: note.wrappedValue
        ) { note in
            Button("Delete", role: .destructive) {
                Task {
                    // A failure shows on the Library's page.
                    guard (try? await model.deleteNote(note.key)) != nil else { return }
                    onDeleted(note.key)
                }
            }
            Button("Cancel", role: .cancel) {}
        } message: { _ in
            if model.repositories[.library]?.isLinked == true {
                Text("The next sync deletes it on your other devices.")
            }
        }
    }
}

struct NoteTagsForm: View {
    let session: NoteSession
    @State private var text: String
    @Environment(\.dismiss) private var dismiss

    init(session: NoteSession) {
        self.session = session
        _text = State(initialValue: session.content.tags.joined(separator: ", "))
    }

    private var isChanged: Bool { NoteRow.tags(text) != session.content.tags }

    var body: some View {
        Form {
            Section {
                TextField("Tags", text: $text, prompt: Text("travel, food").foregroundStyle(.secondary))
                    .labelsHidden()
            } footer: {
                Text("Put a comma between tags.")
            }
            .listRowBackground(Palette.sunk)
        }
        .settingsForm()
        .formSheet(
            title: "Tags", state: FormSheetState(hasInput: isChanged), height: .half,
            action: FormSheetAction(title: "Done", isEnabled: isChanged) {
                session.edit { $0.tags = NoteRow.tags(text) }
                dismiss()
            })
    }
}

/// Shows the version that came from somewhere else, and asks which one to keep.
struct NoteConflictForm: View {
    let model: AppModel
    let session: NoteSession
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        Form {
            Section {
                WrappingButtons {
                    Button(session.conflict == .deleted ? "Save mine as a new note" : "Keep mine") {
                        Task { await model.keepMyNote(session) }
                        dismiss()
                    }
                    Button(
                        session.conflict == .deleted ? "Delete mine too" : "Use the other version", role: .destructive
                    ) {
                        session.keepOther()
                        dismiss()
                    }
                }
                .pillStyle()
            } footer: {
                Text("The version you don't choose is taken out of the note.")
            }
            .listRowBackground(Palette.sunk)
            if case .changed(let note) = session.conflict {
                version("The other version", NoteContent(note))
            }
            version("Yours", session.content)
        }
        .settingsForm()
        .formSheet(title: "Choose a version")
    }

    private func version(_ name: String, _ content: NoteContent) -> some View {
        Section(name) {
            if !session.isScratchpad { Text(content.title).fontWeight(.semibold) }
            Text(content.body.isEmpty ? "No text" : content.body)
                .readingText(model.appearance.reading)
                .textSelection(.enabled)
            if !content.tags.isEmpty { Text(content.tags.joined(separator: " · ")).foregroundStyle(Palette.muted) }
        }
        .foregroundStyle(Palette.text)
        .listRowBackground(Palette.sunk)
    }
}
