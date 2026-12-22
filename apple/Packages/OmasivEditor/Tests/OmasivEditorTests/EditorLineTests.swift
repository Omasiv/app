import Foundation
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
