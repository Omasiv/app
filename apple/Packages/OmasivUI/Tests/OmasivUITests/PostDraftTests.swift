import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("A post's fields")
struct PostFieldTests {
    @Test func datesAndWordsRoundTrip() {
        let day = PostField.date("2026-03-04")!
        #expect(PostField.dateValue(day, type: "date") == "2026-03-04")
        #expect(PostField.dateValue(PostField.date("2026-03-04T10:20:00Z")!, type: "datetime") == "2026-03-04T10:20:00Z")
        #expect(PostField.words(["a", "b"]) == "a, b")
        #expect(PostField.wordsValue(" a, ,b ,") == ["a", "b"])
    }

    @Test func theInspectorListsTheFieldsItShould() {
        let fields = [
            FieldDefinition(name: "title", type: "string"), FieldDefinition(name: "body", type: "markdown"),
            FieldDefinition(name: "tags", type: "list", of: "string"), FieldDefinition(name: "other", type: "raw"),
        ]
        #expect(PostField.listed(fields).map(\.name) == ["tags", "other"])
        #expect(PostField.isEditable(fields[2]) && !PostField.isEditable(fields[3]))
        #expect(PostField.others(["title": "T", "x": 1, "tags": [], "a": 2], fields: fields) == ["a", "x"])
    }

    @Test func numbersNestedValuesAndText() {
        #expect(PostField.number("3") as? Int == 3 && PostField.number("2.5") as? Double == 2.5)
        #expect(PostField.number("") == nil && PostField.number("x") == nil)
        let set = PostField.setting(["seo": ["a": 1]], path: ["seo"], key: "b", to: 2)
        #expect(PostField.object(set, at: ["seo"]).count == 2)
        #expect(PostField.text(["a", 2]) == "a, 2" && PostField.text(nil).isEmpty)
    }
}

@Suite("A list of records in the fields")
struct FieldRecordTests {
    private let link = [FieldDefinition(name: "href", type: "string"), FieldDefinition(name: "title", type: "string")]
    private var nav: FieldDefinition {
        let children = FieldDefinition(name: "children", type: "list", of: "object", fields: link)
        return FieldDefinition(name: "nav", type: "list", of: "object", fields: link + [children])
    }
    private let values: [String: Any] = [
        "nav": [["title": "Home", "href": "/"], ["title": "Blog", "children": [["title": "Old"], ["title": "New"]]]]
    ]

    @Test func aRecordIsReadAndSetByItsNumber() {
        #expect(PostField.isRecords(nav) && PostField.isEditable(nav) && !PostField.isObject(nav))
        #expect(!PostField.isRecords(FieldDefinition(name: "x", type: "list", of: "object")))
        #expect(PostField.object(values, at: ["nav", "1"])["title"] as? String == "Blog")
        #expect(PostField.object(values, at: ["nav", "1", "children", "1"])["title"] as? String == "New")
        #expect(PostField.object(values, at: ["nav", "7"]).isEmpty && PostField.object(values, at: ["nav", "x"]).isEmpty)
        let set = PostField.setting(values, path: ["nav", "1", "children", "0"], key: "title", to: "First")
        #expect(PostField.object(set, at: ["nav", "1", "children", "0"])["title"] as? String == "First")
        #expect(PostField.object(set, at: ["nav", "1", "children", "1"])["title"] as? String == "New")
        #expect(PostField.object(set, at: ["nav", "0"])["href"] as? String == "/")
        // One that is gone takes nothing.
        let gone = PostField.setting(values, path: ["nav", "7"], key: "title", to: "x")
        #expect(NSDictionary(dictionary: gone).isEqual(to: values))
        // An object whose key is a number is still an object.
        let years = PostField.setting(["years": ["2026": ["a": 1]]], path: ["years", "2026"], key: "a", to: 2)
        #expect(PostField.object(years, at: ["years", "2026"])["a"] as? Int == 2)
    }

    @Test func aRecordIsNamedByWhatIsInIt() {
        #expect(PostField.recordTitle(["href": "/", "title": "Home"], fields: link, index: 0) == "Home")
        #expect(PostField.recordTitle(["href": "/a", "title": " "], fields: link, index: 0) == "/a")
        #expect(PostField.recordTitle([String: Any](), fields: link, index: 2) == "Item 3")
    }

    @Test func aRouteFindsItsFieldInsideARecord() {
        let list = FieldRoute(path: [], name: "nav")
        #expect(list.record(1).field(in: [nav])?.name == "nav")
        let children = FieldRoute(path: ["nav", "1"], name: "children")
        #expect(children.field(in: [nav])?.name == "children")
        #expect(FieldRoute(path: ["nav", "1", "children", "0"], name: "title").field(in: [nav])?.type == "string")
    }

    @Test func picturesInRecordsAreFound() {
        let pictures = FieldDefinition(
            name: "team", type: "list", of: "object", fields: [FieldDefinition(name: "photo", type: "image")])
        #expect(PostField.hasPictures([pictures]) && !PostField.hasPictures([nav]))
    }
}

@Suite("A single file's draft")
@MainActor
struct SiteFileDraftTests {
    private final class Calls: @unchecked Sendable {
        var all: [(base: String, fields: String, gone: String, body: String?)] = []
    }

    private func entry(_ fields: String, base: String = "b0", readOnly: Bool = false, locked: [Locked] = []) -> Entry {
        Entry(
            ref: EntryRef(collection: "", path: "data/nav.yml"), slug: "nav", fieldsJSON: fields, keys: [], body: "",
            format: "yaml", source: "main", base: base, readOnly: readOnly, readOnlyReason: "", pending: "", locked: locked)
    }

    private func draft(_ entry: Entry, _ calls: Calls = Calls()) -> PostDraft {
        PostDraft(
            entry: entry, fields: [FieldDefinition(name: "title", type: "string")],
            file: SiteFile(name: "nav", label: "Navigation", path: "data/nav.yml", section: "", isData: true)
        ) { _, base, fields, gone, body in
            calls.all.append((base, fields, gone, body))
            return Saved(draft: "_files/nav", rev: "b\(calls.all.count)", changed: true, path: "")
        }
    }

    @Test func aDataFilesTitleIsAFieldLikeAnyOther() async {
        let calls = Calls()
        let file = draft(entry(#"{"title":"Menu"}"#), calls)
        #expect(file.title == nil && PostField.listed(file.fields, isData: file.isData).map(\.name) == ["title"])
        file.set("title", "Links")
        await file.flush()
        #expect(calls.all.count == 1 && calls.all[0].fields == #"{"title":"Links"}"# && calls.all[0].body == nil)
    }

    @Test func anEmptiedFieldKeepsItsKey() async {
        let calls = Calls()
        let file = draft(entry(#"{"title":"Menu"}"#), calls)
        file.set("title", file.emptied(""))
        await file.flush()
        #expect(calls.all[0].fields == #"{"title":""}"# && calls.all[0].gone.isEmpty)
    }

    @Test func lockedFieldsSayWhy() {
        let file = draft(entry("{}", locked: [Locked(key: "nav", why: "comments"), Locked(key: "social", why: "layout")]))
        #expect(file.lock("title") == nil)
        #expect(file.lock("nav")?.contains("comments") == true && file.lock("social")?.contains("laid out") == true)
        #expect(draft(entry("{}", readOnly: true)).lock("title") == "")
    }

    @Test func typingDuringAPublishGoesOnTheVersionPublished() async {
        let calls = Calls()
        let file = draft(entry(#"{"title":"Menu"}"#), calls)
        file.set("title", "Links")
        await file.hold()
        file.set("title", "Links 2")
        file.resume(on: entry(#"{"title":"Links"}"#, base: "m1"))
        await file.flush()
        #expect(calls.all.last?.base == "m1")
        // Another version was published: the save must not go on top of it.
        await file.hold()
        file.set("title", "Links 3")
        file.resume(on: entry(#"{"title":"Theirs"}"#, base: "m2"))
        await file.flush()
        #expect(calls.all.last?.base != "m2")
    }
}

@Suite("A post's draft")
@MainActor
struct PostDraftTests {
    private final class Calls: @unchecked Sendable {
        var all: [(base: String, fields: String, body: String?)] = []
        var removed: [String] = []
        var refuse = false
    }

    private func draft(_ calls: Calls) -> PostDraft {
        let entry = Entry(
            ref: EntryRef(collection: "posts", path: "p/a.md"), slug: "a", fieldsJSON: #"{"title":"Owning"}"#,
            keys: ["title"], body: "Hello.", format: "md", source: "published", base: "b0", readOnly: false,
            readOnlyReason: "", pending: "", locked: [])
        return PostDraft(entry: entry, fields: [FieldDefinition(name: "title", type: "string")]) { _, base, fields, gone, body in
            if calls.refuse { throw OmasivError(code: "entryConflict", message: "changed") }
            calls.removed.append(gone)
            calls.all.append((base, fields, body))
            return Saved(draft: "d", rev: "b\(calls.all.count)", changed: true, path: "")
        }
    }

    @Test func aPictureWaitsForTheTextAndMovesTheBase() async throws {
        let calls = Calls()
        let post = draft(calls)
        post.text = "Hello, picture."
        var seen: (String, String)?
        try await post.write { path, base in
            seen = (path, base)
            return "pic1"
        }
        // The text went first, and the picture was added on the base that save gave.
        #expect(calls.all.count == 1 && calls.all[0].2 == "Hello, picture.")
        #expect(seen?.0 == "p/a.md" && seen?.1 == "b1")
        post.text = "Hello, picture.\n\n![a](/a.png)"
        await post.flush()
        #expect(calls.all.last?.0 == "pic1")
    }

    private func published(_ body: String) -> Entry {
        Entry(
            ref: EntryRef(collection: "posts", path: "p/a.md"), slug: "a", fieldsJSON: #"{"title":"Owning"}"#,
            keys: ["title"], body: body, format: "md", source: "published", base: "main2", readOnly: false,
            readOnlyReason: "", pending: "", locked: [])
    }

    @Test func typingDuringAPublishIsSavedOnThePublishedVersion() async {
        let calls = Calls()
        let post = draft(calls)
        post.text = "One."
        await post.hold()
        #expect(calls.all.map(\.body) == ["One."])
        post.text = "One. Two."
        await post.flush()
        #expect(calls.all.count == 1 && post.hasUnsaved)

        post.resume(on: published("One."))
        await post.settle()
        #expect(calls.all.count == 2 && calls.all[1].base == "main2" && calls.all[1].body == "One. Two.")
        #expect(!post.hasUnsaved && post.state == .saved)
    }

    @Test func aFailedPublishGoesOnWithTheDraft() async {
        let calls = Calls()
        let post = draft(calls)
        post.text = "One."
        await post.hold()
        post.text = "One. Two."
        post.resume(on: nil)
        await post.settle()
        #expect(calls.all.last?.base == "b1" && calls.all.last?.body == "One. Two.")
    }

    @Test func nothingTypedDuringAPublishSavesNothing() async {
        let calls = Calls()
        let post = draft(calls)
        await post.hold()
        // The version chosen was the site's, so the old text here is not a change to it.
        post.resume(on: published("Theirs."))
        await post.settle()
        #expect(calls.all.isEmpty && post.state == .saved)
    }

    @Test func aPictureNeedsAMadePost() async {
        let blank = Entry(
            ref: EntryRef(collection: "posts", path: ""), slug: "", fieldsJSON: "{}", keys: [], body: "", format: "md",
            source: "draft", base: "", readOnly: false, readOnlyReason: "", pending: "", locked: [])
        let post = PostDraft(
            entry: blank, fields: [FieldDefinition(name: "title", type: "string")],
            create: { _, _, _ in Saved(draft: "d", rev: "r", changed: true, path: "x.md") },
            save: { _, _, _, _, _ in Saved(draft: "d", rev: "r", changed: true, path: "") })
        await #expect(throws: OmasivError.self) { try await post.write { _, _ in "" } }
    }

    @Test func aNewTitleGoesToTheFieldAndTheBodyIsSentOnlyWhenItChanged() async {
        let calls = Calls()
        let post = draft(calls)
        #expect(post.title == "Owning" && post.text == "Hello." && post.state == .saved)
        post.title = "Owning again"
        #expect(post.state == .unsaved)
        await post.flush()
        #expect(post.state == .saved && post.savedAt != nil)
        post.text = "Hello, world."
        await post.flush()
        #expect(calls.all.count == 2)
        #expect(calls.all[0].base == "b0" && calls.all[0].fields == #"{"title":"Owning again"}"# && calls.all[0].body == nil)
        #expect(calls.all[1].base == "b1" && calls.all[1].fields == "" && calls.all[1].body == "Hello, world.")
        await post.flush()
        #expect(calls.all.count == 2)
    }

    @Test func aClearedFieldIsRemovedAndAnObjectIsSetInside() async {
        let calls = Calls()
        let post = draft(calls)
        post.set("summary", "Hi")
        post.set("summary", nil)
        post.set(in: ["seo"], "description", "About")
        await post.flush()
        #expect(calls.all[0].fields == #"{"seo":{"description":"About"}}"# && calls.removed == [#"["summary"]"#])
    }

    @Test func aRefusedSaveStopsSaving() async {
        let calls = Calls()
        calls.refuse = true
        let post = draft(calls)
        post.set("title", "X")
        await post.flush()
        guard case .refused = post.state else { Issue.record("not refused"); return }
        calls.refuse = false
        post.text = "More."
        await post.flush()
        #expect(calls.all.isEmpty)
    }

    @Test func aNewPostIsMadeOnceItHasATitleThenSaved() async {
        let calls = Calls()
        var made: [(slug: String, fields: String, body: String)] = []
        var savedPaths: [String] = []
        let blank = Entry(
            ref: EntryRef(collection: "posts", path: ""), slug: "", fieldsJSON: "{}", keys: [], body: "", format: "md",
            source: "draft", base: "", readOnly: false, readOnlyReason: "", pending: "", locked: [])
        let post = PostDraft(
            entry: blank, fields: [FieldDefinition(name: "title", type: "string")],
            create: { slug, fields, body in
                made.append((slug, fields, body))
                return Saved(draft: "d", rev: "r1", changed: true, path: "content/posts/\(slug).md")
            },
            save: { path, base, fields, _, body in
                savedPaths.append(path)
                calls.all.append((base, fields, body))
                return Saved(draft: "d", rev: "r2", changed: true, path: "")
            })
        #expect(post.isNew && !post.canCreate)
        post.text = "Words first."
        await post.flush()
        #expect(made.isEmpty && post.state == .unsaved)
        post.title = "Café Notes!"
        await post.flush()
        #expect(made.count == 1 && made[0].slug == "cafe-notes" && made[0].body == "Words first.")
        #expect(made[0].fields == #"{"title":"Café Notes!"}"#)
        #expect(!post.isNew && post.path == "content/posts/cafe-notes.md" && post.state == .saved)
        post.text = "Words first. More."
        await post.flush()
        #expect(savedPaths == ["content/posts/cafe-notes.md"] && calls.all[0].base == "r1")
    }

    @Test func aTitleFromAnIdeaAloneMakesNoPost() async throws {
        var made: [(slug: String, fields: String)] = []
        let blank = Entry(
            ref: EntryRef(collection: "posts", path: ""), slug: "", fieldsJSON: "{}", keys: [], body: "", format: "md",
            source: "draft", base: "", readOnly: false, readOnlyReason: "", pending: "", locked: [])
        func start() -> PostDraft {
            PostDraft(
                entry: blank, fields: [FieldDefinition(name: "title", type: "string")], startingTitle: "Owning",
                create: { slug, fields, _ in
                    made.append((slug, fields))
                    return Saved(draft: "d", rev: "r1", changed: true, path: "content/posts/\(slug).md")
                },
                save: { _, _, _, _, _ in Saved(draft: "d", rev: "r2", changed: true, path: "") })
        }
        let post = start()
        #expect(post.title == "Owning" && !post.hasUnsaved)
        await post.flush()
        try await post.settle()
        #expect(made.isEmpty && post.isNew)
        post.text = "Words."
        await post.flush()
        #expect(made.map(\.slug) == ["owning"] && made.first?.fields == #"{"title":"Owning"}"# && !post.isNew)
        // A picture makes the post by itself.
        _ = try await start().write { _, _ in "" }
        #expect(made.count == 2)
    }

    @Test func slugsAreMadeAsPressroomMadeThem() {
        #expect(PostDraft.slug("  Hello, World  ") == "hello-world")
        #expect(PostDraft.slug("Ünïcode & more") == "unicode-more")
        #expect(PostDraft.slug("keep_under-score") == "keep_under-score")
        #expect(PostDraft.slug("!!!").isEmpty)
    }
}
