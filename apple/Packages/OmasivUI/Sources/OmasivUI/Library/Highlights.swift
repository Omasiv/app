import OmasivKit
import SwiftUI

/// Which highlights a saved link's page shows.
enum HighlightList {
    static let shown = 3

    /// The newest, newest first. A new one is added at the end of the list.
    static func recent(_ all: [SavedHighlight]) -> [SavedHighlight] { Array(all.reversed().prefix(shown)) }

    /// The title of the button to the rest, when there are more.
    static func moreTitle(_ all: [SavedHighlight]) -> String? {
        all.count > shown ? "View all \(all.count) highlights" : nil
    }
}

/// A highlight that opens when it is pressed. Its other actions are in its long-press menu, so nothing stands beside the
/// text on a narrow screen.
struct HighlightRow: View {
    let model: AppModel
    let item: SavedItem
    let highlight: SavedHighlight
    /// Two lines of the passage and one of the note.
    let isShort: Bool
    let onOpen: () -> Void

    var body: some View {
        Button(action: onOpen) {
            HStack(alignment: .top, spacing: 10) {
                QuoteBar()
                VStack(alignment: .leading, spacing: 4) {
                    Text(highlight.text)
                        .readingText(model.appearance.reading)
                        .foregroundStyle(Palette.text)
                        .lineLimit(isShort ? 2 : nil)
                    if !highlight.note.isEmpty {
                        Text(highlight.note)
                            .readingText(model.appearance.reading, .subheadline)
                            .foregroundStyle(Palette.muted)
                            .lineLimit(isShort ? 1 : nil)
                    }
                }
                .multilineTextAlignment(.leading)
                .frame(maxWidth: .infinity, alignment: .leading)
            }
            .fixedSize(horizontal: false, vertical: true)
            .contentShape(Rectangle())
            .accessibilityElement(children: .combine)
        }
        .buttonStyle(.plain)
        .accessibilityHint("Opens the highlight")
        .contextMenu {
            Button(
                highlight.note.isEmpty ? "Add a note" : "Edit the note", systemImage: "square.and.pencil",
                action: onOpen)
            Button("Copy", systemImage: "doc.on.doc") { copyToPasteboard(highlight.text) }
            Button("Copy as quote", systemImage: "text.quote") {
                copyToPasteboard(SavedCopy.quote(highlight.text, title: item.title, url: item.url))
            }
            Divider()
            Button("Remove", systemImage: "trash", role: .destructive) {
                Task { try? await model.removeHighlight(highlight, from: item.id) }
            }
        }
    }
}

/// Every highlight of a saved link in full, newest first.
struct AllHighlightsView: View {
    let model: AppModel
    let item: SavedItem
    @State private var form: LibraryForm?

    var body: some View {
        ScrollView {
            LazyVStack(alignment: .leading, spacing: 20) {
                ForEach(Array(item.highlightList.reversed().enumerated()), id: \.offset) { _, highlight in
                    HighlightRow(model: model, item: item, highlight: highlight, isShort: false) {
                        form = .highlight(highlight, of: item.id)
                    }
                }
            }
            .padding(20)
        }
        #if os(macOS)
            .frame(height: 480)
        #endif
        .background(Palette.page.ignoresSafeArea())
        .libraryFormSheet(model: model, form: $form)
        .formSheet(title: "Highlights", closeTitle: "Close")
    }
}
