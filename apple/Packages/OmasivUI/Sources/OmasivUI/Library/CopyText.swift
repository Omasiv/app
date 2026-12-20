import Foundation

/// How a paragraph of a copy is drawn.
struct CopyParagraph: Equatable, Sendable {
    enum Kind: Equatable, Sendable {
        case body
        case heading(Int)
        case code
        case rule
    }

    var kind = Kind.body
    /// "•" or "2." on the first paragraph of a list item.
    var marker: String?
    var listDepth = 0
    var isQuote = false
    /// Where it is in the text, without the line's end.
    var range = NSRange()
}

/// Text with the places of its paragraphs, links and styles. It knows no fonts, so it can be made away from the main thread
/// and tested without a screen.
struct CopyText: Equatable, Sendable {
    struct Piece: Equatable, Sendable {
        let range: NSRange
        var style: InlinePresentationIntent = []
        var link: URL?
        /// A list's bullet or number, which is not part of what the page says.
        var isMarker = false
    }

    private(set) var string = ""
    private(set) var pieces: [Piece] = []
    private(set) var paragraphs: [CopyParagraph] = []

    /// A line's end inside a paragraph. The text view then draws the paragraph, such as a block of code, as one.
    private static let softEnd = "\u{2028}"
    private static let drawn: InlinePresentationIntent = [.emphasized, .stronglyEmphasized, .code, .strikethrough]

    mutating func append(_ words: AttributedString, as shape: CopyParagraph) {
        var words = words
        if shape.kind == .rule { words = AttributedString("\u{00A0}") }
        while shape.kind != .rule, words.characters.last?.isWhitespace == true { words.characters.removeLast() }
        while shape.kind == .body, words.characters.first?.isWhitespace == true { words.characters.removeFirst() }
        guard !words.characters.isEmpty else { return }
        if !string.isEmpty { string += "\n" }
        var shape = shape
        let start = length
        if let marker = shape.marker {
            string += marker + "\t"
            pieces.append(Piece(range: NSRange(location: start, length: length - start), isMarker: true))
        }
        for run in words.runs {
            let from = length
            string += String(words[run.range].characters).replacingOccurrences(of: "\n", with: Self.softEnd)
            // The parser marks line breaks as a style too.
            let style = (run.inlinePresentationIntent ?? []).intersection(Self.drawn)
            guard !style.isEmpty || run.link != nil else { continue }
            pieces.append(Piece(range: NSRange(location: from, length: length - from), style: style, link: run.link))
        }
        shape.range = NSRange(location: start, length: length - start)
        paragraphs.append(shape)
    }

    private var length: Int { string.utf16.count }

    /// What the user selected, without the lists' markers.
    func passage(_ range: NSRange) -> String {
        let text = string as NSString
        guard let range = range.intersection(NSRange(location: 0, length: text.length)), range.length > 0 else {
            return ""
        }
        let found = NSMutableString(string: text.substring(with: range))
        for piece in pieces.reversed() where piece.isMarker {
            guard let overlap = piece.range.intersection(range), overlap.length > 0 else { continue }
            found.deleteCharacters(in: NSRange(location: overlap.location - range.location, length: overlap.length))
        }
        return (found as String).replacingOccurrences(of: Self.softEnd, with: "\n").trimmed
    }
}

/// A highlight's place in a text.
struct CopyMark: Equatable, Sendable {
    let range: NSRange
    /// Its position in the item's list of highlights.
    let highlight: Int
}

enum CopyMarks {
    /// Finds each highlight's first place in the copy. White space does not count, because another app may have broken the
    /// lines elsewhere. One that is no longer in the copy has no place.
    /// - Returns: the marks of each segment, by the segment's position.
    static func find(_ highlights: [String], in segments: [CopySegment]) -> [Int: [CopyMark]] {
        guard !highlights.isEmpty else { return [:] }
        var letters: [UInt16] = []
        var places: [(segment: Int, offset: Int)] = []
        for (index, segment) in segments.enumerated() {
            guard case .text(let text) = segment else { continue }
            var markers = text.pieces.filter(\.isMarker).map(\.range)[...]
            for (offset, unit) in text.string.utf16.enumerated() {
                while let first = markers.first, NSMaxRange(first) <= offset { markers.removeFirst() }
                if let first = markers.first, first.contains(offset) { continue }
                guard !isSpace(unit) else { continue }
                letters.append(unit)
                places.append((index, offset))
            }
        }
        let hay = String(decoding: letters, as: UTF16.self) as NSString
        var marks: [Int: [CopyMark]] = [:]
        for (number, highlight) in highlights.enumerated() {
            let needle = String(decoding: highlight.utf16.filter { !isSpace($0) }, as: UTF16.self)
            guard !needle.isEmpty else { continue }
            let found = hay.range(of: needle, options: .literal)
            guard found.location != NSNotFound else { continue }
            var start = found.location
            let end = NSMaxRange(found)
            while start < end {
                let segment = places[start].segment
                var last = start
                while last + 1 < end, places[last + 1].segment == segment { last += 1 }
                let from = places[start].offset
                let range = NSRange(location: from, length: places[last].offset - from + 1)
                marks[segment, default: []].append(CopyMark(range: range, highlight: number))
                start = last + 1
            }
        }
        return marks
    }

    private static func isSpace(_ unit: UInt16) -> Bool {
        Unicode.Scalar(unit).map(CharacterSet.whitespacesAndNewlines.contains) ?? false
    }
}

extension NSRange {
    fileprivate func contains(_ offset: Int) -> Bool { offset >= location && offset < NSMaxRange(self) }
}
