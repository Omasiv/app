import Foundation

/// A part of a saved copy (ADR 0133). Text can be selected across paragraphs, up to the next picture or table.
enum CopySegment: Equatable, Sendable {
    case text(CopyText)
    case picture(CopyPicture)
    case table(CopyTable)
}

struct CopyPicture: Equatable, Sendable {
    let url: URL
    /// What the page says is in it, or "".
    let name: String
    /// Where the picture led on its page.
    let link: URL?
    /// The words the page shows with it, such as a comic's hover text, or "".
    var caption = ""
    /// Its address as the text has it, when `url` is only a store's own name for it.
    var address: String?
}

struct CopyTable: Equatable, Sendable {
    var rows: [[CopyCell]]
    let hasHeader: Bool
}

/// A table's cell: its words and pictures, in order.
struct CopyCell: Equatable, Sendable {
    enum Part: Equatable, Sendable {
        case text(AttributedString)
        case picture(CopyPicture)
    }

    var parts: [Part] = []

    mutating func add(_ part: Part) {
        if case .text(let more) = part, case .text(let words) = parts.last {
            parts[parts.count - 1] = .text(words + more)
        } else {
            parts.append(part)
        }
    }
}

/// Turns a copy's Markdown into segments, with the system's own parser.
enum SavedCopy {
    /// Text longer than this is cut at the next paragraph, so that the part off the screen need not be laid out.
    static let longText = 20_000

    /// - Parameters:
    ///   - page: the saved page, which the copy's short links start from.
    ///   - siteFile: the store's name for a picture of the site that the text is from, by its address in the text.
    static func segments(
        _ markdown: String, page: URL?, siteFile: ((String) -> URL?)? = nil
    ) -> [CopySegment] {
        let (source, pictureLinks) = liftingPictureLinks(markdown, page: page)
        let options = AttributedString.MarkdownParsingOptions(
            interpretedSyntax: .full, failurePolicy: .returnPartiallyParsedIfPossible)
        guard let text = try? AttributedString(markdown: source, options: options, baseURL: page) else {
            var plain = CopyText()
            plain.append(AttributedString(markdown), as: CopyParagraph())
            return plain.string.isEmpty ? [] : [.text(plain)]
        }
        var builder = Builder(page: page, siteFile: siteFile)
        for run in text.runs {
            builder.add(text[run.range], run: run, pictureLinks: pictureLinks)
        }
        return builder.finish()
    }

    /// The addresses of the pictures in the text that are not on the web by themselves, such as "/images/a.png".
    static func siteAddresses(_ markdown: String) -> [String] {
        let options = AttributedString.MarkdownParsingOptions(
            interpretedSyntax: .full, failurePolicy: .returnPartiallyParsedIfPossible)
        let source = liftingPictureLinks(markdown, page: nil).0
        guard let text = try? AttributedString(markdown: source, options: options) else { return [] }
        return text.runs.compactMap { $0.imageURL.flatMap(siteAddress) }
    }

    /// A picture's address as the text has it, or nil for one that names its website.
    fileprivate static func siteAddress(_ image: URL) -> String? {
        let address = image.relativeString
        guard !address.isEmpty, !address.hasPrefix("//"), URL(string: address)?.scheme == nil else { return nil }
        return address
    }

    /// A note's Markdown: bold, italics, code and links, with its lines kept.
    static func note(_ text: String) -> AttributedString {
        let options = AttributedString.MarkdownParsingOptions(
            interpretedSyntax: .inlineOnlyPreservingWhitespace, failurePolicy: .returnPartiallyParsedIfPossible)
        guard var found = try? AttributedString(markdown: text, options: options) else { return AttributedString(text) }
        for run in found.runs { found[run.range].link = safe(run.link) }
        return found
    }

    /// A post of a network as its words and its pictures. A note's text has no room for pictures.
    static func reply(_ text: String) -> (words: AttributedString, pictures: [CopyPicture]) {
        guard text.contains("![") else { return (note(text), []) }
        let pictures = segments(text, page: nil).compactMap { if case .picture(let found) = $0 { found } else { nil } }
        return (note(withoutPictures(text)), pictures)
    }

    /// Markdown without its pictures and the links on them.
    static func withoutPictures(_ text: String) -> String {
        text.replacing(/\[!\[[^\]]*\]\([^)\s]*\)\]\([^)\s]*\)|!\[[^\]]*\]\([^)\s]*\)/, with: "")
            .replacing(/\n{3,}/, with: "\n\n").trimmed
    }

    /// A passage as a Markdown quote that names where it is from.
    static func quote(_ text: String, title: String, url: String) -> String {
        let lines = text.trimmed.split(whereSeparator: \.isNewline).map { line in
            // At a line's start these make a heading, a quote inside the quote, or a heading of the line above.
            let starts = line.hasPrefix("#") || line.hasPrefix(">") || Set(line).isSubset(of: ["-"]) || Set(line).isSubset(of: ["="])
            return "> " + (starts ? "\\" : "") + line
        }
        return lines.joined(separator: "\n>\n") + "\n>\n> — \(link(title, url: url))\n"
    }

    /// A Markdown link. Brackets would end its text early, and a space or a bracket its address.
    static func link(_ title: String, url: String) -> String {
        let name = (title.trimmed.isEmpty ? url : title).split(whereSeparator: \.isNewline).joined(separator: " ")
            .replacingOccurrences(of: "[", with: "\\[").replacingOccurrences(of: "]", with: "\\]")
        let address = url.contains(where: { " ()".contains($0) }) ? "<\(url)>" : url
        return "[\(name)](\(address))"
    }

    /// A picture's title is often only the name of its file, which says nothing.
    private static func caption(_ title: String) -> String {
        let title = title.trimmed
        return title.contains(" ") || !title.contains(/[0-9_.\-]/) ? title : ""
    }

    /// Only what a browser or a mail app opens.
    /// - Parameter page: where the text is from. Only the user's own notes can link to another file in the Library.
    fileprivate static func safe(_ link: URL?, page: URL? = nil) -> URL? {
        guard let link else { return nil }
        if page?.scheme == LibraryPlace.root.scheme, LibraryPlace(link: link.absoluteURL) != nil {
            return link.absoluteURL
        }
        return link.scheme?.lowercased() == "mailto" ? link : SavedRow.webURL(link.absoluteString)
    }

    /// The parser loses a picture that is inside a link. This takes the link off, and says which picture it was on.
    private static func liftingPictureLinks(_ markdown: String, page: URL?) -> (String, [URL: URL]) {
        guard markdown.contains("[![") else { return (markdown, [:]) }
        let linked = /\[(!\[[^\]]*\]\(([^)\s]+)[^)]*\))\]\(([^)\s]+)[^)]*\)/
        var links: [URL: URL] = [:]
        var isCode = false
        let lines = markdown.split(separator: "\n", omittingEmptySubsequences: false).map { line -> String in
            if line.trimmingPrefix(while: \.isWhitespace).hasPrefix("```") { isCode.toggle() }
            guard !isCode else { return String(line) }
            return String(line).replacing(linked) { match in
                if let picture = URL(string: String(match.2), relativeTo: page)?.absoluteURL,
                    let link = safe(URL(string: String(match.3), relativeTo: page)?.absoluteURL),
                    links[picture] == nil
                {
                    links[picture] = link
                }
                return String(match.1)
            }
        }
        return (lines.joined(separator: "\n"), links)
    }

    private struct Builder {
        let page: URL?
        let siteFile: ((String) -> URL?)?
        private var segments: [CopySegment] = []
        private var text = CopyText()
        private var paragraph: (text: AttributedString, shape: CopyParagraph)?
        private var intent: PresentationIntent?
        private var seenItems: Set<Int> = []
        private var table: (id: Int, value: CopyTable, row: Int, cell: Int)?

        init(page: URL?, siteFile: ((String) -> URL?)?) {
            self.page = page
            self.siteFile = siteFile
        }

        mutating func add(
            _ piece: AttributedSubstring, run: AttributedString.Runs.Run, pictureLinks: [URL: URL]
        ) {
            let parts = run.presentationIntent?.components ?? []
            var words = AttributedString(piece)
            words.link = SavedCopy.safe(run.link, page: page)
            if let image = run.imageURL {
                let name = String(piece.characters).replacingOccurrences(of: "\u{FFFC}", with: "").trimmed
                // A note's own picture is in the Library (ADR 0166).
                let library = NotePictures.link(image.absoluteURL) != nil ? image.absoluteURL : nil
                let address = SavedCopy.siteAddress(image)
                let own = address.flatMap { siteFile?($0) }
                if let url = library ?? own ?? SavedRow.webURL(image.absoluteString) {
                    let caption = SavedCopy.caption(run.alternateDescription ?? "")
                    let picture = CopyPicture(
                        url: url, name: name, link: pictureLinks[image.absoluteURL], caption: caption,
                        address: url == own ? address : nil)
                    if !addCell(.picture(picture), parts) {
                        endText()
                        segments.append(.picture(picture))
                    }
                    return
                }
                words = AttributedString(name.isEmpty ? "Picture" : name)
                words.link = SavedRow.webURL(image.absoluteString)
            }
            if addCell(.text(words), parts) { return }
            // The table ends where other text starts.
            if table != nil { endText() }
            if paragraph == nil || run.presentationIntent != intent {
                endParagraph()
                paragraph = (words, shape(of: parts))
                intent = run.presentationIntent
            } else {
                paragraph?.text += words
            }
        }

        mutating func finish() -> [CopySegment] {
            endText()
            return segments
        }

        /// Adds to a table when the piece is in one.
        private mutating func addCell(_ part: CopyCell.Part, _ parts: [PresentationIntent.IntentType]) -> Bool {
            guard let outer = parts.first(where: { if case .table = $0.kind { true } else { false } }),
                parts.count >= 2
            else { return false }
            let (cell, row) = (parts[0].identity, parts[1])
            if table?.id != outer.identity {
                endText()
                table = (outer.identity, CopyTable(rows: [], hasHeader: row.kind == .tableHeaderRow), -1, -1)
            }
            guard var current = table else { return false }
            if current.row != row.identity {
                current.value.rows.append([])
                current.row = row.identity
            }
            let last = current.value.rows.count - 1
            // An empty cell has no run, so a cell goes in the column it names.
            if case .tableCell(let column) = parts[0].kind {
                while current.value.rows[last].count <= column { current.value.rows[last].append(CopyCell()) }
                current.value.rows[last][column].add(part)
            }
            current.cell = cell
            table = current
            return true
        }

        private mutating func shape(of parts: [PresentationIntent.IntentType]) -> CopyParagraph {
            var shape = CopyParagraph()
            // From the inside out: the first list item is the one this paragraph is in.
            for (index, part) in parts.enumerated() {
                switch part.kind {
                case .header(let level): shape.kind = .heading(level)
                case .codeBlock: shape.kind = .code
                case .thematicBreak: shape.kind = .rule
                case .blockQuote: shape.isQuote = true
                case .listItem(let ordinal):
                    shape.listDepth += 1
                    guard shape.listDepth == 1, seenItems.insert(part.identity).inserted else { continue }
                    let isOrdered = parts.dropFirst(index + 1).first?.kind == .orderedList
                    shape.marker = isOrdered ? "\(ordinal)." : "•"
                default: break
                }
            }
            return shape
        }

        private mutating func endParagraph() {
            if let paragraph { text.append(paragraph.text, as: paragraph.shape) }
            paragraph = nil
            if (text.string as NSString).length > SavedCopy.longText { flush() }
        }

        private mutating func endText() {
            endParagraph()
            flush()
            if let table { segments.append(.table(table.value)) }
            table = nil
        }

        private mutating func flush() {
            if !text.string.isEmpty { segments.append(.text(text)) }
            text = CopyText()
        }
    }
}
