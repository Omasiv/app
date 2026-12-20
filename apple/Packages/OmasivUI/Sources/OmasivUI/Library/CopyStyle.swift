import SwiftUI

#if os(macOS)
    import AppKit

    typealias PlatformFont = NSFont
    typealias PlatformColor = NSColor
#else
    import UIKit

    typealias PlatformFont = UIFont
    typealias PlatformColor = UIColor
#endif

/// What is drawn behind a paragraph.
final class CopyBackdrop: NSObject, @unchecked Sendable {
    // Every value is set once, and platform colours can be read from any thread.
    enum Kind { case code, quote, rule }

    let kind: Kind
    let color: PlatformColor

    init(kind: Kind, color: PlatformColor) {
        self.kind = kind
        self.color = color
    }
}

extension NSAttributedString.Key {
    static let copyBackdrop = NSAttributedString.Key("omasiv.copyBackdrop")
}

/// Gives a copy's text its fonts, colours and indents.
enum CopyStyle {
    static let quoteIndent: CGFloat = 16
    static let listIndent: CGFloat = 24
    static let codePadding: CGFloat = 12

    /// The address of a highlight in the text. A page cannot make one, because only web and mail links are kept.
    static let highlightScheme = "omasiv-highlight"

    static func highlight(of url: URL) -> Int? {
        url.scheme == highlightScheme ? Int(url.absoluteString.dropFirst(highlightScheme.count + 1)) : nil
    }

    @MainActor
    static func attributed(
        _ text: CopyText, marks: [CopyMark], reading: ReadingStyle = ReadingStyle()
    ) -> NSAttributedString {
        let result = NSMutableAttributedString(
            string: text.string,
            attributes: [.font: reading.font(.body), .foregroundColor: PlatformColor(Palette.text)])
        for paragraph in text.paragraphs {
            // The line's end carries the paragraph's style too.
            let whole = NSRange(
                location: paragraph.range.location,
                length: min(paragraph.range.length + 1, result.length - paragraph.range.location))
            result.addAttributes(attributes(of: paragraph, reading), range: whole)
            #if os(iOS)
                if case .heading(let level) = paragraph.kind {
                    result.addAttribute(
                        .accessibilityTextHeadingLevel, value: NSNumber(value: min(level, 6)), range: whole)
                }
            #endif
        }
        for piece in text.pieces { apply(piece, to: result, reading) }
        for mark in marks {
            result.addAttribute(
                .backgroundColor, value: PlatformColor(Palette.accent.opacity(0.24)), range: mark.range)
            // A link in the highlight stays a link.
            result.enumerateAttribute(.link, in: mark.range) { link, range, _ in
                guard link == nil, let url = URL(string: "\(highlightScheme):\(mark.highlight)") else { return }
                result.addAttribute(.link, value: url, range: range)
            }
        }
        return result
    }

    @MainActor
    private static func attributes(of paragraph: CopyParagraph, _ reading: ReadingStyle) -> [NSAttributedString.Key:
        Any]
    {
        var found: [NSAttributedString.Key: Any] = [:]
        let style = NSMutableParagraphStyle()
        style.lineSpacing = reading.spacing.points
        style.paragraphSpacing = paragraph.listDepth > 0 ? 6 : 12
        let start = paragraph.isQuote ? quoteIndent : 0
        let indent = start + CGFloat(paragraph.listDepth) * listIndent
        style.headIndent = indent
        style.firstLineHeadIndent = paragraph.marker == nil ? indent : indent - listIndent
        style.tabStops = [NSTextTab(textAlignment: .natural, location: indent)]
        style.defaultTabInterval = listIndent
        if paragraph.isQuote {
            found[.copyBackdrop] = CopyBackdrop(kind: .quote, color: PlatformColor(Palette.accent))
        }
        switch paragraph.kind {
        case .body: break
        case .heading(let level):
            let heading = reading.font(level == 1 ? .title2 : level == 2 ? .title3 : .headline)
            found[.font] = adding(bold: true, italic: false, to: heading)
            style.paragraphSpacingBefore = 10
            style.paragraphSpacing = 8
        case .code:
            found[.font] = reading.font(.callout, mono: true)
            style.firstLineHeadIndent = indent + codePadding
            style.headIndent = indent + codePadding
            style.tailIndent = -codePadding
            style.paragraphSpacingBefore = codePadding
            style.paragraphSpacing = codePadding + 12
            found[.copyBackdrop] = CopyBackdrop(kind: .code, color: PlatformColor(Palette.sunk))
        case .rule:
            found[.copyBackdrop] = CopyBackdrop(kind: .rule, color: PlatformColor(Palette.line))
        }
        found[.paragraphStyle] = style
        return found
    }

    @MainActor
    private static func apply(_ piece: CopyText.Piece, to result: NSMutableAttributedString, _ reading: ReadingStyle) {
        if piece.isMarker {
            result.addAttribute(.foregroundColor, value: PlatformColor(Palette.muted), range: piece.range)
            return
        }
        if piece.style.contains(.code) {
            result.addAttributes(
                [.font: reading.font(.callout, mono: true), .backgroundColor: PlatformColor(Palette.sunk)],
                range: piece.range)
        }
        let isBold = piece.style.contains(.stronglyEmphasized)
        let isItalic = piece.style.contains(.emphasized)
        if isBold || isItalic, let old = result.attribute(.font, at: piece.range.location, effectiveRange: nil) {
            if let old = old as? PlatformFont {
                result.addAttribute(.font, value: adding(bold: isBold, italic: isItalic, to: old), range: piece.range)
            }
        }
        if piece.style.contains(.strikethrough) {
            result.addAttribute(.strikethroughStyle, value: NSUnderlineStyle.single.rawValue, range: piece.range)
        }
        if let link = piece.link {
            result.addAttributes(
                [
                    .link: link, .foregroundColor: PlatformColor(Palette.accent),
                    .underlineStyle: NSUnderlineStyle.single.rawValue,
                ], range: piece.range)
        }
    }

    private static func adding(bold: Bool, italic: Bool, to font: PlatformFont) -> PlatformFont {
        var traits = font.fontDescriptor.symbolicTraits
        #if os(macOS)
            if bold { traits.insert(.bold) }
            if italic { traits.insert(.italic) }
            return NSFont(descriptor: font.fontDescriptor.withSymbolicTraits(traits), size: font.pointSize) ?? font
        #else
            if bold { traits.insert(.traitBold) }
            if italic { traits.insert(.traitItalic) }
            guard let descriptor = font.fontDescriptor.withSymbolicTraits(traits) else { return font }
            return UIFont(descriptor: descriptor, size: font.pointSize)
        #endif
    }
}

/// Draws a paragraph with its backdrop: the shade of a block of code, the bar of a quote, or a rule.
final class CopyFragment: NSTextLayoutFragment {
    /// - Parameter width: the whole column.
    static func backdrop(_ kind: CopyBackdrop.Kind, lines: CGRect, frame: CGRect, width: CGFloat) -> CGRect {
        // The lines' places start at the paragraph's indent, and the backdrop starts at the column's edge.
        let left = -frame.minX
        switch kind {
        case .code:
            return CGRect(
                x: 0, y: lines.minY - CopyStyle.codePadding + 2, width: width, height: 0
            ).offsetBy(dx: left, dy: 0).union(
                CGRect(x: left, y: lines.minY, width: width, height: lines.height + CopyStyle.codePadding - 2))
        case .quote: return CGRect(x: left, y: lines.minY, width: 3, height: lines.height)
        case .rule: return CGRect(x: left, y: lines.midY, width: width, height: 1)
        }
    }

    private var backdrop: (value: CopyBackdrop, rect: CGRect)? {
        guard let text = (textElement as? NSTextParagraph)?.attributedString, text.length > 0,
            let value = text.attribute(.copyBackdrop, at: 0, effectiveRange: nil) as? CopyBackdrop,
            let first = textLineFragments.first?.typographicBounds
        else { return nil }
        let lines = textLineFragments.dropFirst().reduce(first) { $0.union($1.typographicBounds) }
        let width = textLayoutManager?.textContainer?.size.width ?? layoutFragmentFrame.width
        return (value, Self.backdrop(value.kind, lines: lines, frame: layoutFragmentFrame, width: width))
    }

    override var renderingSurfaceBounds: CGRect {
        guard let backdrop else { return super.renderingSurfaceBounds }
        return super.renderingSurfaceBounds.union(backdrop.rect)
    }

    override func draw(at point: CGPoint, in context: CGContext) {
        if let backdrop {
            context.saveGState()
            context.setFillColor(backdrop.value.color.cgColor)
            let rect = backdrop.rect.offsetBy(dx: point.x, dy: point.y)
            let radius: CGFloat = backdrop.value.kind == .code ? 8 : 0
            context.addPath(CGPath(roundedRect: rect, cornerWidth: radius, cornerHeight: radius, transform: nil))
            context.fillPath()
            context.restoreGState()
        }
        super.draw(at: point, in: context)
    }
}

/// Gives the text view its paragraphs.
final class CopyLayout: NSObject, NSTextLayoutManagerDelegate {
    func textLayoutManager(
        _ textLayoutManager: NSTextLayoutManager, textLayoutFragmentFor location: any NSTextLocation,
        in textElement: NSTextElement
    ) -> NSTextLayoutFragment {
        CopyFragment(textElement: textElement, range: textElement.elementRange)
    }
}
