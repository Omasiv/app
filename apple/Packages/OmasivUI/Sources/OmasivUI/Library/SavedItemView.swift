import OmasivKit
import SwiftUI

/// A saved link: its note, highlights and the copy of its text (ADR 0132). Its own actions are in the page, because it also
/// shows beside the list. The reading options are in the toolbar, which the Duo's cover shows at the side (ADR 0134).
struct SavedItemView: View {
    let model: AppModel
    let id: String
    let onClose: () -> Void

    @State private var item: SavedItem?
    @State private var segments: [CopySegment] = []
    /// Where the highlights are, by segment.
    @State private var marks: [Int: [CopyMark]] = [:]
    @State private var problem: String?
    @State private var highlightProblem: String?
    @State private var isFetching = false
    @State private var showsHighlights = false
    @State private var form: LibraryForm?
    @State private var deleting: SavedItemSummary?
    @Environment(\.openURL) private var openURL
    @Environment(\.hasButtonsInPage) private var hasButtonsInPage

    private var reading: ReadingStyle { model.appearance.reading }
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
                    .frame(maxWidth: reading.width.points, alignment: .leading)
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
        .toolbar {
            if item != nil, !hasButtonsInPage {
                ToolbarItem(placement: .primaryAction) { ReadingButton(model: model) }
            }
        }
        // Over the page, so that it stays while the text scrolls.
        .overlay(alignment: .topTrailing) {
            if item != nil, hasButtonsInPage {
                PageButtons { ReadingButton(model: model) }.padding(.top, 12).padding(.trailing, 20)
            }
        }
        .libraryFormSheet(model: model, form: $form)
        .sheet(isPresented: $showsHighlights) {
            if let item { AllHighlightsView(model: model, item: item) }
        }
        .confirmsDeleting($deleting, model: model) { _ in onClose() }
    }

    private func load() async {
        do {
            let found = try await model.savedItem(id)
            let old = found.copyText == item?.copyText ? segments : nil
            let (parsed, places) = await Task.detached {
                let segments = old ?? SavedCopy.segments(found.copyText, page: SavedRow.webURL(found.url))
                return (segments, CopyMarks.find(found.highlightList.map(\.text), in: segments))
            }.value
            guard !Task.isCancelled else { return }
            segments = parsed
            marks = places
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
        .padding(.trailing, hasButtonsInPage ? 56 : 0)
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
                Text(SavedCopy.note(item.note))
                    .readingText(reading)
                    .foregroundStyle(Palette.text)
                    .tint(Palette.accent)
                    .textSelection(.enabled)
            }
            Button(item.note.isEmpty ? "Add a note" : "Edit the note") { form = .note(id: id, text: item.note) }
                .pillStyle()
        }
    }

    /// The newest few, short, so that the copy is not far down. The rest are in a sheet.
    @ViewBuilder
    private func highlights(_ item: SavedItem) -> some View {
        let recent = HighlightList.recent(item.highlightList)
        if !recent.isEmpty {
            VStack(alignment: .leading, spacing: 10) {
                title("Highlights")
                ForEach(Array(recent.enumerated()), id: \.offset) { _, highlight in
                    HighlightRow(model: model, item: item, highlight: highlight, isShort: true) {
                        form = .highlight(highlight, of: id)
                    }
                }
                if let more = HighlightList.moreTitle(item.highlightList) {
                    Button {
                        showsHighlights = true
                    } label: {
                        HStack {
                            Text(more).fontWeight(.semibold)
                            Spacer()
                            Image(systemName: "chevron.forward").foregroundStyle(Palette.muted).accessibilityHidden(
                                true)
                        }
                        .foregroundStyle(Palette.text)
                        .padding(14)
                        .background(Palette.sunk, in: RoundedRectangle(cornerRadius: 10))
                        .contentShape(Rectangle())
                    }
                    .buttonStyle(.plain)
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
        if let highlightProblem { Text(highlightProblem).foregroundStyle(Palette.red) }
        ForEach(Array(segments.enumerated()), id: \.offset) { index, segment in
            switch segment {
            case .text(let text):
                CopyTextView(text: text, marks: marks[index] ?? [], reading: reading, actions: actions(item))
            case .picture(let picture): CopyPictureView(picture: picture)
            case .table(let table): CopyTableView(table: table, reading: reading)
            }
        }
    }

    private func actions(_ item: SavedItem) -> CopyActions {
        CopyActions(
            highlight: { text in
                Task {
                    do {
                        highlightProblem = nil
                        try await model.addHighlight(text, to: id)
                    } catch {
                        highlightProblem = "The highlight was not kept: \(AppModel.describe(error))"
                    }
                }
            },
            quote: { copyToPasteboard(SavedCopy.quote($0, title: item.title, url: item.url)) },
            openHighlight: { number in
                guard item.highlightList.indices.contains(number) else { return }
                form = .highlight(item.highlightList[number], of: id)
            },
            openLink: { openURL($0) })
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

struct QuoteBar: View {
    var body: some View {
        RoundedRectangle(cornerRadius: 2).fill(Palette.accent).frame(width: 3).accessibilityHidden(true)
    }
}
