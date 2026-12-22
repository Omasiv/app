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
    /// The cursor is in the text. Only the iPhone and the iPad tell.
    public internal(set) var isFocused = false

    #if os(macOS)
        @ObservationIgnored private weak var view: MarkdownNSTextView?
    #else
        @ObservationIgnored private weak var view: MarkdownUITextView?
    #endif
    @ObservationIgnored private var wantsFocus = false

    /// Some text is selected.
    public private(set) var hasSelection = false
    /// The line the cursor is on, counted from 1; 0 before the text is read.
    public private(set) var cursorLine = 0
    /// Where the cursor or the selection is, in UTF-16. Nil without a text, and while a word is being composed.
    public var selection: NSRange? { state?.1 }

    /// Takes a picture that is pasted or dropped into the text. Without it, the text view does what it does by itself.
    @ObservationIgnored public var onPicture: (@MainActor (Data) -> Void)?

    public init() {}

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
    /// the end.
    public func reveal(line: Int) {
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
            let accent = NSColor.controlAccentColor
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
    }

    private var state: (String, NSRange)? {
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
        guard wantsFocus else { return }
        wantsFocus = false
        // The view is in its window only after this update.
        DispatchQueue.main.async { self.focus() }
    }
}
