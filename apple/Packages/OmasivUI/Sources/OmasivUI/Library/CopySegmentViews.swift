import QuickLook
import SwiftUI

/// A picture of a copy, in the column. Until it is here, and when it cannot be, its link is shown.
struct CopyPictureView: View {
    let picture: CopyPicture
    var store = CopyPictures.shared
    /// The address to copy when `picture.url` is only the store's own name for it, which no browser opens (ADR 0224).
    var address: String?
    /// What it is called: a PDF is shown as its first page (ADR 0243).
    var kind = "picture"

    private enum Stage {
        case loading(CGSize?)
        case shown(CopyPictures.Picture)
        case failed
    }

    @State private var stage = Stage.loading(nil)
    @State private var preview: URL?
    @Environment(\.openURL) private var openURL

    private var name: String { picture.name.isEmpty ? "Picture" : picture.name }

    var body: some View {
        content
            .task(id: picture.url) { await load() }
            .quickLookPreview($preview)
    }

    @ViewBuilder
    private var content: some View {
        switch stage {
        case .loading(let shape):
            RoundedRectangle(cornerRadius: 8)
                .fill(Palette.sunk)
                .aspectRatio(shape.map { $0.width / max($0.height, 1) } ?? 16 / 9, contentMode: .fit)
                .frame(maxWidth: shape?.width ?? 480)
                .overlay { ProgressView().controlSize(.small) }
                .accessibilityLabel("\(name), loading")
        case .shown(let found) where found.image.width <= 2 || found.image.height <= 2:
            // A counter of visits, and not a picture.
            EmptyView()
        case .shown(let found):
            Button {
                if let link = picture.link { openURL(link) } else { open(found) }
            } label: {
                Image(decorative: found.image, scale: 1)
                    .resizable()
                    .aspectRatio(contentMode: .fit)
                    .frame(maxWidth: CGFloat(found.image.width))
                    .clipShape(RoundedRectangle(cornerRadius: 8))
            }
            .buttonStyle(.plain)
            .accessibilityLabel(name)
            .accessibilityHint(picture.link == nil ? "Opens the \(kind)" : "Opens its link")
            .accessibilityAddTraits(.isImage)
            .contextMenu {
                Button("Open the \(kind)", systemImage: kind == "picture" ? "photo" : "doc") { open(found) }
                if let link = picture.link {
                    Button("Open its link", systemImage: "safari") { openURL(link) }
                }
                Button("Copy the \(kind)'s address", systemImage: "link") {
                    copyToPasteboard(address ?? picture.url.absoluteString)
                }
            }
        case .failed where address != nil:
            Label("The \(kind) can't be shown", systemImage: kind == "picture" ? "photo" : "doc").foregroundStyle(Palette.muted)
        case .failed:
            Button {
                openURL(picture.url)
            } label: {
                Label(name, systemImage: "photo").foregroundStyle(Palette.accent)
            }
            .buttonStyle(.plain)
            .accessibilityHint("The picture could not be loaded. Opens it in the browser")
        }
    }

    private func load() async {
        if case .shown = stage { return }
        stage = .loading(await store.shape(picture.url))
        do {
            let found = try await store.picture(picture.url)
            guard !Task.isCancelled else { return }
            stage = .shown(found)
        } catch {
            guard !Task.isCancelled else { return }
            stage = .failed
        }
    }

    private func open(_ found: CopyPictures.Picture) {
        Task { preview = try? await store.preview(found, name: picture.name) }
    }
}

/// Media of a comment: at most half as wide as the column, so that it does not stand out more than the post it answers.
struct HalfWidth<Content: View>: View {
    @ViewBuilder let content: Content

    var body: some View {
        HStack(alignment: .top, spacing: 0) {
            content.frame(maxWidth: .infinity, alignment: .leading)
            Color.clear.frame(maxWidth: .infinity).frame(height: 0)
        }
    }
}

/// A table of a copy. One that is wider than the column scrolls sideways.
struct CopyTableView: View {
    let table: CopyTable
    let reading: ReadingStyle
    var picture: (CopyPicture) -> CopyPictureView = { CopyPictureView(picture: $0) }
    /// A cell in a row that scrolls has no width of its own to give a picture.
    private static let pictureWidth: CGFloat = 200

    var body: some View {
        ScrollView(.horizontal) {
            Grid(alignment: .topLeading, horizontalSpacing: 20, verticalSpacing: 8) {
                ForEach(Array(table.rows.enumerated()), id: \.offset) { index, row in
                    if index > 0 { Divider().overlay(Palette.line) }
                    GridRow {
                        ForEach(Array(row.enumerated()), id: \.offset) { _, cell in
                            VStack(alignment: .leading, spacing: 8) {
                                ForEach(Array(cell.parts.enumerated()), id: \.offset) { _, part in
                                    switch part {
                                    case .text(let words): text(words, isHeader: index == 0 && table.hasHeader)
                                    case .picture(let found):
                                        picture(found).frame(width: Self.pictureWidth, alignment: .leading)
                                    }
                                }
                            }
                        }
                    }
                }
            }
            .textSelection(.enabled)
            .padding(.vertical, 4)
        }
    }

    private func text(_ words: AttributedString, isHeader: Bool) -> some View {
        Text(words)
            .readingText(reading)
            .fontWeight(isHeader ? .semibold : nil)
            .foregroundStyle(Palette.text)
            .tint(Palette.accent)
            .frame(maxWidth: 280, alignment: .leading)
            .fixedSize(horizontal: false, vertical: true)
    }
}
