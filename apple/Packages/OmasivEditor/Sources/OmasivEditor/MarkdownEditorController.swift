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
