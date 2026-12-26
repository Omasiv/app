import Foundation
import Testing

@testable import OmasivEditor

@Suite("Markdown in the text")
struct MarkdownSyntaxTests {
    private func styled(_ text: String) -> [String] {
        let all = NSRange(location: 0, length: (text as NSString).length)
        return MarkdownSyntax.spans(in: text, range: all, fences: MarkdownSyntax.fences(in: text))
            .filter { $0.kind != .sign }
            .map { "\($0.kind) \((text as NSString).substring(with: $0.range))" }
    }

    @Test func markdownIsFoundInTheText() {
        #expect(styled("## Two 😀\ntext") == ["heading(2) ## Two 😀"])
        #expect(
            styled("a **b** and *c* and _d_ ~~e~~") == [
                "bold **b**", "italic *c*", "italic _d_", "strikethrough ~~e~~",
            ])
        #expect(styled("[**x**](https://a_b_c.d)") == ["link **x**", "bold **x**"])
        #expect(styled("`**no**` snake_case_name 2 * 3 * 4") == ["code `**no**`"])
        #expect(styled("#tag\n- item").isEmpty)
        #expect(styled("> said") == ["quote > said"])
    }

    @Test func nothingIsStyledInABlockOfCode() {
        #expect(styled("```\n# no\n```\n# yes") == ["codeBlock ```\n# no\n```", "heading(1) # yes"])
        #expect(styled("a\n```\n**open**") == ["codeBlock ```\n**open**"])
    }

    @Test func boldAndItalicAtOnce() {
        #expect(styled("a ***b*** c") == ["bold ***b***", "italic *b*"])
    }

    @Test func theColumnIsCentred() {
        #expect(MarkdownTextView.margin(for: 390, column: 720) == 20)
        // Where the title starts: a column with a margin of 20 at each side, centred.
        #expect(MarkdownTextView.margin(for: 750, column: 720) == 20)
        #expect(MarkdownTextView.margin(for: 1000, column: 720) == 140)
    }
}
