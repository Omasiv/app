import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("What a post's fields can point at")
@MainActor
struct PostChoicesTests {
    private struct Refused: LocalizedError { var errorDescription: String? { "No such file" } }

    private let series = FieldDefinition(name: "series", type: "relation", to: "series")
    private let authors = FieldDefinition(name: "authors", type: "list", of: "ref", file: "data/authors.yml", key: "people")

    private func entry(_ path: String, title: String, draftOnly: Bool = false, pending: String = "") -> EntrySummary {
        EntrySummary(
            ref: EntryRef(collection: "series", path: path), slug: "slug", title: title, date: "2026-03-04",
            hasDraft: draftOnly, draftOnly: draftOnly, pending: pending, editedAt: "", fields: [])
    }

    @Test func aFieldNamesWhereItsChoicesComeFrom() {
        let seo = FieldDefinition(name: "seo", type: "object", fields: [series])
        #expect(
            PostChoices.sources([seo, authors, FieldDefinition(name: "t", type: "string")])
                == [.posts(collection: "series"), .records(file: "data/authors.yml", key: "people")])
        #expect(PostField.isEditable(series) && PostField.isEditable(authors))
    }

    @Test func aPostThatIsNotLiveIsMarked() {
        #expect(PostChoice(entry("a.md", title: "A")).mark == "")
        #expect(PostChoice(entry("a.md", title: "A", draftOnly: true)).mark == "Draft")
        #expect(PostChoice(entry("a.md", title: "A", pending: "delete")).mark == "Deleting")
        #expect(PostChoice(entry("a.md", title: " ")).title == "slug")
    }

    @Test func aValueIsMissingOnlyWhenThatIsSure() async {
        var isPartial = false
        let choices = PostChoices { _ in .init(choices: [PostChoice(value: "a.md", title: "A")], isPartial: isPartial) }
        #expect(choices.choice("b.md", in: series) == PostChoice(value: "b.md", title: "b.md"), "not read yet")
        await choices.load(for: [series])
        #expect(choices.choice("a.md", in: series).title == "A")
        #expect(choices.choice("b.md", in: series).mark == "Missing")
        isPartial = true
        await choices.load(for: [series])
        #expect(choices.choice("b.md", in: series).mark.isEmpty, "it can be among the ones not listed")
    }

    @Test func aFileThatCannotBeReadSaysSoAndMarksNothing() async throws {
        let choices = PostChoices { _ in throw Refused() }
        await choices.load(for: [authors])
        let source = try #require(PostChoices.Source(authors))
        #expect(choices.problems[source] == "No such file")
        #expect(choices.choice("sid", in: authors).mark.isEmpty)
    }

    @Test func theSearchFindsTitlesAndStoredValues() {
        let all = [PostChoice(value: "posts/sleep.md", title: "Rest"), PostChoice(value: "ana", title: "Ana B")]
        #expect(PostChoice.matching(all, " SLEEP ").map(\.title) == ["Rest"])
        #expect(PostChoice.matching(all, "").count == 2)
    }

    private let tags = FieldDefinition(name: "tags", type: "list", of: "string")
    private var used: [PostChoice] {
        PostChoices.words(
            TermList(
                terms: [
                    Term(value: "Ada", paths: ["a"]), Term(value: "Git", paths: ["a", "b"]),
                    Term(value: "go", paths: ["a"]), Term(value: "Go", paths: ["a", "b", "c"]),
                ], unreadable: 0, truncated: false))
    }

    @Test func aCollectionsOwnListOfWordsHasWordsToOffer() async {
        let source = PostChoices.Source.words(collection: "posts", field: "tags")
        let choices = PostChoices(collection: "posts") { asked in
            #expect(asked == source)
            return .init(choices: [PostChoice(value: "Go", title: "Go")])
        }
        #expect(choices.words(of: tags, at: []) == source)
        #expect(choices.words(of: tags, at: ["seo"]) == nil, "the core does not read inside an object")
        #expect(choices.words(of: series, at: []) == nil)
        #expect(PostChoices { _ in .init(choices: []) }.words(of: tags, at: []) == nil, "a single file")
        await choices.load(source)
        #expect(choices.found[source]?.choices.map(\.value) == ["Go"])
    }

    @Test func theMostUsedWordsAreOfferedFirst() {
        #expect(used.map(\.value) == ["Go", "Git", "Ada", "go"])
        #expect(used.map(\.mark).prefix(3) == ["3 posts", "2 posts", "1 post"])
    }

    @Test func aWordThePostHasIsNotOffered() {
        func offered(_ words: [String], _ line: String) -> [String] {
            PostChoices.offered(used, having: words, typing: line).map(\.value)
        }
        #expect(offered(["git"], "") == ["Go", "Ada", "go"])
        #expect(offered([], "gi") == ["Git"])
        #expect(offered([], "ada, g") == ["Go", "Git", "go"], "only what is after the comma is being typed")
        #expect(offered([], "rust").isEmpty)
    }

    @Test func aTypedWordTakesTheCollectionsSpelling() {
        #expect(PostChoices.adding("git, new, GIT", to: ["x"], used: used) == ["x", "Git", "new"])
        #expect(PostChoices.adding("go", to: [], used: used) == ["go"], "one that is there as typed is kept")
        #expect(PostChoices.adding("GO", to: [], used: used) == ["Go"], "else the one most posts have")
        #expect(PostChoices.adding("git", to: ["Git"], used: used) == ["Git"])
        #expect(PostChoices.completing("new, gi", with: "Git") == "new,Git")
        #expect(PostChoices.completing("gi", with: "Git") == "Git")
    }

    @Test func aShortTextIsOfferedWhatOtherPostsHave() {
        let category = FieldDefinition(name: "category", type: "string")
        let choices = PostChoices(collection: "posts") { _ in .init(choices: []) }
        #expect(choices.shared(of: category, at: []) == .words(collection: "posts", field: "category"))
        #expect(choices.shared(of: category, at: ["seo"]) == nil)
        #expect(choices.shared(of: FieldDefinition(name: "summary", type: "text"), at: []) == nil)
        #expect(PostChoices { _ in .init(choices: []) }.shared(of: category, at: []) == nil, "a single file")
        func offered(_ text: String) -> [String] { PostChoices.offered(used, typing: text).map(\.value) }
        #expect(offered("") == ["Go", "Git"], "one that a single post has is not shared")
        #expect(offered(" gi") == ["Git"])
        #expect(offered("Git") == ["Go"], "the others can take its place")
        #expect(offered("rust").isEmpty)
    }

    @Test func aChosenPostGoesInItsPlace() {
        #expect(FieldSlot(field: series, path: []).value("a.md", with: "b.md") as? String == "b.md")
        #expect(FieldSlot(field: authors, path: [], index: 1).value(["a", "b"], with: "c") as? [String] == ["a", "c"])
    }
}
