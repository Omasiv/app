import OmasivKit
import SwiftUI

/// What a saved item puts in a post's text (ADR 0228).
enum SavedInsert: Equatable {
    /// Goes in the line at the cursor.
    case link(String)
    /// A paragraph of its own.
    case quote(String)
}

/// Puts a saved item of the Library in a post: its link, its discussion's link, or one of its highlights as a quote.
struct SavedItemPicker: View {
    let model: AppModel
    let onInsert: (SavedInsert) -> Void

    @State private var words = ""
    @State private var open: SavedItemSummary?
    /// The open item with its highlights; nil while it is read.
    @State private var item: SavedItem?
    @State private var problem: String?
    @State private var hasRead = false
    @FocusState private var isSearching: Bool
    @Environment(\.dismiss) private var dismiss

    var body: some View {
        PickerSheet(
            title: "Insert a saved item", prompt: "Search saved items", words: $words, isSearching: $isSearching,
            hasSearch: open == nil
        ) {
            if let open { page(open) } else { list }
        }
        .task {
            await model.readRepository(.library)
            await model.readSavedItems()
            hasRead = true
        }
        .task(id: open?.id) {
            item = nil
            problem = nil
            guard let id = open?.id else { return }
            do {
                let read = try await model.savedItem(id)
                if !Task.isCancelled { item = read }
            } catch {
                if !Task.isCancelled { problem = AppModel.describe(error) }
            }
        }
    }

    @ViewBuilder
    private var list: some View {
        Section {
            if let problem = model.savedProblem { StatusNote(text: problem, isProblem: true) }
            if let items = model.savedItems {
                let shown = SavedRow.matching(items, words)
                if shown.isEmpty {
                    Text(items.isEmpty ? "Links you save in the Library show here." : "Nothing matches.")
                        .foregroundStyle(Palette.muted)
                }
                ForEach(shown, id: \.id) { item in
                    let row = SavedRow(item)
                    Button {
                        open = item
                    } label: {
                        HStack(spacing: 8) {
                            PickerRow(title: row.title, detail: row.details)
                            Image(systemName: "chevron.right").font(.footnote.weight(.semibold))
                                .foregroundStyle(Palette.muted).accessibilityHidden(true)
                        }
                    }
                    .buttonStyle(.plain)
                }
            } else if hasRead {
                if model.savedProblem == nil {
                    Text("The Library isn't set up on this device.").foregroundStyle(Palette.muted)
                }
            } else {
                ProgressView().frame(maxWidth: .infinity)
            }
        }
        .listRowBackground(Palette.sunk)
    }

    @ViewBuilder
    private func page(_ saved: SavedItemSummary) -> some View {
        let title = SavedRow(saved).title
        Section {
            Button {
                open = nil
            } label: {
                Label("Saved items", systemImage: "chevron.backward")
            }
        }
        .listRowBackground(Palette.sunk)
        Section {
            Button("Insert Link") { insert(.link(SavedCopy.link(title, url: saved.url))) }
            if !saved.discussion.isEmpty, saved.discussion != saved.url {
                Button("Insert Discussion Link") { insert(.link(SavedCopy.link(title, url: saved.discussion))) }
            }
        } header: {
            Text(title)
        }
        .listRowBackground(Palette.sunk)
        Section("Highlights") {
            if let problem { StatusNote(text: problem, isProblem: true) }
            if let item {
                if item.highlightList.isEmpty {
                    Text("No highlights yet. Select text in the saved page to keep one, then quote it here.")
                        .foregroundStyle(Palette.muted)
                }
                ForEach(Array(item.highlightList.enumerated()), id: \.offset) { _, highlight in
                    Button {
                        insert(.quote(SavedCopy.quote(highlight.text, title: title, url: saved.url)))
                    } label: {
                        Text(highlight.text)
                            .foregroundStyle(Palette.text)
                            .lineLimit(6)
                            .frame(maxWidth: .infinity, alignment: .leading)
                            .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
                    .accessibilityHint("Inserts it as a quote")
                }
            } else if problem == nil {
                ProgressView().frame(maxWidth: .infinity)
            }
        }
        .listRowBackground(Palette.sunk)
    }

    private func insert(_ choice: SavedInsert) {
        onInsert(choice)
        dismiss()
    }
}
