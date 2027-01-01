import Foundation
import Observation

/// Finds and replaces words in an editor's text (ADR 0281). The host shows the words and the matches; the text has each match
/// lit, and the one being looked at more so.
@MainActor
@Observable
public final class TextSearch {
    public var query = "" { didSet { if query != oldValue { look() } } }
    public var replacement = ""
    public var options: Options = [] { didSet { if options != oldValue { look() } } }
    /// Why the words can't be looked for, when they are an expression.
    public private(set) var problem: Problem?
    /// Where the words are, in UTF-16.
    public private(set) var matches: [NSRange] = []
    /// The match being looked at, in `matches`.
    public private(set) var current: Int?
    /// The matches are lit, and follow the text.
    public private(set) var isOn = false
    /// Goes up each time the search is asked for, so that its field takes the cursor again.
    public private(set) var asked = 0

    /// How the words are looked for. With none, they are found in any case, with or without accents, and inside longer words.
    public struct Options: OptionSet, Sendable {
        public let rawValue: Int
        public init(rawValue: Int) { self.rawValue = rawValue }

        /// The words are a regular expression, whose groups the replacement can name ($1). Accents and whole words are then for
        /// the expression to say.
        public static let expression = Options(rawValue: 1)
        public static let matchCase = Options(rawValue: 2)
        public static let matchAccents = Options(rawValue: 4)
        public static let wholeWords = Options(rawValue: 8)
    }

    public enum Problem: Error { case notAnExpression, tooSlow }

    @ObservationIgnored weak var editor: MarkdownEditorController?
    /// The current match is the first one from here on.
    @ObservationIgnored private var start = 0
    /// A match was chosen while the text was not on the screen.
    @ObservationIgnored private var wantsPlace = false

    /// Starts from the cursor, with the selected words if there are any.
    public func open() {
        asked += 1
        let wasOn = isOn
        isOn = true
        if let (text, selection) = editor?.state, NSMaxRange(selection) <= (text as NSString).length {
            if !wasOn || selection.length > 0 { start = selection.location }
            let words = (text as NSString).substring(with: selection)
            if !words.isEmpty, !words.contains(where: \.isNewline), words != query {
                query = words
                return
            }
        }
        look()
    }

    /// Takes the light off the text. The words are kept for the next time.
    public func close() {
        guard isOn else { return }
        (isOn, matches, current, problem, wantsPlace) = (false, [], nil, nil, false)
        editor?.restyleAll()
    }

    /// Puts the cursor in the text, with the current match selected.
    public func returnToText() {
        if let current, matches.indices.contains(current) { editor?.select(matches[current]) }
        editor?.focus()
    }

    /// The next match, or the one before; past the last is the first again.
    public func move(by step: Int) {
        guard !matches.isEmpty else { return }
        go(to: ((current ?? 0) + step + matches.count) % matches.count)
    }

    public func go(to index: Int) {
        guard matches.indices.contains(index) else { return }
        current = index
        start = matches[index].location
        editor?.light(matches, current: index)
        showPlace()
    }

    /// Changes the current match, and goes on to the next.
    public func replace() {
        guard let current, matches.indices.contains(current), let text = editor?.state?.0 else { return }
        let range = matches[current]
        let new = newWords(in: text)(range)
        let length = (new as NSString).length
        // Not what was just written, which can have the words in it too.
        start = range.location + length
        guard editor?.make(TextEdit(range: range, text: new, selection: NSRange(location: start, length: 0))) == true
        else { return }
        textChanged()
        showPlace()
    }

    /// Changes every match, as one step to undo.
    public func replaceAll() {
        guard let first = matches.first, let last = matches.last, let text = editor?.state?.0 else { return }
        let whole = NSRange(location: first.location, length: NSMaxRange(last) - first.location)
        let new = NSMutableString(string: (text as NSString).substring(with: whole))
        let words = newWords(in: text)
        for match in matches.reversed() {
            new.replaceCharacters(
                in: NSRange(location: match.location - whole.location, length: match.length), with: words(match))
        }
        start = first.location
        editor?.make(TextEdit(range: whole, text: new as String, selection: NSRange(location: start, length: 0)))
        textChanged()
    }

    /// The text was edited, or is on the screen again. Its edited lines have lost their light.
    func textChanged() {
        guard isOn, let text = editor?.state?.0 else { return }
        find(in: text)
        editor?.light(matches, current: current)
        if wantsPlace { showPlace() }
    }

    /// Looks for other words, so what was lit goes dark.
    private func look() {
        guard isOn else { return }
        guard let text = editor?.state?.0 else {
            wantsPlace = true
            return
        }
        find(in: text)
        editor?.restyleAll()
        editor?.light(matches, current: current)
        showPlace()
    }

    private func find(in text: String) {
        var found: [NSRange] = []
        var problem: Problem?
        do { found = try Self.matches(of: query, in: text, options: options) } catch { problem = error }
        if problem != self.problem { self.problem = problem }
        if found != matches { matches = found }
        let next = found.isEmpty ? nil : found.firstIndex { $0.location >= start } ?? 0
        if next != current { current = next }
    }

    private func showPlace() {
        guard let current else { return }
        wantsPlace = editor?.show(matches[current]) != true
    }

    /// What takes a match's place: the replacement as it is, or with an expression's groups put in.
    private func newWords(in text: String) -> (NSRange) -> String {
        guard options.contains(.expression), let expression = try? Self.expression(query, options) else {
            return { [replacement] _ in replacement }
        }
        return { [replacement] range in
            // The text around the match can be a part of the expression.
            let found = expression.firstMatch(
                in: text, options: [.withTransparentBounds, .withoutAnchoringBounds], range: range)
            return found.map { expression.replacementString(for: $0, in: text, offset: 0, template: replacement) } ?? replacement
        }
    }

    nonisolated private static func expression(_ query: String, _ options: Options) throws -> NSRegularExpression {
        try NSRegularExpression(
            pattern: query, options: options.contains(.matchCase) ? .anchorsMatchLines : [.anchorsMatchLines, .caseInsensitive])
    }

    /// Every place the words are, none over another.
    nonisolated static func matches(of query: String, in text: String, options: Options = []) throws(Problem) -> [NSRange] {
        guard !query.isEmpty else { return [] }
        return options.contains(.expression)
            ? try matches(ofExpression: query, in: text, options: options) : matches(ofWords: query, in: text as NSString, options: options)
    }

    nonisolated private static func matches(ofWords query: String, in text: NSString, options: Options) -> [NSRange] {
        var compare: NSString.CompareOptions = []
        if !options.contains(.matchCase) { compare.insert(.caseInsensitive) }
        if !options.contains(.matchAccents) { compare.insert(.diacriticInsensitive) }
        var found: [NSRange] = []
        var at = 0
        while at < text.length {
            let range = text.range(of: query, options: compare, range: NSRange(location: at, length: text.length - at))
            guard range.location != NSNotFound, range.length > 0 else { break }
            if !options.contains(.wholeWords) || isWhole(range, in: text) { found.append(range) }
            at = NSMaxRange(range)
        }
        return found
    }

    /// No letter or digit goes on at either end.
    nonisolated private static func isWhole(_ range: NSRange, in text: NSString) -> Bool {
        func isLetter(_ at: Int) -> Bool {
            guard at >= 0, at < text.length else { return false }
            let character = text.substring(with: text.rangeOfComposedCharacterSequence(at: at)).first
            return character.map { $0.isLetter || $0.isNumber } ?? false
        }
        let end = NSMaxRange(range)
        return !(isLetter(range.location - 1) && isLetter(range.location)) && !(isLetter(end - 1) && isLetter(end))
    }

    /// An expression can need more time than there is, such as `(a+)+$`, and the text can't wait for it.
    nonisolated private static func matches(
        ofExpression query: String, in text: String, options: Options
    ) throws(Problem) -> [NSRange] {
        guard let expression = try? expression(query, options) else { throw .notAnExpression }
        var found: [NSRange] = []
        var isTooSlow = false
        let clock = ContinuousClock()
        let end = clock.now + .milliseconds(300)
        expression.enumerateMatches(
            in: text, options: .reportProgress, range: NSRange(location: 0, length: (text as NSString).length)
        ) { result, flags, stop in
            if let result, result.range.length > 0 { found.append(result.range) }
            if flags.contains(.internalError) || clock.now > end {
                isTooSlow = true
                stop.pointee = true
            }
        }
        if isTooSlow { throw .tooSlow }
        return found
    }
}
