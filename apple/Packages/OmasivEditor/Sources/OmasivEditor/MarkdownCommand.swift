import Foundation

/// Something the user can do to the text. Each one takes itself off again where it is already on.
public enum MarkdownCommand: Hashable, Sendable {
    case heading(Int)
    case bold, italic, strikethrough, code, link
    case bulletList, numberedList, taskList
    case quote, codeBlock

    public var title: String {
        switch self {
        case .heading(let level): "Heading \(level)"
        case .bold: "Bold"
        case .italic: "Italic"
        case .strikethrough: "Strikethrough"
        case .code: "Code"
        case .link: "Link"
        case .bulletList: "Bulleted list"
        case .numberedList: "Numbered list"
        case .taskList: "Task list"
        case .quote: "Quote"
        case .codeBlock: "Code block"
        }
    }

    public var symbol: String {
        switch self {
        case .heading: "number"
        case .bold: "bold"
        case .italic: "italic"
        case .strikethrough: "strikethrough"
        case .code: "chevron.left.forwardslash.chevron.right"
        case .link: "link"
        case .bulletList: "list.bullet"
        case .numberedList: "list.number"
        case .taskList: "checklist"
        case .quote: "text.quote"
        case .codeBlock: "curlybraces"
        }
    }

    /// The letter that runs it with the Command key, and with Shift too when `isShifted`.
    public var key: String? {
        switch self {
        case .bold: "b"
        case .italic: "i"
        case .link: "k"
        default: nil
        }
    }

    /// Link has ⇧⌘K, as ⌘K is the app's palette also in the text (ADR 0238).
    public var isShifted: Bool { self == .link }

    /// Its keys as a menu writes them: "⇧⌘K".
    var signs: String? { key.map { (isShifted ? "\u{21E7}" : "") + "\u{2318}" + $0.uppercased() } }

    /// The command that a letter runs with the Command key.
    static func with(key: String?, isShifted: Bool) -> MarkdownCommand? {
        withKeys.first { $0.key == key?.lowercased() && $0.isShifted == isShifted }
    }

    static let withKeys: [MarkdownCommand] = [.bold, .italic, .link]

    /// The formats of words, in the Format menu's first group (ADR 0187).
    public static let textKinds: [MarkdownCommand] = [.bold, .italic, .strikethrough, .code, .link]
    /// The kinds of block a line can be turned into.
    public static let blockKinds: [MarkdownCommand] = [
        .heading(1), .heading(2), .heading(3), .quote, .bulletList, .numberedList, .taskList, .codeBlock,
    ]
    /// The bar above a phone's keyboard (ADR 0266): what is one tap away, and what its two menus have.
    static let keyboardButtons: [MarkdownCommand] = [.bold, .italic, .link]
    static let keyboardStyles: [[MarkdownCommand]] = [
        [.heading(1), .heading(2), .heading(3)], [.quote, .codeBlock], [.strikethrough, .code],
    ]
    static let keyboardLists: [MarkdownCommand] = [.bulletList, .numberedList, .taskList]

    /// The level of the heading the cursor is in.
    static func headingLevel(_ active: Set<MarkdownCommand>) -> Int? {
        active.compactMap { if case .heading(let level) = $0 { level } else { nil } }.first
    }

    /// The symbol of the lists' button: the kind of list the cursor is in.
    static func listSymbol(_ active: Set<MarkdownCommand>) -> String {
        (keyboardLists.first(where: active.contains) ?? .bulletList).symbol
    }

    /// The selection bar's commands, as Pressroom's: the word formats, then heading, quote and list.
    public static let selectionKinds: [MarkdownCommand] = textKinds + [.heading(2), .quote, .bulletList]
}

/// One replacement in a text, and what is selected after it. It is one step to undo.
struct TextEdit: Equatable {
    let range: NSRange
    let text: String
    let selection: NSRange
}

/// What each command does to a text. All positions are UTF-16, as in the system's text views.
enum MarkdownEditing {
    /// Puts a block, such as a picture's line, in the selection's place as a paragraph of its own: a blank line before it
    /// unless it starts the text or follows one, and a line break after it unless one follows. The cursor goes after it.
    static func block(_ block: String, in text: String, selection: NSRange) -> TextEdit {
        let all = text as NSString
        let start = min(max(selection.location, 0), all.length)
        let end = min(start + max(selection.length, 0), all.length)
        let before = all.substring(to: start)
        let lead = before.isEmpty || before.hasSuffix("\n\n") ? "" : before.hasSuffix("\n") ? "\n" : "\n\n"
        let trail = all.substring(from: end).hasPrefix("\n") ? "" : "\n"
        let inserted = lead + block + trail
        let cursor = start + (inserted as NSString).length
        return TextEdit(
            range: NSRange(location: start, length: end - start), text: inserted,
            selection: NSRange(location: cursor, length: 0))
    }

    /// Puts text in the line after the selection, such as a link, with a space before it when it would touch a word. The
    /// cursor goes after it.
    static func inline(_ insert: String, in text: String, selection: NSRange) -> TextEdit {
        let all = text as NSString
        let at = min(max(NSMaxRange(selection), 0), all.length)
        let touches = all.substring(to: at).last.map { $0.isLetter || $0.isNumber } ?? false
        let inserted = (touches ? " " : "") + insert
        return TextEdit(
            range: NSRange(location: at, length: 0), text: inserted,
            selection: NSRange(location: at + (inserted as NSString).length, length: 0))
    }

    /// Puts `new` in the place of the first `old`, such as a picture's line for its placeholder. An empty `new` takes the
    /// line break after `old` too. The cursor stays where the user left it, moved by the change when it is after it.
    /// - Returns: nil when the text has no `old`.
    static func swap(_ old: String, with new: String, in text: String, selection: NSRange) -> TextEdit? {
        let all = text as NSString
        var range = all.range(of: old)
        guard range.location != NSNotFound, !old.isEmpty else { return nil }
        if new.isEmpty, NSMaxRange(range) < all.length, all.character(at: NSMaxRange(range)) == 0x0A { range.length += 1 }
        let shift = (new as NSString).length - range.length
        func moved(_ place: Int) -> Int {
            place >= NSMaxRange(range) ? place + shift : place > range.location ? range.location : place
        }
        let start = moved(selection.location)
        let end = moved(NSMaxRange(selection))
        return TextEdit(range: range, text: new, selection: NSRange(location: start, length: max(0, end - start)))
    }

    /// - Returns: nil when the command does not apply, such as bold in a block of code.
    static func edit(_ command: MarkdownCommand, in string: String, selection: NSRange) -> TextEdit? {
        let page = Page(string, selection)
        switch command {
        case .bold: return page.wrap(.bold, "**")
        case .italic: return page.wrap(.italic, "*")
        case .strikethrough: return page.wrap(.strikethrough, "~~")
        case .code: return page.wrap(.code, "`")
        case .link: return page.link()
        case .heading, .bulletList, .numberedList, .taskList: return page.mark(command)
        case .quote: return page.quote()
        case .codeBlock: return page.codeBlock()
        }
    }

    /// The commands that are on where the selection is.
    static func active(in string: String, selection: NSRange) -> Set<MarkdownCommand> {
        let page = Page(string, selection)
        if page.block != nil { return [.codeBlock] }
        var found: Set<MarkdownCommand> = []
        for (command, kind) in [
            (MarkdownCommand.bold, MarkdownSyntax.Kind.bold), (.italic, .italic), (.strikethrough, .strikethrough),
            (.code, .code),
        ] where page.isOn(kind) { found.insert(command) }
        if page.linkHere != nil { found.insert(.link) }
        if let command = page.commonMark { found.insert(command) }
        if page.isQuote { found.insert(.quote) }
        return found
    }

    /// What Return does in a list or a quote: it starts the next item, or ends the list on an empty one.
    /// - Returns: nil when it is a plain new line.
    static func newLine(in string: String, selection: NSRange) -> TextEdit? {
        let page = Page(string, selection)
        guard selection.length == 0, page.block == nil, let line = page.lines.first else { return nil }
        let shape = Page.shape(page.text.substring(with: line))
        let isList = shape.command.map { if case .heading = $0 { false } else { true } } ?? false
        let start = line.location + shape.quote + (isList ? shape.mark : 0)
        guard isList || shape.hasQuote, selection.location >= start else { return nil }
        let rest = page.text.substring(with: NSRange(location: start, length: NSMaxRange(line) - start))
        if rest.allSatisfy(\.isWhitespace) {
            let from = isList ? line.location + shape.quote : line.location
            return TextEdit(
                range: NSRange(location: from, length: NSMaxRange(line) - from), text: "",
                selection: NSRange(location: from, length: 0))
        }
        let words = page.text.substring(with: line) as NSString
        var next = words.substring(to: shape.quote)
        if isList {
            let mark = words.substring(with: NSRange(location: shape.quote, length: shape.mark))
            switch shape.command {
            case .numberedList:
                let digits = mark.prefix(while: \.isNumber)
                next += "\((Int(digits) ?? 0) + 1)" + mark.dropFirst(digits.count)
            case .taskList: next += mark.replacing(/\[[xX]\]/, with: "[ ]")
            default: next += mark
            }
        }
        let text = "\n" + next
        return TextEdit(
            range: selection, text: text,
            selection: NSRange(location: selection.location + text.utf16.count, length: 0))
    }
}

/// A small change. Several of them make one edit.
private struct Change {
    let range: NSRange
    let text: String

    init(_ location: Int, _ length: Int = 0, _ text: String = "") {
        range = NSRange(location: location, length: length)
        self.text = text
    }
}

/// A text with a selection, and the lines that it touches.
private struct Page {
    let string: String
    let text: NSString
    let selection: NSRange
    let fences: [NSRange]
    /// The touched lines as a whole.
    let range: NSRange
    /// The touched lines, each without its end.
    let lines: [NSRange]

    init(_ string: String, _ selection: NSRange) {
        self.string = string
        self.selection = selection
        let text = string as NSString
        self.text = text
        fences = MarkdownSyntax.fences(in: string)
        range = text.lineRange(for: selection)
        var lines: [NSRange] = []
        var start = range.location
        repeat {
            var (next, end) = (0, 0)
            text.getLineStart(nil, end: &next, contentsEnd: &end, for: NSRange(location: start, length: 0))
            lines.append(NSRange(location: start, length: end - start))
            guard next > start else { break }
            start = next
        } while start < NSMaxRange(range)
        self.lines = lines
    }

    /// The block of code that the selection touches.
    var block: Int? {
        MarkdownSyntax.blocks(fences, length: text.length).firstIndex {
            selection.location <= NSMaxRange($0) && NSMaxRange(selection) >= $0.location
                && (selection.length == 0 || ($0.intersection(selection)?.length ?? 0) > 0)
        }
    }

    // MARK: Signs around words

    private struct Wrap {
        let range: NSRange
        let sign: Int
    }

    private func wraps(_ kind: MarkdownSyntax.Kind) -> [Wrap] {
        let spans = MarkdownSyntax.spans(in: string, range: range, fences: fences)
        return spans.filter { $0.kind == kind }.map { span in
            let sign = spans.first { $0.kind == .sign && $0.range.location == span.range.location }
            return Wrap(range: span.range, sign: sign?.range.length ?? 0)
        }
    }

    /// The selected words, line by line, because the signs do not work over the end of a paragraph. The lines' own signs and
    /// the spaces at the ends are left out.
    private var parts: [NSRange] {
        lines.compactMap { line in
            guard let part = line.intersection(selection), part.length > 0 else { return nil }
            let shape = Self.shape(text.substring(with: line))
            var start = max(part.location, line.location + shape.quote + shape.mark)
            var end = NSMaxRange(part)
            while start < end, isSpace(start) { start += 1 }
            while end > start, isSpace(end - 1) { end -= 1 }
            return end > start ? NSRange(location: start, length: end - start) : nil
        }
    }

    private func isSpace(_ place: Int) -> Bool { [0x20, 0x09].contains(text.character(at: place)) }

    private func holds(_ wrap: NSRange, _ part: NSRange) -> Bool {
        part.length == 0
            ? wrap.location < part.location && part.location < NSMaxRange(wrap)
            : wrap.location <= part.location && NSMaxRange(part) <= NSMaxRange(wrap)
    }

    func isOn(_ kind: MarkdownSyntax.Kind) -> Bool {
        let wraps = wraps(kind)
        let parts = selection.length == 0 ? [selection] : parts
        return !wraps.isEmpty && !parts.isEmpty
            && parts.allSatisfy { part in wraps.contains { holds($0.range, part) } }
    }

    func wrap(_ kind: MarkdownSyntax.Kind, _ sign: String) -> TextEdit? {
        guard block == nil else { return nil }
        let all = wraps(kind)
        let size = sign.utf16.count
        func removing(_ wrap: Wrap) -> [Change] {
            [Change(wrap.range.location, wrap.sign), Change(NSMaxRange(wrap.range) - wrap.sign, wrap.sign)]
        }
        if isOn(kind) {
            let parts = selection.length == 0 ? [selection] : parts
            return compose(
                all.filter { wrap in parts.contains { holds(wrap.range, $0) } }.flatMap(removing))
        }
        var parts = parts
        if selection.length == 0 {
            if isBetweenSigns(sign) {
                return compose([Change(selection.location - size, size), Change(selection.location, size)])
            }
            guard let word = wordAround(selection.location) else {
                return TextEdit(
                    range: selection, text: sign + sign,
                    selection: NSRange(location: selection.location + size, length: 0))
            }
            parts = [word]
        }
        let selected = parts
        guard !selected.isEmpty else { return nil }
        var changes: [Change] = []
        for var part in parts {
            // One that the part touches becomes a piece of the new one.
            let touched = all.filter { ($0.range.intersection(part)?.length ?? 0) > 0 }
            for wrap in touched {
                part = part.union(wrap.range)
                changes += removing(wrap)
            }
            changes += [Change(part.location, 0, sign), Change(NSMaxRange(part), 0, sign)]
        }
        // The words stay selected, without the spaces that were left out of the signs.
        let words = NSRange(
            location: selected[0].location, length: NSMaxRange(selected[selected.count - 1]) - selected[0].location)
        return compose(changes, selecting: selection.length == 0 ? nil : words)
    }

    /// The cursor is in a pair that has nothing in it yet.
    private func isBetweenSigns(_ sign: String) -> Bool {
        let unit = sign.utf16.first!
        var (before, after) = (0, 0)
        while selection.location - before > 0, text.character(at: selection.location - before - 1) == unit {
            before += 1
        }
        while selection.location + after < text.length, text.character(at: selection.location + after) == unit {
            after += 1
        }
        guard before == after else { return false }
        // One star is italic, two are bold and three are both.
        return sign == "*" ? before % 2 == 1 : sign == "**" ? before >= 2 : before == sign.utf16.count
    }

    /// The word with the cursor inside it, and not at its edge.
    private func wordAround(_ place: Int) -> NSRange? {
        func isWord(_ place: Int) -> Bool {
            guard place >= 0, place < text.length else { return false }
            let whole = text.substring(with: text.rangeOfComposedCharacterSequence(at: place))
            return whole.first.map { $0.isLetter || $0.isNumber } ?? false
        }
        guard isWord(place - 1), isWord(place) else { return nil }
        var (start, end) = (place, place)
        while isWord(start - 1) { start = text.rangeOfComposedCharacterSequence(at: start - 1).location }
        while isWord(end) { end = NSMaxRange(text.rangeOfComposedCharacterSequence(at: end)) }
        return NSRange(location: start, length: end - start)
    }

    // MARK: Links

    var linkHere: (whole: NSRange, text: NSRange)? {
        MarkdownSyntax.links(in: string, range: range).first { holds($0.whole, selection) }
    }

    func link() -> TextEdit? {
        guard block == nil else { return nil }
        if let link = linkHere {
            let end = NSMaxRange(link.text)
            return compose([Change(link.whole.location, 1), Change(end, NSMaxRange(link.whole) - end)])
        }
        guard lines.count == 1 else { return nil }
        let words = text.substring(with: selection)
        if words.wholeMatch(of: /(?:https?:\/\/|mailto:)\S+/) != nil {
            return TextEdit(
                range: selection, text: "[](\(words))", selection: NSRange(location: selection.location + 1, length: 0))
        }
        // The cursor goes to what is still missing.
        let place = selection.location + (selection.length == 0 ? 1 : selection.length + 3)
        return TextEdit(range: selection, text: "[\(words)]()", selection: NSRange(location: place, length: 0))
    }

    // MARK: Signs before lines

    struct Shape {
        /// The indent and the quote's signs.
        var quote = 0
        var hasQuote = false
        /// The heading's or the list's sign, with its spaces.
        var mark = 0
        var command: MarkdownCommand?
    }

    static func shape(_ line: String) -> Shape {
        let pattern = /^([ \t]*(?:>[ \t]?)*)(#{1,6}[ \t]+|(?:[-*+]|[0-9]{1,9}[.)])[ \t]+(?:\[[ xX]\][ \t]+)?)?/
        guard let match = line.prefixMatch(of: pattern) else { return Shape() }
        var shape = Shape(quote: match.1.utf16.count, hasQuote: match.1.contains(">"))
        guard let mark = match.2, let first = mark.first else { return shape }
        shape.mark = mark.utf16.count
        if first == "#" {
            shape.command = .heading(mark.prefix { $0 == "#" }.count)
        } else if mark.contains("[") {
            shape.command = .taskList
        } else {
            shape.command = first.isNumber ? .numberedList : .bulletList
        }
        return shape
    }

    /// The lines with words, or the one line there is.
    private var marked: [NSRange] {
        guard lines.count > 1 else { return lines }
        return lines.filter { !text.substring(with: $0).allSatisfy(\.isWhitespace) }
    }

    /// The heading or the list that all the lines are.
    var commonMark: MarkdownCommand? {
        let found = marked.map { Self.shape(text.substring(with: $0)).command }
        guard let first = found.first, found.allSatisfy({ $0 == first }) else { return nil }
        return first
    }

    func mark(_ command: MarkdownCommand) -> TextEdit? {
        guard block == nil else { return nil }
        let isOn = commonMark == command
        var numbers: [Int: Int] = [:]
        let changes = marked.map { line in
            let shape = Self.shape(text.substring(with: line))
            var sign = ""
            switch command {
            case _ where isOn: break
            case .heading(let level): sign = String(repeating: "#", count: level) + " "
            case .numberedList:
                // A deeper list starts again under its next item.
                numbers = numbers.filter { $0.key <= shape.quote }
                numbers[shape.quote, default: 0] += 1
                sign = "\(numbers[shape.quote] ?? 1). "
            case .taskList: sign = "- [ ] "
            default: sign = "- "
            }
            return Change(line.location + shape.quote, shape.mark, sign)
        }
        return compose(changes)
    }

    private func quoteSign(_ line: NSRange) -> Int? {
        text.substring(with: line).prefixMatch(of: /[ ]{0,3}>[ \t]?/).map { $0.output.utf16.count }
    }

    var isQuote: Bool { lines.allSatisfy { quoteSign($0) != nil } }

    func quote() -> TextEdit? {
        guard block == nil else { return nil }
        // The empty lines between have the sign too, or it would be several quotes.
        return compose(
            isQuote
                ? lines.map { Change($0.location, quoteSign($0) ?? 0) }
                : lines.map { Change($0.location, 0, "> ") })
    }

    func codeBlock() -> TextEdit? {
        if let block {
            let ends = fences[(2 * block)..<min(2 * block + 2, fences.count)]
            return compose(
                ends.enumerated().map { index, fence in
                    let line = text.lineRange(for: fence)
                    // The last line of the text has no end of its own, so the one before it goes.
                    if index == 1, NSMaxRange(line) == NSMaxRange(fence), line.location > NSMaxRange(ends.first!) + 1 {
                        return Change(line.location - 1, line.length + 1)
                    }
                    return Change(line.location, line.length)
                })
        }
        guard let first = lines.first, let last = lines.last else { return nil }
        let sign = "```"
        return compose(
            [Change(first.location, 0, sign + "\n"), Change(NSMaxRange(last), 0, "\n" + sign)], isInside: true)
    }

    // MARK: Putting it together

    /// - Parameter isInside: an empty selection stays before what is added right after it.
    private func compose(_ changes: [Change], selecting: NSRange? = nil, isInside: Bool = false) -> TextEdit? {
        let changes = changes.sorted {
            ($0.range.location, $0.range.length) < ($1.range.location, $1.range.length)
        }
        guard let first = changes.first else { return nil }
        let start = first.range.location
        let end = changes.map { NSMaxRange($0.range) }.max() ?? start
        var result = ""
        var place = start
        for change in changes {
            result += text.substring(with: NSRange(location: place, length: change.range.location - place))
            result += change.text
            place = NSMaxRange(change.range)
        }
        result += text.substring(with: NSRange(location: place, length: end - place))

        /// Where a place in the old text is in the new one.
        func moved(_ old: Int, isEnd: Bool) -> Int {
            var shift = 0
            var hasPassed = false
            for change in changes {
                let size = change.text.utf16.count
                if change.range.length == 0 {
                    let isHere = change.range.location == old && !isEnd && !(isInside && hasPassed)
                    if change.range.location < old || isHere { shift += size }
                    if isHere { hasPassed = true }
                } else if NSMaxRange(change.range) <= old {
                    shift += size - change.range.length
                } else if change.range.location < old {
                    return change.range.location + shift + min(size, old - change.range.location)
                }
            }
            return old + shift
        }
        let selection = selecting ?? selection
        let from = moved(selection.location, isEnd: false)
        let to = selection.length == 0 ? from : max(from, moved(NSMaxRange(selection), isEnd: true))
        return TextEdit(
            range: NSRange(location: start, length: end - start), text: result,
            selection: NSRange(location: from, length: to - from))
    }
}
