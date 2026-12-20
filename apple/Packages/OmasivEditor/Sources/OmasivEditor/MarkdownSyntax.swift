import Foundation

/// Where Markdown's signs are in a text, for the editor's light styling and its commands (ADR 0136). It never changes the text.
enum MarkdownSyntax {
    enum Kind: Equatable, Sendable {
        /// The signs themselves, which are drawn faint.
        case sign
        case heading(Int)
        case bold, italic, strikethrough
        case code, codeBlock
        case quote
        case link
    }

    struct Span: Equatable, Sendable {
        let range: NSRange
        let kind: Kind
    }

    private static func pattern(_ text: String) -> NSRegularExpression {
        // The patterns are written here, so one that does not compile is a mistake in this file.
        // swift-format-ignore
        try! NSRegularExpression(pattern: text, options: .anchorsMatchLines)
    }

    private static let fence = pattern(#"^ {0,3}(?:```|~~~).*$"#)
    private static let heading = pattern(#"^ {0,3}(#{1,6})[ \t]+.*$"#)
    private static let quote = pattern(#"^ {0,3}(>[ \t]?).*$"#)
    private static let marker = pattern(#"^[ \t]*((?:[-*+]|\d{1,9}[.)])(?:[ \t]+\[[ xX]\])?)[ \t]+"#)
    private static let code = pattern(#"(`+)(?!`)(.+?)(?<!`)\1(?!`)"#)
    private static let link = pattern(#"!?\[([^\]\n]*)\](\([^)\n]*\))"#)
    /// Bold and italic at once.
    private static let both = pattern(#"(?<!\*)\*\*\*(?=[^\s*])([^*\n]+?)(?<=[^\s*])\*\*\*(?!\*)"#)
    private static let bold = pattern(#"(\*\*|__)(?=\S)(.+?)(?<=\S)\1"#)
    private static let italic = pattern(
        #"(?<![\*\w])(\*)(?![\*\s])([^\*\n]+?)(?<![\s\*])\*(?!\*)|(?<![_\w])(_)(?![_\s])([^_\n]+?)(?<![\s_])_(?![_\w])"#
    )
    private static let strikethrough = pattern(#"(~~)(?=\S)(.+?)(?<=\S)~~"#)

    /// The lines that open or close a block of code.
    static func fences(in text: String) -> [NSRange] {
        fence.matches(in: text, range: NSRange(location: 0, length: (text as NSString).length)).map(\.range)
    }

    /// The blocks of code with their fences. One that is not closed goes on to the end.
    static func blocks(_ fences: [NSRange], length: Int) -> [NSRange] {
        stride(from: 0, to: fences.count, by: 2).map { index in
            let start = fences[index].location
            let end = index + 1 < fences.count ? NSMaxRange(fences[index + 1]) : length
            return NSRange(location: start, length: end - start)
        }
    }

    /// - Parameter range: whole lines.
    static func spans(in text: String, range: NSRange, fences: [NSRange]) -> [Span] {
        var found: [Span] = []
        let blocks = blocks(fences, length: (text as NSString).length)
        for block in blocks {
            if let part = block.intersection(range), part.length > 0 {
                found.append(Span(range: part, kind: .codeBlock))
            }
        }
        for line in fences where line.intersection(range) != nil { found.append(Span(range: line, kind: .sign)) }

        var taken: [NSRange] = blocks
        func each(_ pattern: NSRegularExpression, _ body: (NSTextCheckingResult) -> Void) {
            for match in pattern.matches(in: text, range: range)
            where !taken.contains(where: { ($0.intersection(match.range)?.length ?? 0) > 0 }) {
                body(match)
            }
        }
        each(heading) {
            found.append(Span(range: $0.range, kind: .heading($0.range(at: 1).length)))
            found.append(Span(range: $0.range(at: 1), kind: .sign))
        }
        each(quote) {
            found.append(Span(range: $0.range, kind: .quote))
            found.append(Span(range: $0.range(at: 1), kind: .sign))
        }
        each(marker) { found.append(Span(range: $0.range(at: 1), kind: .sign)) }
        func wrapped(_ match: NSTextCheckingResult, sign: Int, _ kind: Kind) {
            let length = match.range(at: sign).length
            found.append(Span(range: match.range, kind: kind))
            found.append(Span(range: NSRange(location: match.range.location, length: length), kind: .sign))
            found.append(Span(range: NSRange(location: NSMaxRange(match.range) - length, length: length), kind: .sign))
        }
        // Nothing inside code or an address is Markdown.
        var plain: [NSRange] = []
        each(code) {
            wrapped($0, sign: 1, .code)
            plain.append($0.range)
        }
        taken += plain
        plain = []
        each(link) {
            found.append(Span(range: $0.range(at: 1), kind: .link))
            found.append(Span(range: $0.range(at: 2), kind: .sign))
            plain.append($0.range(at: 2))
        }
        taken += plain
        plain = []
        each(both) {
            let inner = NSRange(location: $0.range.location + 2, length: $0.range.length - 4)
            for (part, sign, kind) in [($0.range, 2, Kind.bold), (inner, 1, .italic)] {
                found.append(Span(range: part, kind: kind))
                found.append(Span(range: NSRange(location: part.location, length: sign), kind: .sign))
                found.append(Span(range: NSRange(location: NSMaxRange(part) - sign, length: sign), kind: .sign))
            }
            plain.append($0.range)
        }
        taken += plain
        each(bold) { wrapped($0, sign: 1, .bold) }
        each(italic) { wrapped($0, sign: $0.range(at: 1).location == NSNotFound ? 3 : 1, .italic) }
        each(strikethrough) { wrapped($0, sign: 1, .strikethrough) }
        return found
    }

    /// The links in the lines, as a whole and by their text. A picture is not one.
    static func links(in text: String, range: NSRange) -> [(whole: NSRange, text: NSRange)] {
        link.matches(in: text, range: range).compactMap {
            (text as NSString).character(at: $0.range.location) == 0x21 ? nil : ($0.range, $0.range(at: 1))
        }
    }
}
