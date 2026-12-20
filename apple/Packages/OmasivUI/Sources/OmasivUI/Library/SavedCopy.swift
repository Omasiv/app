import Foundation

/// A block of a saved copy, to show as native text (ADR 0132).
struct CopyBlock: Equatable, Sendable {
    enum Kind: Equatable, Sendable {
        case paragraph
        case heading(Int)
        case code
        case rule
        case tableRow(isHeader: Bool)
    }

    let kind: Kind
    var text: AttributedString
    /// "•" or "2." on the first block of a list item.
    let marker: String?
    let listDepth: Int
    let isQuote: Bool
}

/// Turns a copy's Markdown into blocks, with the system's own parser.
enum SavedCopy {
    /// - Parameter page: the saved page, which the copy's short links start from.
    static func blocks(_ markdown: String, page: URL?) -> [CopyBlock] {
        let options = AttributedString.MarkdownParsingOptions(
            interpretedSyntax: .full, failurePolicy: .returnPartiallyParsedIfPossible)
        guard let text = try? AttributedString(markdown: markdown, options: options, baseURL: page) else {
            return [plain(markdown)]
        }
        var blocks: [CopyBlock] = []
        var current: PresentationIntent?
        var currentCell: Int?
        var seenItems: Set<Int> = []
        for run in text.runs {
            let intent = run.presentationIntent
            let parts = intent?.components ?? []
            let piece = cleaned(AttributedString(text[run.range]), link: run.link, image: run.imageURL)
            let row = parts.first { if case .tableRow = $0.kind { true } else { $0.kind == .tableHeaderRow } }
            if let last = blocks.indices.last, isSame(intent, current, row: row) {
                // The cells of a row stay on one line.
                if let cell = parts.first?.identity, row != nil, cell != currentCell {
                    blocks[last].text += AttributedString("  |  ")
                    currentCell = cell
                }
                blocks[last].text += piece
                continue
            }
            current = intent
            currentCell = parts.first?.identity
            blocks.append(block(piece, parts: parts, row: row, seenItems: &seenItems))
        }
        return blocks.map { block in
            var block = block
            while block.text.characters.last?.isNewline == true { block.text.characters.removeLast() }
            return block
        }.filter { $0.kind == .rule || !$0.text.characters.allSatisfy(\.isWhitespace) }
    }

    private static func plain(_ text: String) -> CopyBlock {
        CopyBlock(kind: .paragraph, text: AttributedString(text), marker: nil, listDepth: 0, isQuote: false)
    }

    private static func isSame(
        _ intent: PresentationIntent?, _ current: PresentationIntent?, row: PresentationIntent.IntentType?
    ) -> Bool {
        if let row { return current?.components.contains { $0.identity == row.identity } ?? false }
        return intent == current
    }

    private static func block(
        _ text: AttributedString, parts: [PresentationIntent.IntentType], row: PresentationIntent.IntentType?,
        seenItems: inout Set<Int>
    ) -> CopyBlock {
        var kind = CopyBlock.Kind.paragraph
        var marker: String?
        var depth = 0
        var isQuote = false
        if let row { kind = .tableRow(isHeader: row.kind == .tableHeaderRow) }
        // From the inside out: the first list item is the one this block is in.
        for (index, part) in parts.enumerated() {
            switch part.kind {
            case .header(let level): kind = .heading(level)
            case .codeBlock: kind = .code
            case .thematicBreak: kind = .rule
            case .blockQuote: isQuote = true
            case .listItem(let ordinal):
                depth += 1
                guard depth == 1, seenItems.insert(part.identity).inserted else { continue }
                let isOrdered = parts.dropFirst(index + 1).first?.kind == .orderedList
                marker = isOrdered ? "\(ordinal)." : "•"
            default: break
            }
        }
        return CopyBlock(kind: kind, text: text, marker: marker, listDepth: depth, isQuote: isQuote)
    }

    /// Keeps only links that a browser or a mail app opens, and puts a link where a picture was.
    private static func cleaned(_ text: AttributedString, link: URL?, image: URL?) -> AttributedString {
        var text = text
        if let image {
            let name = String(text.characters).replacingOccurrences(of: "\u{FFFC}", with: "").trimmed
            text = AttributedString(name.isEmpty ? "Picture" : "Picture: \(name)")
            text.link = SavedRow.webURL(image.absoluteString)
        } else if let link {
            let isMail = link.scheme?.lowercased() == "mailto"
            text.link = isMail ? link : SavedRow.webURL(link.absoluteString)
        }
        return text
    }
}
