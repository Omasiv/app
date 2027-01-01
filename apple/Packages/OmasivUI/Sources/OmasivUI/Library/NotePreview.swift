import Foundation
import OmasivEditor
import SwiftUI

/// What the Library opens beside its list, or over it.
enum LibraryPlace: Hashable {
    case link(String)
    /// A note's id, the scratchpad's, or the key of a note that has not been made.
    case note(String)
    case map(String)
    /// A picture in the Library, by the link a note writes for it: "pictures/<name>" (ADR 0167).
    case picture(String)
    /// A post of one of the user's sites, by the site's id and the post's path, as a map knows it (ADR 0172).
    case post(site: String, path: String, address: String)
    /// A new post that starts from an idea on a map (ADR 0251).
    case draft(IdeaDraft)

    /// The addresses that a note's links to other files in the Library get. Nothing outside the app opens them.
    static let root = URL(string: "omasiv-library:///")!

    /// Where the links in a note start from: its own folder.
    static func base(isScratchpad: Bool) -> URL {
        isScratchpad ? root : root.appendingPathComponent("notes", isDirectory: true)
    }

    init?(link url: URL) {
        guard url.scheme == Self.root.scheme else { return nil }
        let path = url.path
        // Pressroom writes a link to a saved page from the Library's root, also in a note.
        if let match = path.wholeMatch(of: /\/(?:notes\/)?saved\/([A-Za-z0-9-]+)(?:\/.*)?/) {
            self = .link(String(match.1))
        } else if let match = path.wholeMatch(of: /\/(?:notes\/)*([0-9a-f]{32})\.md/) {
            self = .note(String(match.1))
        } else {
            return nil
        }
    }
}

/// A note as a finished page.
struct NotePreview: View {
    let note: NoteContent
    let isScratchpad: Bool
    /// The page its relative links start from, when that is not the Library.
    var page: URL?
    let reading: ReadingStyle
    let onOpen: (LibraryPlace) -> Void
    var pictures = CopyPictures.shared
    /// The site the text is a post of.
    var site: PostSource?

    var body: some View {
        ScrollView {
            FinishedText(
                text: note.body, page: page ?? LibraryPlace.base(isScratchpad: isScratchpad), reading: reading,
                onOpen: onOpen, pictures: pictures, site: site)
                .padding(.horizontal, MarkdownEditor.sideMargin)
                .padding(.vertical, 8)
                .frame(maxWidth: reading.width.points + 2 * MarkdownEditor.sideMargin, alignment: .leading)
                .frame(maxWidth: .infinity)
        }
    }
}

/// Markdown as it reads when it is finished, with its pictures, for a page that scrolls.
struct FinishedText: View {
    let text: String
    /// What its relative links start from.
    let page: URL?
    let reading: ReadingStyle
    let onOpen: (LibraryPlace) -> Void
    var pictures = CopyPictures.shared
    /// The site the text is a post of, whose own pictures come from its media.
    var site: PostSource?
    @State private var segments: [CopySegment] = []
    @Environment(\.openURL) private var openURL

    var body: some View {
        LazyVStack(alignment: .leading, spacing: 14) {
            if text.trimmed.isEmpty {
                Text("Nothing written yet").foregroundStyle(Palette.muted)
            }
            ForEach(Array(segments.enumerated()), id: \.offset) { _, segment in
                switch segment {
                case .text(let text):
                    CopyTextView(text: text, marks: [], reading: reading, actions: CopyActions(openLink: open))
                case .picture(let picture): figure(picture)
                case .table(let table): CopyTableView(table: table, reading: reading, picture: figure)
                }
            }
        }
        .task(id: Shown(text: text, shelf: site?.media.shelf)) {
            let (text, base, files) = (text, page, site?.files)
            let found = await Task.detached { SavedCopy.segments(Self.page(text), page: base, siteFile: files) }.value
            if !Task.isCancelled { segments = found }
        }
    }

    private func figure(_ picture: CopyPicture) -> CopyPictureView {
        if let site, picture.url.scheme == SiteMedia.scheme {
            return CopyPictureView(picture: picture, store: site.media.pictures, address: picture.address)
        }
        return CopyPictureView(picture: picture, store: pictures)
    }

    /// What the page is drawn from. The site's media can come after the text.
    private struct Shown: Equatable {
        let text: String
        let shelf: MediaShelf?
    }

    private func open(_ url: URL) {
        if let place = LibraryPlace(link: url) { onOpen(place) } else { openURL(url) }
    }

    /// The text as it is drawn: without the marks the scratchpad keeps for itself, and with boxes for tasks.
    nonisolated static func page(_ body: String) -> String {
        var isCode = false
        return body.split(separator: "\n", omittingEmptySubsequences: false).compactMap { line -> String? in
            var line = String(line)
            let start = line.trimmingCharacters(in: .whitespaces)
            if start.hasPrefix("```") || start.hasPrefix("~~~") { isCode.toggle() }
            guard !isCode else { return line }
            let words = line.replacing(/<!--.*?-->/, with: "")
            if words != line {
                // A line with nothing else goes too.
                if words.allSatisfy(\.isWhitespace) { return nil }
                line = words
            }
            return line.replacing(/^(\s*(?:[-*+]|\d+[.)])\s+)\[([ xX])\](?=\s)/) { match in
                match.1 + (match.2 == " " ? "\u{2610}" : "\u{2611}")
            }
        }.joined(separator: "\n")
    }
}
