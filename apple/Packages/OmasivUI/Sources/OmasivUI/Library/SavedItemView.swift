import OmasivKit
import SwiftUI

/// A saved link: its note, highlights and the copy of its text (ADR 0132). Its actions are in the page and not in a toolbar,
/// because it also shows beside the list.
struct SavedItemView: View {
    let model: AppModel
    let id: String
    let onClose: () -> Void

    @State private var item: SavedItem?
    @State private var blocks: [CopyBlock] = []
    @State private var problem: String?
    @State private var isFetching = false
    @State private var form: LibraryForm?
    @State private var deleting: SavedItemSummary?
    @Environment(\.openURL) private var openURL

    private var summary: SavedItemSummary? { model.savedItems?.first { $0.id == id } }

    var body: some View {
        Group {
            if let item {
                ScrollView {
                    LazyVStack(alignment: .leading, spacing: 14) {
                        header(item)
                        note(item)
                        highlights(item)
                        copy(item)
                    }
                    .padding(20)
                    .frame(maxWidth: 720, alignment: .leading)
                    .frame(maxWidth: .infinity)
                }
            } else if let problem {
                ContentUnavailableView(
                    "This link can't be shown", systemImage: "books.vertical", description: Text(problem))
            } else {
                ProgressView().frame(maxWidth: .infinity, maxHeight: .infinity)
            }
        }
        // A sync or an edit changes what is open here.
        .task(id: model.savedRevision) { await load() }
        .libraryFormSheet(model: model, form: $form)
        .confirmsDeleting($deleting, model: model) { _ in onClose() }
    }

    private func load() async {
        do {
            let found = try await model.savedItem(id)
            if found.copyText != item?.copyText {
                let parsed = await Task.detached {
                    SavedCopy.blocks(found.copyText, page: SavedRow.webURL(found.url))
                }.value
                guard !Task.isCancelled else { return }
                blocks = parsed
            }
            guard !Task.isCancelled else { return }
            item = found
            problem = nil
        } catch {
            guard !Task.isCancelled else { return }
            item = nil
            problem =
                (error as? OmasivError)?.code == "notFound"
                ? "It was deleted from your Library." : AppModel.describe(error)
        }
    }

    @ViewBuilder
    private func header(_ item: SavedItem) -> some View {
        VStack(alignment: .leading, spacing: 4) {
            Text(item.title.isEmpty ? item.url : item.title)
                .font(.title.weight(.bold))
                .foregroundStyle(Palette.text)
                .accessibilityAddTraits(.isHeader)
            if let summary {
                Text(SavedRow(summary).details).font(.subheadline).foregroundStyle(Palette.muted)
            }
        }
        .textSelection(.enabled)
        WrappingButtons {
            if let url = SavedRow.webURL(item.url) {
                Button("Open the page") { openURL(url) }
            }
            if let url = SavedRow.webURL(item.discussion), item.discussion != item.url {
                Button("Discussion") { openURL(url) }
            }
            Menu {
                Button("Copy link", systemImage: "link") { copyToPasteboard(item.url) }
                Button("Fetch the copy again", systemImage: "arrow.clockwise") { fetch() }.disabled(isFetching)
                Divider()
                Button("Delete", systemImage: "trash", role: .destructive) { deleting = summary }
            } label: {
                Image(systemName: "ellipsis").frame(minWidth: 20, minHeight: 20)
            }
            .menuIndicator(.hidden)
            .accessibilityLabel("More actions")
        }
        .pillStyle()
    }

    private func note(_ item: SavedItem) -> some View {
        VStack(alignment: .leading, spacing: 8) {
            title("Note")
            if !item.note.isEmpty {
                Text(item.note).foregroundStyle(Palette.text).textSelection(.enabled)
            }
            Button(item.note.isEmpty ? "Add a note" : "Edit the note") { form = .note(id: id, text: item.note) }
                .pillStyle()
        }
    }

    @ViewBuilder
    private func highlights(_ item: SavedItem) -> some View {
        if !item.highlightList.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                title("Highlights")
                ForEach(Array(item.highlightList.enumerated()), id: \.offset) { _, highlight in
                    HStack(alignment: .top, spacing: 10) {
                        QuoteBar()
                        VStack(alignment: .leading, spacing: 4) {
                            Text(highlight.text).foregroundStyle(Palette.text)
                            if !highlight.note.isEmpty {
                                Text(highlight.note).font(.subheadline).foregroundStyle(Palette.muted)
                            }
                        }
                        .textSelection(.enabled)
                        .frame(maxWidth: .infinity, alignment: .leading)
                        Menu {
                            Button("Copy", systemImage: "doc.on.doc") { copyToPasteboard(highlight.text) }
                            Button("Remove", systemImage: "trash", role: .destructive) {
                                Task { try? await model.removeHighlight(highlight, from: id) }
                            }
                        } label: {
                            Image(systemName: "ellipsis").frame(width: 44, height: 44).contentShape(Rectangle())
                        }
                        .buttonStyle(.plain)
                        .menuIndicator(.hidden)
                        .accessibilityLabel("Highlight actions")
                    }
                    .fixedSize(horizontal: false, vertical: true)
                }
            }
        }
    }

    @ViewBuilder
    private func copy(_ item: SavedItem) -> some View {
        title("Saved copy")
        if isFetching {
            HStack(spacing: 8) {
                ProgressView().controlSize(.small)
                Text("Reading the page").foregroundStyle(Palette.muted)
            }
        } else if !item.copyError.isEmpty {
            Text(
                item.copy == "none"
                    ? "The page could not be read: \(item.copyError)"
                    : "The page could not be read again, so this is the earlier copy: \(item.copyError)"
            )
            .foregroundStyle(Palette.muted)
            Button("Try again") { fetch() }.pillStyle()
        } else if item.copy == "none" {
            Text("There is no copy of this link.").foregroundStyle(Palette.muted)
        }
        ForEach(Array(blocks.enumerated()), id: \.offset) { _, block in CopyBlockView(block: block) }
    }

    private func title(_ text: String) -> some View {
        Text(text)
            .font(.footnote.weight(.semibold))
            .foregroundStyle(Palette.muted)
            .accessibilityAddTraits(.isHeader)
    }

    /// The item says when the page could not be read. Any other failure shows on the Library's page.
    private func fetch() {
        guard !isFetching else { return }
        isFetching = true
        Task {
            try? await model.refetchSavedItem(id)
            isFetching = false
        }
    }
}

private struct QuoteBar: View {
    var body: some View {
        RoundedRectangle(cornerRadius: 2).fill(Palette.accent).frame(width: 3).accessibilityHidden(true)
    }
}

private struct CopyBlockView: View {
    let block: CopyBlock

    var body: some View {
        HStack(alignment: .top, spacing: 10) {
            if block.isQuote { QuoteBar() }
            if let marker = block.marker { Text(marker).foregroundStyle(Palette.muted) }
            content.frame(maxWidth: .infinity, alignment: .leading)
        }
        .fixedSize(horizontal: false, vertical: true)
        // A list item's second paragraph lines up with its first, which has the marker.
        .padding(
            .leading, CGFloat(max(0, block.listDepth - 1)) * 20 + (block.listDepth > 0 && block.marker == nil ? 18 : 0))
    }

    @ViewBuilder
    private var content: some View {
        switch block.kind {
        case .paragraph: words
        case .heading(let level):
            words
                .font(level == 1 ? .title2.bold() : level == 2 ? .title3.bold() : .headline)
                .padding(.top, 6)
                .accessibilityAddTraits(.isHeader)
        case .code:
            ScrollView(.horizontal) { words.font(.callout.monospaced()).padding(12) }
                .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 8))
        case .rule: Divider().overlay(Palette.line)
        case .tableRow(let isHeader): words.fontWeight(isHeader ? .semibold : nil)
        }
    }

    private var words: some View {
        Text(block.text).foregroundStyle(Palette.text).tint(Palette.accent).textSelection(.enabled)
    }
}
