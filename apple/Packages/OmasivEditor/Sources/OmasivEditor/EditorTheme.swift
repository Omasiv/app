import SwiftUI

#if os(macOS)
    import AppKit

    public typealias EditorFont = NSFont
    typealias EditorColor = NSColor
#else
    import UIKit

    public typealias EditorFont = UIFont
    typealias EditorColor = UIColor
#endif

/// The fonts and colours of the editor, which are the app's.
public struct EditorTheme: Equatable {
    /// Two themes with the same name look the same. It has everything that the fonts and colours depend on.
    let name: AnyHashable
    let body: EditorFont
    /// From the largest. Deeper headings use the last one.
    let headings: [EditorFont]
    let code: EditorFont
    let lineSpacing: CGFloat
    /// The widest the text is. A title above the text uses it to line up with the text.
    public let column: CGFloat
    let text: Color
    let muted: Color
    let accent: Color
    let shade: Color
    let page: Color

    public init(
        name: AnyHashable, body: EditorFont, headings: [EditorFont], code: EditorFont, lineSpacing: CGFloat,
        column: CGFloat, text: Color, muted: Color, accent: Color, shade: Color, page: Color
    ) {
        self.name = name
        self.body = body
        self.headings = headings
        self.code = code
        self.lineSpacing = lineSpacing
        self.column = column
        self.text = text
        self.muted = muted
        self.accent = accent
        self.shade = shade
        self.page = page
    }

    public static func == (a: EditorTheme, b: EditorTheme) -> Bool { a.name == b.name }

    var base: [NSAttributedString.Key: Any] {
        let paragraph = NSMutableParagraphStyle()
        paragraph.lineSpacing = lineSpacing
        return [.font: body, .foregroundColor: EditorColor(text), .paragraphStyle: paragraph]
    }

    /// Gives Markdown a light styling. The signs stay in view, and the text is never changed.
    func apply(to storage: NSMutableAttributedString, range: NSRange, fences: [NSRange]) {
        guard range.length > 0 else { return }
        storage.beginEditing()
        storage.setAttributes(base, range: range)
        let spans = MarkdownSyntax.spans(in: storage.string, range: range, fences: fences)
        for span in spans where span.kind != .sign { add(span, to: storage) }
        // Last, so that the signs are faint in every other style.
        for span in spans where span.kind == .sign {
            storage.addAttribute(.foregroundColor, value: EditorColor(muted), range: span.range)
        }
        storage.endEditing()
    }

    private func add(_ span: MarkdownSyntax.Span, to storage: NSMutableAttributedString) {
        switch span.kind {
        case .sign: break
        case .heading(let level):
            let font = headings.isEmpty ? body : headings[min(level, headings.count) - 1]
            storage.addAttribute(.font, value: font.adding(bold: true), range: span.range)
        case .bold: change(storage, span.range) { $0.adding(bold: true) }
        case .italic: change(storage, span.range) { $0.adding(italic: true) }
        case .strikethrough:
            storage.addAttribute(.strikethroughStyle, value: NSUnderlineStyle.single.rawValue, range: span.range)
        case .code, .codeBlock:
            storage.addAttributes([.font: code, .backgroundColor: EditorColor(shade)], range: span.range)
        case .quote: storage.addAttribute(.foregroundColor, value: EditorColor(muted), range: span.range)
        case .link: storage.addAttribute(.foregroundColor, value: EditorColor(accent), range: span.range)
        }
    }

    /// Keeps the size and the traits that are there, as of bold in a heading.
    private func change(
        _ storage: NSMutableAttributedString, _ range: NSRange, _ new: (EditorFont) -> EditorFont
    ) {
        storage.enumerateAttribute(.font, in: range) { value, part, _ in
            if let font = value as? EditorFont { storage.addAttribute(.font, value: new(font), range: part) }
        }
    }
}

extension EditorFont {
    /// The same font with more traits. A font without them stays as it is.
    public func adding(bold: Bool = false, italic: Bool = false) -> EditorFont {
        var traits = fontDescriptor.symbolicTraits
        #if os(macOS)
            if bold { traits.insert(.bold) }
            if italic { traits.insert(.italic) }
            return NSFont(descriptor: fontDescriptor.withSymbolicTraits(traits), size: pointSize) ?? self
        #else
            if bold { traits.insert(.traitBold) }
            if italic { traits.insert(.traitItalic) }
            guard let descriptor = fontDescriptor.withSymbolicTraits(traits) else { return self }
            return UIFont(descriptor: descriptor, size: pointSize)
        #endif
    }
}
