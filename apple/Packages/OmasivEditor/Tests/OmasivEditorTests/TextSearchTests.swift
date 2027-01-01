import Foundation
import Testing

@testable import OmasivEditor

@Suite("What a search finds")
struct TextSearchTests {
    private func found(_ query: String, in text: String, _ options: TextSearch.Options = []) throws -> [String] {
        try TextSearch.matches(of: query, in: text, options: options).map { (text as NSString).substring(with: $0) }
    }

    @Test func wordsAreFoundInAnyCaseAndWithAccentsUnlessAsked() throws {
        let text = "Cafe café CAFÉ"
        #expect(try found("cafe", in: text) == ["Cafe", "café", "CAFÉ"])
        #expect(try found("cafe", in: text, .matchAccents) == ["Cafe"])
        #expect(try found("café", in: text, [.matchAccents, .matchCase]) == ["café"])
        #expect(try found("", in: text).isEmpty)
        #expect(try found("aa", in: "aaaa").count == 2)
    }

    @Test func wholeWordsAreNotPartsOfLongerOnes() throws {
        let text = "craft, crafts. 👋craft handcraft craft"
        #expect(try found("craft", in: text).count == 5)
        #expect(try TextSearch.matches(of: "craft", in: text, options: .wholeWords).map(\.location) == [0, 17, 33])
        #expect(try found("##", in: "###one ##two", .wholeWords).count == 2, "signs have no words to go on")
    }

    @Test func anExpressionIsFoundByLine() throws {
        #expect(try found("^#+ .*$", in: "# One\ntext\n## Two", .expression) == ["# One", "## Two"])
        #expect(try found("x*", in: "abc", .expression).isEmpty, "nothing is not a match")
        #expect(throws: TextSearch.Problem.notAnExpression) { try found("[a", in: "a", .expression) }
    }

    /// Without a limit this takes longer than anyone would wait.
    @Test(.timeLimit(.minutes(1))) func anExpressionThatTakesTooLongIsGivenUp() {
        let start = ContinuousClock.now
        #expect(throws: TextSearch.Problem.tooSlow) {
            try found("(a+)+$", in: String(repeating: "a", count: 60) + "b", .expression)
        }
        #expect(ContinuousClock.now - start < .seconds(5))
    }
}
