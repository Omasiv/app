import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Tags of a collection")
struct TermsSheetTests {
    private let terms = [
        Term(value: "Go", paths: ["a", "b", "c"]), Term(value: "golang", paths: ["c", "d"]), Term(value: "swift", paths: ["a"]),
    ]

    @Test func aNewNameIsARename() {
        var change = TermChange([terms[1]])
        #expect(!change.isReady, "its own name changes nothing")
        #expect(change.suggestions(in: terms).isEmpty)
        change.name = " gopher "
        #expect(change.isReady && !change.isMerge(in: terms))
        #expect(change.summary(in: terms) == "2 posts will use “gopher” instead of “golang”, each in its own draft.")
        change.name = " "
        #expect(!change.isReady && change.summary(in: terms).isEmpty)
    }

    @Test func aNameThatExistsIsAMerge() {
        var change = TermChange([terms[1]])
        change.name = "go"
        #expect(!change.isMerge(in: terms), "another spelling is another tag")
        #expect(change.suggestions(in: terms).map(\.value) == ["Go"])
        change.name = "Go"
        #expect(change.isMerge(in: terms))
        #expect(
            change.summary(in: terms)
                == "“Go” already exists. 2 posts will use “Go” instead of “golang”, each in its own draft.")
    }

    @Test func severalStartWithTheNameMostPostsHave() {
        var change = TermChange(terms)
        #expect(change.name == "Go" && change.from == ["golang", "swift"] && change.isMerge(in: terms))
        // The post "c" has both "Go" and "golang", and counts once.
        #expect(change.count(in: terms) == 3)
        change.name = "code"
        #expect(change.from.count == 3 && change.count(in: terms) == 4)
        #expect(change.suggestions(in: terms).count == 3)
    }

    @Test func theNotesSayWhatIsLeftOut() {
        #expect(TermChange.notes(TermList(terms: [], unreadable: 0, truncated: false)).isEmpty)
        #expect(TermChange.notes(TermList(terms: [], unreadable: 1, truncated: true)).count == 2)
    }
}
