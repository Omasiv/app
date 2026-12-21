import SwiftUI
import UniformTypeIdentifiers

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// Remembers what part of the text an edit touched.
final class EditedText: NSObject, NSTextStorageDelegate {
    private var range: NSRange?

    private func add(_ new: NSRange) { range = range?.union(new) ?? new }

    func take() -> NSRange? {
        defer { range = nil }
        return range
    }

    #if os(macOS)
        func textStorage(
            _ textStorage: NSTextStorage, didProcessEditing editedMask: NSTextStorageEditActions,
            range editedRange: NSRange, changeInLength delta: Int
        ) {
            if editedMask.contains(.editedCharacters) { add(editedRange) }
        }
    #else
        func textStorage(
            _ textStorage: NSTextStorage, didProcessEditing editedMask: NSTextStorage.EditActions,
            range editedRange: NSRange, changeInLength delta: Int
        ) {
            if editedMask.contains(.editedCharacters) { add(editedRange) }
        }
    #endif
}

/// The system's own text view, which scrolls by itself.
struct MarkdownTextView {
    @Binding var text: String
    let theme: EditorTheme
    let controller: MarkdownEditorController
    var actions: [EditorAction] = []

    private struct Look: Equatable {
        let theme: EditorTheme
        let size: DynamicTypeSize
        let scheme: ColorScheme
    }

    @MainActor
    final class Coordinator: NSObject {
        var view: MarkdownTextView
        let edited = EditedText()
        private var look: Look?
        private var fenceCount = 0

        init(_ view: MarkdownTextView) { self.view = view }

        var theme: EditorTheme { view.theme }

        /// Whether the whole text needs its style again.
        func update(_ view: MarkdownTextView, _ environment: EnvironmentValues) -> Bool {
            self.view = view
            let look = Look(
                theme: view.theme, size: environment.dynamicTypeSize, scheme: environment.colorScheme)
            defer { self.look = look }
            return look != self.look
        }

        func styleAll(_ storage: NSTextStorage) {
            _ = edited.take()
            let fences = MarkdownSyntax.fences(in: storage.string)
            fenceCount = fences.count
            theme.apply(to: storage, range: NSRange(location: 0, length: storage.length), fences: fences)
        }

        /// Styles the lines that were edited. A fence changes every line after it, so then it is the whole text.
        func styleEdited(_ storage: NSTextStorage) {
            guard let range = edited.take() else { return }
            let text = storage.string as NSString
            let start = min(range.location, text.length)
            let lines = text.lineRange(
                for: NSRange(location: start, length: min(NSMaxRange(range), text.length) - start))
            let fences = MarkdownSyntax.fences(in: storage.string)
            if fences.count != fenceCount || fences.contains(where: { $0.intersection(lines) != nil }) {
                styleAll(storage)
            } else {
                theme.apply(to: storage, range: lines, fences: fences)
            }
        }
    }

    @MainActor
    func makeCoordinator() -> Coordinator { Coordinator(self) }

    /// The space at each side of a column that is no wider than the user's line width.
    static func margin(for width: CGFloat, column: CGFloat) -> CGFloat {
        max(0, ((width - column) / 2).rounded(.down)) + MarkdownEditor.sideMargin
    }
}

#if os(macOS)
    extension MarkdownTextView: NSViewRepresentable {
        func makeNSView(context: Context) -> NSScrollView {
            let view = MarkdownNSTextView(usingTextLayoutManager: true)
            view.isRichText = false
            view.allowsUndo = true
            view.drawsBackground = false
            view.isVerticallyResizable = true
            view.isHorizontallyResizable = false
            view.autoresizingMask = [.width]
            view.maxSize = CGSize(width: CGFloat.greatestFiniteMagnitude, height: .greatestFiniteMagnitude)
            view.textContainer?.widthTracksTextView = true
            view.textContainer?.lineFragmentPadding = 0
            // These would change Markdown's signs.
            view.isAutomaticQuoteSubstitutionEnabled = false
            view.isAutomaticDashSubstitutionEnabled = false
            view.isAutomaticTextReplacementEnabled = false
            view.setAccessibilityLabel("Text")
            view.delegate = context.coordinator
            view.controller = controller
            view.textStorage?.delegate = context.coordinator.edited
            let scroll = NSScrollView()
            scroll.drawsBackground = false
            scroll.hasVerticalScroller = true
            scroll.autohidesScrollers = true
            scroll.documentView = view
            return scroll
        }

        func updateNSView(_ scroll: NSScrollView, context: Context) {
            guard let view = scroll.documentView as? MarkdownNSTextView, let storage = view.textStorage else { return }
            let coordinator = context.coordinator
            let isNewLook = coordinator.update(self, context.environment)
            view.column = theme.column
            let isNewText = view.string != text
            if isNewText {
                let place = min(view.selectedRange().location, (text as NSString).length)
                view.string = text
                view.setSelectedRange(NSRange(location: place, length: 0))
                // The steps back belong to the text that was replaced.
                view.undoManager?.removeAllActions()
            }
            if isNewLook || isNewText {
                view.typingAttributes = theme.base
                view.insertionPointColor = EditorColor(theme.accent)
                coordinator.styleAll(storage)
            }
            controller.attach(view)
        }
    }

    extension MarkdownTextView.Coordinator: NSTextViewDelegate {
        func textDidChange(_ notification: Notification) {
            guard let view = notification.object as? NSTextView, let storage = view.textStorage else { return }
            // Words that are still being composed are left alone.
            if !view.hasMarkedText() {
                styleEdited(storage)
                view.typingAttributes = theme.base
            }
            self.view.text = view.string
        }

        func textViewDidChangeSelection(_ notification: Notification) { view.controller.readSelection() }

        func textView(_ textView: NSTextView, menu: NSMenu, for event: NSEvent, at charIndex: Int) -> NSMenu? {
            guard textView.selectedRange().length > 0, !view.actions.filter(\.needsSelection).isEmpty else { return menu }
            menu.insertItem(.separator(), at: 0)
            for (index, action) in view.actions.filter(\.needsSelection).enumerated() {
                let item = NSMenuItem(title: action.title, action: #selector(runAction), keyEquivalent: "")
                item.target = self
                item.representedObject = action.title
                item.image = NSImage(systemSymbolName: action.symbol, accessibilityDescription: nil)
                menu.insertItem(item, at: index)
            }
            return menu
        }

        @objc private func runAction(_ item: NSMenuItem) {
            view.actions.filter(\.needsSelection).first { $0.title == item.representedObject as? String }?.run()
        }

        func textView(_ textView: NSTextView, doCommandBy commandSelector: Selector) -> Bool {
            guard commandSelector == #selector(NSResponder.insertNewline(_:)), !textView.hasMarkedText() else {
                return false
            }
            return view.controller.newLine()
        }
    }

    final class MarkdownNSTextView: NSTextView {
        weak var controller: MarkdownEditorController?

        // With TextKit 2 the system does not report a change that an undo makes. Without this the app would keep, and save, the
        // text that was undone.
        override func viewDidMoveToWindow() {
            super.viewDidMoveToWindow()
            for name in [Notification.Name.NSUndoManagerDidUndoChange, .NSUndoManagerDidRedoChange] {
                NotificationCenter.default.removeObserver(self, name: name, object: nil)
                if window != nil {
                    NotificationCenter.default.addObserver(
                        self, selector: #selector(reportUndo), name: name, object: nil)
                }
            }
        }

        @objc private func reportUndo(_ notification: Notification) {
            guard let manager = notification.object as? UndoManager, manager === undoManager else { return }
            delegate?.textDidChange?(Notification(name: NSText.didChangeNotification, object: self))
        }

        /// Makes an edit that is one step to undo.
        func make(_ edit: TextEdit) {
            guard isEditable, shouldChangeText(in: edit.range, replacementString: edit.text) else { return }
            breakUndoCoalescing()
            textStorage?.replaceCharacters(in: edit.range, with: edit.text)
            didChangeText()
            breakUndoCoalescing()
            setSelectedRange(edit.selection)
            scrollRangeToVisible(edit.selection)
        }

        /// Here and not on the buttons, so that the keys work only while the cursor is in the text.
        override func performKeyEquivalent(with event: NSEvent) -> Bool {
            let keys = event.modifierFlags.intersection([.command, .shift, .option, .control])
            if keys == .command, window?.firstResponder === self, let controller,
                let command = MarkdownCommand.withKeys.first(where: { $0.key == event.charactersIgnoringModifiers })
            {
                controller.run(command)
                return true
            }
            return super.performKeyEquivalent(with: event)
        }

        // Pictures are readable, so that they can be pasted and dropped. A drop puts the cursor where it lands first.
        override var readablePasteboardTypes: [NSPasteboard.PasteboardType] {
            super.readablePasteboardTypes + [.png, .tiff]
        }

        override func readSelection(from pboard: NSPasteboard, type: NSPasteboard.PasteboardType) -> Bool {
            guard let onPicture = controller?.onPicture, isEditable else {
                return super.readSelection(from: pboard, type: type)
            }
            let pictures = Self.pictures(in: pboard)
            guard !pictures.isEmpty else { return super.readSelection(from: pboard, type: type) }
            pictures.forEach(onPicture)
            return true
        }

        /// Files that are all pictures, or a picture with no text beside it. Anything else is left to the text view.
        static func pictures(in pboard: NSPasteboard) -> [Data] {
            let files =
                pboard.readObjects(forClasses: [NSURL.self], options: [.urlReadingFileURLsOnly: true]) as? [URL] ?? []
            if !files.isEmpty {
                let isPicture = { (url: URL) in
                    (try? url.resourceValues(forKeys: [.contentTypeKey]).contentType)??.conforms(to: .image) == true
                }
                guard files.allSatisfy(isPicture) else { return [] }
                return files.compactMap { try? Data(contentsOf: $0) }
            }
            guard pboard.string(forType: .string) == nil,
                let data = pboard.data(forType: .png) ?? pboard.data(forType: .tiff)
            else { return [] }
            return [data]
        }

        var column: CGFloat = 0 { didSet { if column != oldValue { fit() } } }

        override func setFrameSize(_ newSize: NSSize) {
            super.setFrameSize(newSize)
            fit()
        }

        private func fit() {
            let inset = CGSize(width: MarkdownTextView.margin(for: frame.width, column: column), height: 8)
            if textContainerInset != inset { textContainerInset = inset }
        }
    }
#else
    extension MarkdownTextView: UIViewRepresentable {
        func makeUIView(context: Context) -> MarkdownUITextView {
            let view = MarkdownUITextView(usingTextLayoutManager: true)
            view.backgroundColor = .clear
            view.textContainer.lineFragmentPadding = 0
            view.alwaysBounceVertical = true
            view.keyboardDismissMode = .interactive
            // These would change Markdown's signs.
            view.smartQuotesType = .no
            view.smartDashesType = .no
            view.accessibilityLabel = "Text"
            view.delegate = context.coordinator
            view.pasteDelegate = context.coordinator
            let paste = view.pasteConfiguration ?? UIPasteConfiguration()
            paste.addAcceptableTypeIdentifiers([UTType.image.identifier])
            view.pasteConfiguration = paste
            view.controller = controller
            view.textStorage.delegate = context.coordinator.edited
            return view
        }

        func updateUIView(_ view: MarkdownUITextView, context: Context) {
            let coordinator = context.coordinator
            let isNewLook = coordinator.update(self, context.environment)
            view.column = theme.column
            let isNewText = view.text != text
            if isNewText {
                let place = min(view.selectedRange.location, (text as NSString).length)
                view.text = text
                view.selectedRange = NSRange(location: place, length: 0)
            }
            if isNewLook || isNewText {
                view.typingAttributes = theme.base
                view.tintColor = EditorColor(theme.accent)
                coordinator.styleAll(view.textStorage)
            }
            controller.attach(view)
        }
    }

    extension MarkdownTextView.Coordinator: UITextViewDelegate {
        func textViewDidChange(_ textView: UITextView) {
            // Words that are still being composed are left alone.
            if textView.markedTextRange == nil {
                styleEdited(textView.textStorage)
                textView.typingAttributes = theme.base
            }
            view.text = textView.text
        }

        func textViewDidChangeSelection(_ textView: UITextView) { view.controller.readSelection() }

        func textView(
            _ textView: UITextView, editMenuForTextIn range: NSRange, suggestedActions: [UIMenuElement]
        ) -> UIMenu? {
            guard range.length > 0, !view.actions.filter(\.needsSelection).isEmpty else { return nil }
            // First, because a phone shows only the start of the menu. With no symbol, so that the name shows.
            let mine = view.actions.filter(\.needsSelection).map { action in UIAction(title: action.title) { _ in action.run() } }
            return UIMenu(children: mine + suggestedActions)
        }
        func textViewDidBeginEditing(_ textView: UITextView) { view.controller.isFocused = true }
        func textViewDidEndEditing(_ textView: UITextView) { view.controller.isFocused = false }

        func textView(
            _ textView: UITextView, shouldChangeTextIn range: NSRange, replacementText text: String
        ) -> Bool {
            guard text == "\n", range == textView.selectedRange, textView.markedTextRange == nil else { return true }
            return !view.controller.newLine()
        }
    }

    /// A pasted or dropped picture goes to the controller. One that comes with text is pasted as text.
    extension MarkdownTextView.Coordinator: UITextPasteDelegate {
        func textPasteConfigurationSupporting(
            _ textPasteConfigurationSupporting: any UITextPasteConfigurationSupporting, transform item: UITextPasteItem
        ) {
            let provider = item.itemProvider
            let controller = view.controller
            guard controller.onPicture != nil,
                !provider.hasItemConformingToTypeIdentifier(UTType.plainText.identifier),
                let type = provider.registeredTypeIdentifiers.first(where: { UTType($0)?.conforms(to: .image) == true })
            else {
                item.setDefaultResult()
                return
            }
            item.setNoResult()
            _ = provider.loadDataRepresentation(forTypeIdentifier: type) { data, _ in
                guard let data else { return }
                Task { @MainActor in controller.onPicture?(data) }
            }
        }
    }

    final class MarkdownUITextView: UITextView {
        weak var controller: MarkdownEditorController?

        // As on the Mac, where the system does not report an undo. A second report of the same text changes nothing.
        override func didMoveToWindow() {
            super.didMoveToWindow()
            for name in [Notification.Name.NSUndoManagerDidUndoChange, .NSUndoManagerDidRedoChange] {
                NotificationCenter.default.removeObserver(self, name: name, object: nil)
                if window != nil {
                    NotificationCenter.default.addObserver(
                        self, selector: #selector(reportUndo), name: name, object: nil)
                }
            }
        }

        @objc private func reportUndo(_ notification: Notification) {
            guard let manager = notification.object as? UndoManager, manager === undoManager else { return }
            delegate?.textViewDidChange?(self)
        }

        /// Makes an edit that is one step to undo.
        func make(_ edit: TextEdit) {
            guard let start = position(from: beginningOfDocument, offset: edit.range.location),
                let end = position(from: start, offset: edit.range.length),
                let range = textRange(from: start, to: end)
            else { return }
            replace(range, withText: edit.text)
            // A change made by the app may not be reported.
            delegate?.textViewDidChange?(self)
            selectedRange = edit.selection
            scrollRangeToVisible(edit.selection)
        }

        override var keyCommands: [UIKeyCommand]? {
            let mine = MarkdownCommand.withKeys.compactMap { command -> UIKeyCommand? in
                guard let key = command.key else { return nil }
                let found = UIKeyCommand(
                    title: command.title, action: #selector(format), input: key, modifierFlags: .command)
                found.wantsPriorityOverSystemBehavior = true
                return found
            }
            return mine + (super.keyCommands ?? [])
        }

        @objc private func format(_ sender: UIKeyCommand) {
            if let command = MarkdownCommand.withKeys.first(where: { $0.key == sender.input }) {
                controller?.run(command)
            }
        }

        var column: CGFloat = 0 { didSet { if column != oldValue { setNeedsLayout() } } }

        override func layoutSubviews() {
            let side = MarkdownTextView.margin(for: bounds.width, column: column)
            let inset = UIEdgeInsets(top: 8, left: side, bottom: 24, right: side)
            if textContainerInset != inset { textContainerInset = inset }
            super.layoutSubviews()
        }
    }
#endif
