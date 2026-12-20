import OmasivKit
import SwiftUI

/// The links saved in the Library (ADR 0132). The list is beside the open item where there is room, and the item opens over
/// the list elsewhere.
struct LibraryView: View {
    let model: AppModel

    @State private var openID: String?
    @State private var words = ""
    @State private var form: LibraryForm?
    @State private var settingsForm: SettingsForm?
    @State private var deleting: SavedItemSummary?
    @State private var size = CGSize.zero
    @Environment(\.layoutTarget) private var layoutTarget
    @Environment(\.openURL) private var openURL

    private var status: RepositoryStatus? { model.repositories[.library] }
    private var shape: LayoutShape { LibraryLayouts.shape(target: layoutTarget, size: size) }
    private var isSplit: Bool {
        if case .split = shape { return true }
        return false
    }

    var body: some View {
        page
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Palette.page.ignoresSafeArea())
            .background {
                GeometryReader { proxy in Color.clear.task(id: proxy.size) { size = proxy.size } }
            }
            .navigationTitle("Library")
            .toolbar { tools }
            .navigationDestination(
                item: Binding(get: { isSplit ? nil : openID }, set: { if !isSplit { openID = $0 } })
            ) { id in
                SavedItemView(model: model, id: id) { openID = nil }
                    .background(Palette.page.ignoresSafeArea())
                    #if os(iOS)
                        .navigationBarTitleDisplayMode(.inline)
                    #endif
            }
            .libraryFormSheet(model: model, form: $form)
            .settingsFormSheet(model: model, form: $settingsForm)
            .confirmsDeleting($deleting, model: model) { if openID == $0 { openID = nil } }
            .task { await model.readLibrary() }
    }

    @ViewBuilder
    private var page: some View {
        if let status {
            if !status.isSet {
                LibrarySetupView(model: model, status: status) { settingsForm = $0 }
            } else if let items = model.savedItems, items.isEmpty {
                VStack(spacing: 0) {
                    notices.padding()
                    ContentUnavailableView {
                        Label("Nothing saved yet", systemImage: "books.vertical")
                    } description: {
                        Text("Save a link to keep a copy of its text, with your note.")
                    } actions: {
                        Button("Save a link") { form = .save }.pillStyle()
                    }
                }
            } else {
                AdaptiveScreen(shape: shape) {
                    list.searchable(text: $words, prompt: "Search titles and notes")
                } secondary: {
                    if let openID {
                        SavedItemView(model: model, id: openID) { self.openID = nil }.id(openID)
                    } else {
                        ContentUnavailableView(
                            "Choose a link", systemImage: "books.vertical",
                            description: Text("The one you open shows here."))
                    }
                }
            }
        } else if let problem = model.repositoryProblems[.library] {
            ContentUnavailableView(
                "The Library can't be read", systemImage: "exclamationmark.triangle", description: Text(problem))
        } else {
            ProgressView()
        }
    }

    private var list: some View {
        let found = SavedRow.matching(model.savedItems ?? [], words)
        return List {
            notices.listRowBackground(Color.clear)
            ForEach(found, id: \.id) { item in
                row(item)
            }
            if found.isEmpty, model.savedItems != nil {
                ContentUnavailableView.search(text: words).listRowBackground(Color.clear)
            }
        }
        #if os(iOS)
            .listStyle(.plain)
        #else
            .listStyle(.inset)
        #endif
        .scrollContentBackground(.hidden)
    }

    /// What is waiting or went wrong, above the links.
    @ViewBuilder
    private var notices: some View {
        if let problem = model.savedProblem { Text(problem).foregroundStyle(Palette.red) }
        if let problem = model.repositoryProblems[.library] { Text(problem).foregroundStyle(Palette.red) }
        if model.savingLinks > 0 { working("Saving") }
        if let work = model.repositoryWork[.library] { working(work) }
        if model.repositoryConflicts[.library] != nil {
            Button("Some files changed on two devices. Choose versions") {
                settingsForm = .repositoryConflicts(.library)
            }
            .rowActionStyle()
        }
        if let waiting = status.flatMap(LibrarySync.waiting) {
            Text(waiting).font(.subheadline).foregroundStyle(Palette.muted)
        }
    }

    private func working(_ text: String) -> some View {
        HStack(spacing: 8) {
            ProgressView().controlSize(.small)
            Text(text).foregroundStyle(Palette.muted)
        }
        .accessibilityElement(children: .combine)
    }

    private func row(_ item: SavedItemSummary) -> some View {
        let row = SavedRow(item)
        let isOpen = isSplit && openID == item.id
        return Button {
            openID = item.id
        } label: {
            VStack(alignment: .leading, spacing: 3) {
                Text(row.title)
                    .fontWeight(.semibold)
                    .foregroundStyle(Palette.text)
                    .lineLimit(3)
                Text(row.details).font(.subheadline).foregroundStyle(Palette.muted)
                if !row.note.isEmpty {
                    Text(row.note).font(.subheadline).foregroundStyle(Palette.text).lineLimit(2)
                }
            }
            .padding(.vertical, 4)
            .frame(maxWidth: .infinity, alignment: .leading)
            .contentShape(Rectangle())
            .accessibilityElement(children: .combine)
        }
        .buttonStyle(.plain)
        .accessibilityAddTraits(isOpen ? .isSelected : [])
        .listRowBackground(isOpen ? Palette.sunk : Color.clear)
        .contextMenu { menu(item) }
        .swipeActions(edge: .trailing) {
            // It asks first, so it has no destructive role: the list would take the row away at once.
            Button {
                deleting = item
            } label: {
                Label("Delete", systemImage: "trash")
            }
            .tint(Palette.dangerFill)
        }
    }

    @ViewBuilder
    private func menu(_ item: SavedItemSummary) -> some View {
        if let url = SavedRow.webURL(item.url) {
            Button("Open the page", systemImage: "safari") { openURL(url) }
        }
        if let url = SavedRow.webURL(item.discussion), item.discussion != item.url {
            Button("Open the discussion", systemImage: "bubble.left.and.bubble.right") { openURL(url) }
        }
        Button("Copy link", systemImage: "link") { copyToPasteboard(item.url) }
        Button(item.note.isEmpty ? "Add a note" : "Edit the note", systemImage: "square.and.pencil") {
            form = .note(id: item.id, text: item.note)
        }
        Button("Fetch the copy again", systemImage: "arrow.clockwise") {
            Task { try? await model.refetchSavedItem(item.id) }
        }
        Divider()
        Button("Delete", systemImage: "trash", role: .destructive) { deleting = item }
    }

    @ToolbarContentBuilder
    private var tools: some ToolbarContent {
        ToolbarItemGroup(placement: .primaryAction) {
            if let status, status.isSet {
                if status.isLinked {
                    Button {
                        Task { await sync() }
                    } label: {
                        Label("Sync", systemImage: "arrow.triangle.2.circlepath")
                    }
                    .disabled(model.repositoryWork[.library] != nil)
                    .help(LibrarySync.waiting(status) ?? "Sync the Library")
                }
                Button {
                    form = .save
                } label: {
                    Label("Save a link", systemImage: "plus")
                }
                .help("Save a link")
            }
        }
    }

    private func sync() async {
        // A failure shows above the links.
        try? await model.syncRepository(.library)
        if model.repositoryConflicts[.library] != nil { settingsForm = .repositoryConflicts(.library) }
    }
}

/// What the Library says about its sync.
enum LibrarySync {
    static func waiting(_ status: RepositoryStatus) -> String? {
        guard status.isSet else { return nil }
        guard status.isLinked else { return "On this device only" }
        switch status.pending {
        case 0: return nil
        case 1: return "1 change to sync"
        default: return "\(status.pending) changes to sync"
        }
    }
}

/// Asks where to keep the Library before anything is saved in it. A copy started here could not take the place of a
/// repository the user has already (ADR 0131).
private struct LibrarySetupView: View {
    let model: AppModel
    let status: RepositoryStatus
    let open: (SettingsForm) -> Void

    var body: some View {
        let row = RepositoryRow(kind: .library, status: status, offer: model.offeredRepository(.library))
        ContentUnavailableView {
            Label("Set up your Library", systemImage: "books.vertical")
        } description: {
            Text("Save links with a copy of their text, and your notes on them.")
            Text(row.offer ?? row.note)
            if let problem = model.repositoryProblems[.library] { Text(problem).foregroundStyle(Palette.red) }
        } actions: {
            if let work = model.repositoryWork[.library] {
                ProgressView(work)
            } else {
                VStack(spacing: 10) {
                    ForEach(row.actions, id: \.self) { action in
                        Button(action.title) { press(action) }.pillStyle()
                    }
                }
            }
        }
    }

    private func press(_ action: RepositoryRow.Action) {
        switch action {
        case .start: Task { try? await model.startRepository(.library) }
        case .useOffer:
            guard let offer = model.offeredRepository(.library) else { return }
            Task { try? await model.useRepository(.library, url: offer.url, account: offer.accountID) }
        default: open(.repository(.library, .use))
        }
    }
}
