import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("An open post's sidebar")
struct PostPanelTests {
    @Test func theOutlineHasTheHeadingsOutsideCode() {
        let text = "Intro\n# One\n\n## Two ##\n```\n# not a heading\n```\n#nospace\n### Three\n"
        let h = PostOutline.headings(text)
        #expect(h.map(\.title) == ["One", "Two", "Three"])
        #expect(h.map(\.level) == [1, 2, 3] && h.map(\.line) == [2, 4, 9])
        #expect(PostOutline.current(h, line: 1) == nil)
        #expect(PostOutline.current(h, line: 6)?.title == "Two")
    }

    @Test func statsCountWordsAndMinutesAsPressroomDid() {
        #expect(PostOutline.stats("one") == "1 word · 1 min read")
        #expect(PostOutline.stats(Array(repeating: "w", count: 401).joined(separator: " ")) == "401 words · 3 min read")
    }

    @Test func theChecklistSaysWhatToFix() {
        let broken = Link(
            ref: EntryRef(collection: "posts", path: "a.md"), title: "", line: 3, bodyLine: 1, col: 1, text: "x", url: "/x/",
            kind: "internal", status: "broken", detail: "", linked: false, target: EntryRef(collection: "", path: ""))
        let items = PostChecklist.items(
            issues: [ValidationIssue(field: "title", rule: "required", message: "Title is required")],
            links: EntryLinks(outgoing: [broken], incoming: []), saved: false)
        #expect(items.map(\.passed) == [false, false, false])
        #expect(items[0].fix == .fields && items[0].detail == "Title is required")
        #expect(items[1].fix == .links && items[1].detail == "1 broken link")
        let pending = PostChecklist.items(issues: nil, links: nil, saved: true)
        #expect(pending.map(\.passed) == [nil, nil, true] && pending.allSatisfy { $0.fix == nil })
    }
}

@Suite("A post's bar")
struct PostActionsTests {
    @Test func theMainActionFollowsTheState() {
        #expect(PostActions.main(hasDraft: true, pending: "") == .publish(enabled: true))
        #expect(PostActions.main(hasDraft: false, pending: "") == .publish(enabled: false))
        #expect(PostActions.main(hasDraft: true, pending: "delete") == .publishDeletion)
    }

    @Test func theMenuOffersDiscardOrDelete() {
        #expect(PostActions.canDiscard(hasDraft: true, pending: ""))
        #expect(!PostActions.canDiscard(hasDraft: true, pending: "delete"))
        #expect(PostActions.canDelete(hasDraft: false, pending: "", isNew: false))
        #expect(!PostActions.canDelete(hasDraft: true, pending: "", isNew: false))
        #expect(!PostActions.canDelete(hasDraft: false, pending: "", isNew: true))
    }
}

@Suite("A post's check")
struct PostCheckTests {
    @Test func theTextIsTheBodyField() throws {
        let data = Data(#"[{"name":"title","type":"string"},{"name":"body","type":"markdown"}]"#.utf8)
        let withBody = try JSONDecoder().decode([FieldDefinition].self, from: data)
        let checked = PostPanel.checked(["title": "T"], text: "Hello", fields: withBody)
        #expect(checked["body"] as? String == "Hello")
        let without = PostPanel.checked(["title": "T"], text: "Hello", fields: Array(withBody.prefix(1)))
        #expect(without["body"] == nil)
    }
}
