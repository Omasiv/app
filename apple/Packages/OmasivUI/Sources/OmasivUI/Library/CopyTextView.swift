import SwiftUI

#if os(macOS)
    import AppKit
#else
    import UIKit
#endif

/// What the user can do with the text of a copy.
struct CopyActions {
    /// Nil in text that is not a saved copy.
    var highlight: ((String) -> Void)?
    var quote: ((String) -> Void)?
    /// A press on a highlight, by its position in the item's list.
    var openHighlight: ((Int) -> Void)?
    var openLink: (URL) -> Void

    @MainActor
    func open(_ url: URL) {
        if let number = CopyStyle.highlight(of: url) { openHighlight?(number) } else { openLink(url) }
    }
}

/// Text of a copy in the system's own text view, which is what tells the app which words are selected (ADR 0133).
struct CopyTextView {
    let text: CopyText
    let marks: [CopyMark]
    let reading: ReadingStyle
    let actions: CopyActions

    /// What the drawn text depends on. The text is set again only when this changes, so a selection is not lost.
    struct Look: Equatable {
        let text: CopyText
        let marks: [CopyMark]
        let size: DynamicTypeSize
        let scheme: ColorScheme
        let palette: PaletteName
        let reading: ReadingStyle
    }

    @MainActor
    final class Coordinator: NSObject {
        var view: CopyTextView
        var look: Look?
        let layout = CopyLayout()

        init(_ view: CopyTextView) { self.view = view }

        /// The text to set, or nil when nothing changed.
        func update(_ view: CopyTextView, _ environment: EnvironmentValues) -> NSAttributedString? {
            self.view = view
            let look = Look(
                text: view.text, marks: view.marks, size: environment.dynamicTypeSize, scheme: environment.colorScheme,
                palette: Appearance.shared.palette, reading: view.reading)
            guard look != self.look else { return nil }
            self.look = look
            return CopyStyle.attributed(view.text, marks: view.marks, reading: view.reading)
        }
    }

    @MainActor
    func makeCoordinator() -> Coordinator { Coordinator(self) }

    /// SwiftUI asks with no width, or an endless one, while it measures.
    private static func width(_ proposal: ProposedViewSize) -> CGFloat? {
        guard let width = proposal.width, width.isFinite, width > 0 else { return nil }
        return width
    }
}

#if os(macOS)
    extension CopyTextView: NSViewRepresentable {
        func makeNSView(context: Context) -> CopyNSTextView {
            let view = CopyNSTextView(usingTextLayoutManager: true)
            view.isEditable = false
            view.isSelectable = true
            view.drawsBackground = false
            view.textContainerInset = .zero
            view.textContainer?.lineFragmentPadding = 0
            view.textContainer?.widthTracksTextView = false
            view.isVerticallyResizable = false
            view.isHorizontallyResizable = false
            // The text has its own colours for links. A highlight is a link with none.
            view.linkTextAttributes = [.cursor: NSCursor.pointingHand]
            view.textLayoutManager?.delegate = context.coordinator.layout
            view.delegate = context.coordinator
            view.coordinator = context.coordinator
            return view
        }

        func updateNSView(_ view: CopyNSTextView, context: Context) {
            if let text = context.coordinator.update(self, context.environment) {
                view.textStorage?.setAttributedString(text)
            }
        }

        func sizeThatFits(_ proposal: ProposedViewSize, nsView: CopyNSTextView, context: Context) -> CGSize? {
            guard let width = Self.width(proposal) else { return nil }
            return CGSize(width: width, height: nsView.height(for: width))
        }
    }

    extension CopyTextView.Coordinator: NSTextViewDelegate {
        func textView(_ textView: NSTextView, clickedOnLink link: Any, at charIndex: Int) -> Bool {
            if let url = link as? URL { view.actions.open(url) }
            return true
        }
    }

    final class CopyNSTextView: NSTextView {
        weak var coordinator: CopyTextView.Coordinator?

        func height(for width: CGFloat) -> CGFloat {
            guard let layout = textLayoutManager, let container = textContainer else { return 0 }
            if container.size.width != width { container.size = CGSize(width: width, height: 0) }
            layout.ensureLayout(for: layout.documentRange)
            return ceil(layout.usageBoundsForTextContainer.maxY)
        }

        private var passage: String { coordinator?.view.text.passage(selectedRange()) ?? "" }

        /// Plain text only, so that a highlight's own address does not travel with the words.
        override var writablePasteboardTypes: [NSPasteboard.PasteboardType] { [.string] }

        override func menu(for event: NSEvent) -> NSMenu? {
            let menu = super.menu(for: event)
            guard !passage.isEmpty, coordinator?.view.actions.highlight != nil else { return menu }
            let mine = [
                NSMenuItem(title: "Highlight", action: #selector(highlightSelection), keyEquivalent: "e"),
                NSMenuItem(title: "Copy as Quote", action: #selector(quoteSelection), keyEquivalent: ""),
                .separator(),
            ]
            for (index, item) in mine.enumerated() {
                if !item.isSeparatorItem { item.target = self }
                menu?.insertItem(item, at: index)
            }
            return menu
        }

        override func performKeyEquivalent(with event: NSEvent) -> Bool {
            let keys = event.modifierFlags.intersection([.command, .shift, .option, .control])
            if keys == .command, event.charactersIgnoringModifiers == "e", window?.firstResponder === self,
                !passage.isEmpty, coordinator?.view.actions.highlight != nil
            {
                highlightSelection()
                return true
            }
            return super.performKeyEquivalent(with: event)
        }

        @objc private func highlightSelection() { coordinator?.view.actions.highlight?(passage) }
        @objc private func quoteSelection() { coordinator?.view.actions.quote?(passage) }
    }
#else
    extension CopyTextView: UIViewRepresentable {
        func makeUIView(context: Context) -> UITextView {
            let view = UITextView(usingTextLayoutManager: true)
            view.isEditable = false
            view.isScrollEnabled = false
            view.backgroundColor = .clear
            view.textContainerInset = .zero
            view.textContainer.lineFragmentPadding = 0
            // The text has its own colours for links. A highlight is a link with none.
            view.linkTextAttributes = [:]
            view.textLayoutManager?.delegate = context.coordinator.layout
            view.delegate = context.coordinator
            view.setContentCompressionResistancePriority(.defaultLow, for: .horizontal)
            return view
        }

        func updateUIView(_ view: UITextView, context: Context) {
            if let text = context.coordinator.update(self, context.environment) { view.attributedText = text }
        }

        func sizeThatFits(_ proposal: ProposedViewSize, uiView: UITextView, context: Context) -> CGSize? {
            guard let width = Self.width(proposal) else { return nil }
            let size = uiView.sizeThatFits(CGSize(width: width, height: .greatestFiniteMagnitude))
            return CGSize(width: width, height: ceil(size.height))
        }
    }

    extension CopyTextView.Coordinator: UITextViewDelegate {
        func textView(
            _ textView: UITextView, editMenuForTextIn range: NSRange, suggestedActions: [UIMenuElement]
        ) -> UIMenu? {
            let passage = view.text.passage(range)
            guard !passage.isEmpty, view.actions.highlight != nil else { return nil }
            let mine = [
                UIAction(title: "Highlight", image: UIImage(systemName: "highlighter")) { [weak self] _ in
                    self?.view.actions.highlight?(passage)
                },
                UIAction(title: "Copy as Quote", image: UIImage(systemName: "text.quote")) { [weak self] _ in
                    self?.view.actions.quote?(passage)
                },
            ]
            return UIMenu(children: mine + suggestedActions)
        }

        func textView(
            _ textView: UITextView, primaryActionFor textItem: UITextItem, defaultAction: UIAction
        ) -> UIAction? {
            guard case .link(let url) = textItem.content else { return defaultAction }
            return UIAction { [weak self] _ in self?.view.actions.open(url) }
        }

        func textView(
            _ textView: UITextView, menuConfigurationFor textItem: UITextItem, defaultMenu: UIMenu
        ) -> UITextItem.MenuConfiguration? {
            // A highlight's own address means nothing to the user.
            if case .link(let url) = textItem.content, CopyStyle.highlight(of: url) != nil { return nil }
            return UITextItem.MenuConfiguration(menu: defaultMenu)
        }
    }
#endif
