import Foundation
#if os(macOS)
    import AppKit
#else
    import UIKit
#endif
import Testing

@testable import OmasivEditor

@Suite("Lines in the text")
@MainActor
struct EditorLineTests {
    @Test func linesAndOffsetsRoundTrip() {
        let text = "# One\n\nTwo é\n## Three"
        #expect(MarkdownEditorController.offset(ofLine: 1, in: text) == 0)
        #expect(MarkdownEditorController.offset(ofLine: 3, in: text) == 7)
        #expect(MarkdownEditorController.offset(ofLine: 4, in: text) == 13)
        #expect(MarkdownEditorController.offset(ofLine: 9, in: text) == (text as NSString).length)
        #expect(MarkdownEditorController.line(at: 0, in: text) == 1)
        #expect(MarkdownEditorController.line(at: 8, in: text) == 3)
        #expect(MarkdownEditorController.line(at: 13, in: text) == 4)
    }
}

@Suite("A revealed line's flash")
@MainActor
struct EditorFlashLineTests {
    @Test func theFlashCoversTheLineWithoutItsBreak() {
        let text = "one\ntwo three\r\nfour"
        #expect(MarkdownEditorController.lineRange(at: 4, in: text) == NSRange(location: 4, length: 9))
        #expect(MarkdownEditorController.lineRange(at: 15, in: text) == NSRange(location: 15, length: 4))
        #expect(MarkdownEditorController.lineRange(at: 0, in: "") == NSRange(location: 0, length: 0))
    }
}

@Suite("Focus mode's paragraph")
@MainActor
struct FocusParagraphTests {
    @Test func theParagraphIsTheRunOfNonBlankLines() {
        let text = "One\n\nTwo a\nTwo b\n\nThree"
        #expect(MarkdownEditorController.paragraph(at: 7, in: text) == NSRange(location: 5, length: 12))
        #expect(MarkdownEditorController.paragraph(at: 0, in: text) == NSRange(location: 0, length: 4))
        #expect(MarkdownEditorController.paragraph(at: 4, in: text) == NSRange(location: 4, length: 1))
        #expect(MarkdownEditorController.paragraph(at: 23, in: text) == NSRange(location: 18, length: 5))
        #expect(MarkdownEditorController.paragraph(at: 0, in: "") == NSRange(location: 0, length: 0))
    }
}

@Suite("Focus mode's dimming")
@MainActor
struct FocusDimTests {
    @Test func onlyTheColoursOutsideTheParagraphFade() {
        #if os(macOS)
            typealias C = NSColor
        #else
            typealias C = UIColor
        #endif
        let storage = NSTextStorage(string: "aa\n\nbb\n\ncc", attributes: [.foregroundColor: C.red])
        MarkdownEditorController.dim(storage, outside: NSRange(location: 4, length: 3), colour: .gray)
        let alpha = { (at: Int) in (storage.attribute(.foregroundColor, at: at, effectiveRange: nil) as? C)?.cgColor.alpha ?? 0 }
        #expect(abs(alpha(0) - 0.32) < 0.01 && abs(alpha(9) - 0.32) < 0.01)
        #expect(alpha(4) == 1)
        #expect(storage.string == "aa\n\nbb\n\ncc")
    }
}
