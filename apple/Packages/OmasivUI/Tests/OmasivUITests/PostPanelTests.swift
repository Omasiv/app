import Foundation
import OmasivEditor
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

@Suite("What Find lists")
@MainActor
struct FindResultsTests {
    private func ranges(_ word: String, in text: String) -> [NSRange] {
        text.ranges(of: word).map { NSRange($0, in: text) }
    }

    @Test func aMatchIsUnderItsHeading() {
        let text = "sync 👋\n\n# One\nno\n## Two\nsync and sync\n```\n# sync\n```\n"
        let groups = FindResults.groups(ranges("sync", in: text), in: text, title: "Post")
        #expect(groups.map(\.title) == ["Post", "Two"])
        #expect(groups.map(\.matches) == [[0], [1, 2, 3]])
        #expect(FindResults.groups(ranges("Two", in: text), in: text, title: "Post").map(\.title) == ["Two"])
        #expect(FindResults.groups([], in: text, title: "Post").isEmpty)
    }

    @Test func aMatchShowsTheWordsAroundIt() {
        func snippet(_ word: String, in text: String) -> String {
            String(FindResults.snippet(ranges(word, in: text), at: 0, in: text).characters)
        }
        #expect(snippet("sync", in: "above\n  we sync it\nbelow") == "we sync it")
        #expect(snippet("sync", in: "one two three four five six seven sync it") == "…four five six seven sync it")
        // The matches can be of the text as it was.
        #expect(FindResults.snippet([NSRange(location: 90, length: 4)], at: 0, in: "short").characters.isEmpty)
    }
}

@Suite("An open post's views")
@MainActor
struct PostPanelViewsTests {
    @Test func onlyThePhonesSheetOffersFieldsAndOnlyWhenThereAreAny() {
        func panel(fields: [FieldDefinition]) -> PostPanel {
            let entry = Entry(
                ref: EntryRef(collection: "posts", path: "a.md"), slug: "a", fieldsJSON: "{}", keys: [], body: "",
                format: "md", source: "published", base: "b", readOnly: false, readOnlyReason: "", pending: "", locked: [])
            let panel = PostPanel(
                site: Site(name: "blog", url: "https://example.com/a/blog.git"), editor: MarkdownEditorController())
            panel.draft = PostDraft(entry: entry, fields: fields) { _, _, _, _, _ in
                Saved(draft: "d", rev: "b", changed: true, path: "")
            }
            return panel
        }
        let post = panel(fields: [FieldDefinition(name: "tags", type: "list", of: "string")])
        #expect(post.views() == [.outline, .checklist, .links, .find])
        #expect(post.views(inSheet: true) == [.outline, .checklist, .links, .fields])
        #expect(!panel(fields: []).views(inSheet: true).contains(.fields))
        // Map is there only while the post is on one (ADR 0251).
        let graph = MapGraph(
            nodes: [
                MapGraphNode(
                    key: "entry:s:a.md", type: "Entry", title: "A", note: "", color: "", url: "", missing: false,
                    manual: false, hasPosition: true, x: 0, y: 0)
            ], edges: [], excluded: [], view: MapCanvas(x: 0, y: 0, zoom: 1), truncated: false, warnings: [])
        let map = MapView(
            id: "m1", title: "", purpose: "", revision: "r", created: "", updated: "",
            scope: MapScope(notes: false, saved: false, sites: [], tags: [], seeds: []), exclusions: [], dismissed: [],
            annotations: [], graph: graph, diagnostics: [])
        #expect(PostMap(map, showing: "entry:s:b.md") == nil)
        post.maps = [PostMap(map, showing: "entry:s:a.md")].compactMap { $0 }
        #expect(post.views(inSheet: true) == [.outline, .checklist, .links, .map, .fields])
        post.view = .map
        post.maps = []
        #expect(post.view == .outline)
        // A post that is only read has no draft to edit.
        post.draft = nil
        #expect(!post.views(inSheet: true).contains(.fields))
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
