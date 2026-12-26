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

    @Test func aChosenPostGoesInItsPlace() {
        #expect(FieldSlot(field: series, path: []).value("a.md", with: "b.md") as? String == "b.md")
        #expect(FieldSlot(field: authors, path: [], index: 1).value(["a", "b"], with: "c") as? [String] == ["a", "c"])
    }
}
