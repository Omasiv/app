import Foundation
import Observation

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// Runs commands in an editor, and says which ones are on at the cursor.
@MainActor
@Observable
public final class MarkdownEditorController {
    public private(set) var active: Set<MarkdownCommand> = []
    /// The cursor is in the text.
    public internal(set) var isFocused = false

    #if os(macOS)
        @ObservationIgnored private weak var view: MarkdownNSTextView?
    #else
        @ObservationIgnored private weak var view: MarkdownUITextView?
    #endif
    @ObservationIgnored private var wantsFocus = false
    /// The line to show once there is a view.
    @ObservationIgnored private var wantsLine: Int?
    @ObservationIgnored private var wantsFind = false

    /// Some text is selected.
    public private(set) var hasSelection = false
    /// The line the cursor is on, counted from 1; 0 before the text is read.
    public private(set) var cursorLine = 0
    /// Where the cursor or the selection is, in UTF-16. Nil without a text, and while a word is being composed.
    public var selection: NSRange? { state?.1 }

    /// The open `/` menu (ADR 0187): the query's place, what matches, and the one picked with the arrow keys.
    public struct Slash: Equatable {
        public let range: NSRange
        public let matches: [SlashCommand]
        public var index: Int
        /// The slash's line on screen, in the editor's space, with its origin at the top left.
        public let anchor: CGRect
    }

    /// The `/` menu while one is open. Only an editor with its menus over the text (`EditorBarPlace.window`) opens one.
    public private(set) var slash: Slash?
    /// Where the selected text is on screen, in the editor's space; nil without a selection, or while it is off screen.
    public private(set) var selectionPlace: CGRect?
    /// Set by the editor: the slash menu and the selection bar are drawn over the text.
    @ObservationIgnored var menusOverText = false
    /// The slash the user closed with Escape; it stays closed until the cursor leaves it.
    @ObservationIgnored private var closedSlash: Int?

    /// Focus mode, as Pressroom's: the cursor's line stays in the middle and the other paragraphs are dimmed.
    public var isFocusing = false {
        didSet {
            guard isFocusing != oldValue else { return }
            view?.room = isFocusing
            applyFocus()
        }
    }
    /// Escape while focusing, with no menu open: the host leaves focus mode.
    @ObservationIgnored public var onEscape: (@MainActor () -> Void)?
    /// The colour of the dimmed paragraphs, set by the text view from its theme.
    @ObservationIgnored var dimColor: EditorColor = .gray

    /// The host's own entries of the `/` menu, such as `SlashCommand.picture`, run by `onSlashAction`.
    @ObservationIgnored public var slashActions: [SlashCommand] = []
    @ObservationIgnored public var onSlashAction: (@MainActor (SlashCommand) -> Void)?

    /// Takes a picture that is pasted or dropped into the text. Without it, the text view does what it does by itself.
    @ObservationIgnored public var onPicture: (@MainActor (Data) -> Void)?

    /// Finds and replaces words in the text, where the host has a place for it.
    public let search = TextSearch()
    /// The colour of what the search found, set by the text view from its theme.
    @ObservationIgnored var matchColor: EditorColor = .yellow

    public init() { search.editor = self }

    public func run(_ command: MarkdownCommand) {
        guard let (text, selection) = state else { return }
        if let edit = MarkdownEditing.edit(command, in: text, selection: selection) { view?.make(edit) }
        focus()
    }

    /// Puts a block, such as a picture, at the cursor as a paragraph of its own.
    /// - Returns: false when there is no text view to put it in.
    @discardableResult
    public func insertBlock(_ block: String) -> Bool {
        guard let (text, selection) = state else { return false }
        view?.make(MarkdownEditing.block(block, in: text, selection: selection))
        return true
    }

    /// Puts text, such as a link, in the line at the cursor. Selected text stays.
    /// - Returns: false when there is no text view to put it in.
    @discardableResult
    public func insertInline(_ insert: String) -> Bool {
        guard let (text, selection) = state else { return false }
        view?.make(MarkdownEditing.inline(insert, in: text, selection: selection))
        return true
    }

    /// Puts `new` in the place of `old`, such as a picture's line for its placeholder; an empty `new` removes `old`'s line.
    /// - Returns: false when there is no text view, or `old` is not in its text.
    @discardableResult
    public func replace(_ old: String, with new: String) -> Bool {
        guard let (text, selection) = state, let edit = MarkdownEditing.swap(old, with: new, in: text, selection: selection)
        else { return false }
        view?.make(edit)
        return true
    }

    /// Moves the cursor to the start of a line, counted from 1, and scrolls it into view. A line past the end goes to
    /// the end. Without its view yet, it is done once there is one.
    public func reveal(line: Int) {
        guard view != nil else {
            wantsLine = line
            return
        }
        guard let (text, _) = state else { return }
        let range = NSRange(location: Self.offset(ofLine: line, in: text), length: 0)
        #if os(macOS)
            view?.setSelectedRange(range)
            view?.scrollRangeToVisible(range)
        #else
            view?.selectedRange = range
            view?.scrollRangeToVisible(range)
        #endif
        focus()
        let whole = Self.lineRange(at: range.location, in: text)
        // After the scroll has laid the line out.
        DispatchQueue.main.async { [weak self] in self?.flash(whole) }
    }

    /// The line around an offset, without its line break.
    static func lineRange(at offset: Int, in text: String) -> NSRange {
        let ns = text as NSString
        guard ns.length > 0 else { return NSRange(location: 0, length: 0) }
        let line = ns.lineRange(for: NSRange(location: min(offset, ns.length), length: 0))
        var length = line.length
        while length > 0, let scalar = Unicode.Scalar(ns.character(at: line.location + length - 1)),
            CharacterSet.newlines.contains(scalar)
        {
            length -= 1
        }
        return NSRange(location: line.location, length: length)
    }

    /// The line the cursor just jumped to glows, with a bar at its edge, then fades, as Pressroom's editor did, so the
    /// eye finds it.
    private func flash(_ range: NSRange) {
        guard let view else { return }
        let last = NSRange(location: range.location + max(range.length - 1, 0), length: range.length > 0 ? 1 : 0)
        #if os(macOS)
            guard let window = view.window else { return }
            func local(_ r: NSRange) -> CGRect {
                view.convert(window.convertFromScreen(view.firstRect(forCharacterRange: r, actualRange: nil)), from: nil)
            }
            let first = local(NSRange(location: range.location, length: range.length > 0 ? 1 : 0))
            let rect = first.union(local(last))
            // The caret has the theme's accent.
            let accent = view.insertionPointColor ?? .controlAccentColor
            let glow = NSView(frame: CGRect(x: 0, y: rect.minY - 2, width: view.bounds.width, height: rect.height + 4))
            glow.wantsLayer = true
            glow.layer?.backgroundColor = accent.withAlphaComponent(0.16).cgColor
            let bar = CALayer()
            bar.frame = CGRect(x: 0, y: 0, width: 3, height: glow.bounds.height)
            bar.backgroundColor = accent.cgColor
            glow.layer?.addSublayer(bar)
            view.addSubview(glow)
            DispatchQueue.main.asyncAfter(deadline: .now() + 0.6) {
                NSAnimationContext.runAnimationGroup { context in
                    context.duration = 1.2
                    glow.animator().alphaValue = 0
                } completionHandler: {
                    glow.removeFromSuperview()
                }
            }
        #else
            guard let start = view.position(from: view.beginningOfDocument, offset: range.location),
                let end = view.position(from: view.beginningOfDocument, offset: NSMaxRange(range)),
                let whole = view.textRange(from: start, to: end)
            else { return }
            let rects = view.selectionRects(for: whole).map(\.rect).filter { !$0.isEmpty }
            let rect = rects.dropFirst().reduce(rects.first ?? view.caretRect(for: start)) { $0.union($1) }
            let accent = view.tintColor ?? .systemBlue
            let glow = UIView(frame: CGRect(x: 0, y: rect.minY - 2, width: view.bounds.width, height: rect.height + 4))
            glow.isUserInteractionEnabled = false
            glow.backgroundColor = accent.withAlphaComponent(0.16)
            let bar = UIView(frame: CGRect(x: 0, y: 0, width: 3, height: glow.bounds.height))
            bar.backgroundColor = accent
            glow.addSubview(bar)
            view.addSubview(glow)
            UIView.animate(withDuration: 1.2, delay: 0.6, options: [.curveEaseOut]) {
                glow.alpha = 0
            } completion: { _ in
                glow.removeFromSuperview()
            }
        #endif
    }

    /// Where a line starts, in UTF-16.
    static func offset(ofLine line: Int, in text: String) -> Int {
        let ns = text as NSString
        var at = 0
        var current = 1
        while current < line, at < ns.length {
            let next = ns.range(of: "\n", range: NSRange(location: at, length: ns.length - at))
            guard next.location != NSNotFound else { return ns.length }
            at = NSMaxRange(next)
            current += 1
        }
        return min(at, ns.length)
    }

    /// The line an offset is on, counted from 1.
    static func line(at offset: Int, in text: String) -> Int {
        let ns = text as NSString
        let end = min(offset, ns.length)
        var count = 1
        var at = 0
        while at < end {
            let next = ns.range(of: "\n", range: NSRange(location: at, length: end - at))
            guard next.location != NSNotFound else { break }
            count += 1
            at = NSMaxRange(next)
        }
        return count
    }

    /// Puts the cursor in the text, also when the text is not on the screen yet.
    public func focus() {
        guard let view else {
            wantsFocus = true
            return
        }
        #if os(macOS)
            view.window?.makeFirstResponder(view)
        #else
            view.becomeFirstResponder()
        #endif
    }

    #if os(iOS)
        /// Opens the system's find and replace by the keyboard, for the phone (ADR 0281), also when the text is not on the
        /// screen yet.
        public func findByKeyboard() {
            guard let view, view.window != nil else {
                wantsFind = true
                return
            }
            view.isFindInteractionEnabled = true
            view.findInteraction?.presentFindNavigator(showingReplace: true)
        }
    #endif

    public func endEditing() {
        #if os(iOS)
            view?.resignFirstResponder()
        #endif
    }

    /// - Returns: false when it is a plain new line, which the text view makes itself.
    func newLine() -> Bool {
        guard let (text, selection) = state, let edit = MarkdownEditing.newLine(in: text, selection: selection) else {
            return false
        }
        view?.make(edit)
        return true
    }

    func readSelection() {
        guard let (text, selection) = state, NSMaxRange(selection) <= (text as NSString).length else { return }
        if hasSelection != (selection.length > 0) { hasSelection = selection.length > 0 }
        let line = Self.line(at: selection.location, in: text)
        if line != cursorLine { cursorLine = line }
        let found = MarkdownEditing.active(in: text, selection: selection)
        if found != active { active = found }
        readPlaces()
        if isFocusing { applyFocus() }
    }

    /// The paragraph around an offset: the run of non-blank lines, or the blank line itself.
    static func paragraph(at offset: Int, in text: String) -> NSRange {
        let ns = text as NSString
        guard ns.length > 0 else { return NSRange(location: 0, length: 0) }
        func line(_ at: Int) -> NSRange { ns.lineRange(for: NSRange(location: min(max(at, 0), ns.length), length: 0)) }
        func isBlank(_ r: NSRange) -> Bool { ns.substring(with: r).trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }
        var first = line(offset)
        var last = first
        guard !isBlank(first) else { return first }
        while first.location > 0 {
            let before = line(first.location - 1)
            if isBlank(before) { break }
            first = before
        }
        while NSMaxRange(last) < ns.length {
            let after = line(NSMaxRange(last))
            if isBlank(after) || after.length == 0 { break }
            last = after
        }
        return NSRange(location: first.location, length: NSMaxRange(last) - first.location)
    }

    /// The paragraph that stays lit while focusing; nil when nothing is dimmed.
    @ObservationIgnored private var lit: NSRange?
    /// Styles the whole text again, which takes any dimming away; set by the text view.
    @ObservationIgnored var restyle: (() -> Void)?

    /// Dims all but the cursor's paragraph, and brings the cursor's line to the middle; or takes the dimming away.
    /// The dimming is the colours of the text's own styling, faded: never the words, and not a step to undo.
    private func applyFocus() {
        guard view != nil else { return }
        let next = isFocusing ? state.map { Self.paragraph(at: $0.1.location, in: $0.0) } : nil
        if next != lit {
            lit = next
            restyle?()
            if let lit = next, let storage { Self.dim(storage, outside: lit, colour: dimColor) }
        }
        guard isFocusing else { return }
        // After this change is laid out.
        DispatchQueue.main.async { [weak self] in self?.view?.centreCursor() }
    }

    // MARK: For the search

    func restyleAll() {
        restyle?()
        if let lit, let storage { Self.dim(storage, outside: lit, colour: dimColor) }
    }

    /// Gives the matches a colour behind them: never the words, and not a step to undo.
    func light(_ matches: [NSRange], current: Int?) {
        guard let storage else { return }
        storage.beginEditing()
        for (index, match) in matches.enumerated() where NSMaxRange(match) <= storage.length {
            storage.addAttribute(
                .backgroundColor, value: matchColor.withAlphaComponent(index == current ? 0.55 : 0.2), range: match)
        }
        storage.endEditing()
    }

    /// Scrolls to a part of the text, without moving the cursor.
    /// - Returns: false when the text is not on the screen.
    func show(_ range: NSRange) -> Bool {
        guard let view, view.window != nil else { return false }
        view.scrollRangeToVisible(range)
        // After the scroll has laid the line out.
        DispatchQueue.main.async { [weak view] in view?.centre(range.location, unlessWithin: 72) }
        return true
    }

    func select(_ range: NSRange) {
        guard let view, NSMaxRange(range) <= (storage?.length ?? 0) else { return }
        #if os(macOS)
            view.setSelectedRange(range)
        #else
            view.selectedRange = range
        #endif
    }

    @discardableResult
    func make(_ edit: TextEdit) -> Bool {
        guard let view else { return false }
        view.make(edit)
        return true
    }

    private var storage: NSTextStorage? { view?.textStorage }

    /// Fades every colour of the text outside `lit`.
    static func dim(_ storage: NSTextStorage, outside lit: NSRange, colour: EditorColor) {
        let all = storage.length
        let parts = [NSRange(location: 0, length: min(lit.location, all)),
                     NSRange(location: min(NSMaxRange(lit), all), length: max(all - NSMaxRange(lit), 0))]
        storage.beginEditing()
        for part in parts where part.length > 0 {
            storage.enumerateAttribute(.foregroundColor, in: part) { value, range, _ in
                let faded = (value as? EditorColor).map { $0.withAlphaComponent($0.cgColor.alpha * 0.32) } ?? colour
                storage.addAttribute(.foregroundColor, value: faded, range: range)
            }
        }
        storage.endEditing()
    }

    /// Where the selection and the `/` query are on screen; again after a scroll.
    func readPlaces() {
        guard menusOverText, let (text, selection) = state else { return }
        let place = selection.length > 0 ? rect(for: selection) : nil
        if place != selectionPlace { selectionPlace = place }
        var next: Slash?
        if let found = SlashCommand.query(in: text, selection: selection), found.range.location != closedSlash {
            let matches = SlashCommand.matching(found.query, extra: slashActions)
            if !matches.isEmpty, let anchor = rect(for: NSRange(location: found.range.location, length: 1)) {
                let index = slash?.range.location == found.range.location ? min(slash?.index ?? 0, matches.count - 1) : 0
                next = Slash(range: found.range, matches: matches, index: index, anchor: anchor)
            }
        } else if let closed = closedSlash, SlashCommand.query(in: text, selection: selection)?.range.location != closed {
            closedSlash = nil
        }
        if next != slash { slash = next }
    }

    /// Inserts a block: in place of the `/query` while the menu is open, else at the cursor.
    public func insert(_ command: SlashCommand) {
        guard let (text, selection) = state else { return }
        if command.isAction {
            // The `/query` goes, and the host does the rest.
            if let open = slash { view?.make(TextEdit(range: open.range, text: "", selection: NSRange(location: open.range.location, length: 0))) }
            slash = nil
            onSlashAction?(command)
            return
        }
        let edit = slash.map { command.edit(replacing: $0.range) } ?? command.edit(in: text, selection: selection)
        slash = nil
        view?.make(edit)
        focus()
    }

    /// Moves the pick in the open `/` menu.
    func moveSlash(by step: Int) {
        guard var open = slash, !open.matches.isEmpty else { return }
        open.index = (open.index + step + open.matches.count) % open.matches.count
        slash = open
    }

    /// Picks the slash menu's chosen block. - Returns: false without a menu.
    func takeSlash() -> Bool {
        guard let open = slash, open.matches.indices.contains(open.index) else { return false }
        insert(open.matches[open.index])
        return true
    }

    public func closeSlash() {
        closedSlash = slash?.range.location
        slash = nil
    }

    /// A range of the text on screen, in the editor's space with its origin at the top left.
    private func rect(for range: NSRange) -> CGRect? {
        guard let view else { return nil }
        #if os(macOS)
            guard let window = view.window, let scroll = view.enclosingScrollView else { return nil }
            let first = view.firstRect(forCharacterRange: NSRange(location: range.location, length: min(range.length, 1)), actualRange: nil)
            let last = view.firstRect(
                forCharacterRange: NSRange(location: max(NSMaxRange(range) - 1, range.location), length: min(range.length, 1)),
                actualRange: nil)
            var r = scroll.convert(window.convertFromScreen(first.union(last)), from: nil)
            if !scroll.isFlipped { r.origin.y = scroll.bounds.height - r.maxY }
            guard r.maxY > 0, r.minY < scroll.bounds.height else { return nil }
            return r
        #else
            guard let start = view.position(from: view.beginningOfDocument, offset: range.location),
                let end = view.position(from: start, offset: max(range.length, 1)),
                let whole = view.textRange(from: start, to: end)
            else { return nil }
            let rects = view.selectionRects(for: whole).map(\.rect).filter { !$0.isEmpty && $0.width > 0 }
            guard let union = rects.dropFirst().reduce(rects.first, { $0?.union($1) }) ?? Optional(view.caretRect(for: start))
            else { return nil }
            let r = union.offsetBy(dx: -view.contentOffset.x, dy: -view.contentOffset.y)
            guard r.maxY > 0, r.minY < view.bounds.height else { return nil }
            return r
        #endif
    }

    var state: (String, NSRange)? {
        #if os(macOS)
            return view.map { ($0.string, $0.selectedRange()) }
        #else
            // Words that are still being composed are left alone.
            guard let view, view.markedTextRange == nil else { return nil }
            return (view.text, view.selectedRange)
        #endif
    }

    #if os(macOS)
        func attach(_ view: MarkdownNSTextView) {
            self.view = view
            attached()
        }
    #else
        func attach(_ view: MarkdownUITextView) {
            self.view = view
            attached()
        }
    #endif

    private func attached() {
        guard wantsFocus || wantsLine != nil || wantsFind else { return }
        let (line, focuses) = (wantsLine, wantsFocus)
        #if os(iOS)
            let finds = wantsFind
        #endif
        (wantsFocus, wantsLine, wantsFind) = (false, nil, false)
        // The view is in its window only after this update.
        DispatchQueue.main.async {
            if let line { self.reveal(line: line) } else if focuses { self.focus() }
            #if os(iOS)
                if finds { self.findByKeyboard() }
            #endif
        }
    }
}
