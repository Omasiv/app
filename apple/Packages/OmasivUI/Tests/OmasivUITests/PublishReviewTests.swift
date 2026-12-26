import OmasivKit
import Testing

@testable import OmasivUI

@Suite("What a publish would do")
struct PublishReviewTests {
    private func entry(_ path: String, _ fields: String = "{}", body: String = "") -> Entry {
        Entry(
            ref: EntryRef(collection: "posts", path: path), slug: "hello", fieldsJSON: fields, keys: [], body: body,
            format: "", source: "", base: "", readOnly: false, readOnlyReason: "", pending: "", locked: [])
    }

    private func change(_ path: String, _ kind: String = "changed", size: Int64 = 0, clashes: Bool = false) -> ReviewChange {
        ReviewChange(path: path, kind: kind, size: size, clashes: clashes)
    }

    private func review(
        _ entries: [ReviewEntry] = [], files: [ReviewFile] = [], rules: [RulesEntry] = []
    ) -> PublishReview {
        PublishReview(DraftReview(draft: "posts/hello", tip: "t", entries: entries, files: files, rules: rules))
    }

    @Test func aChangedPostShowsItsFieldsAndLines() {
        let r = review([
            ReviewEntry(
                change: change("p/hello.md"), title: "B", hasWas: true, was: entry("p/hello.md", #"{"title":"A"}"#, body: "one\ntwo"),
                hasNow: true, now: entry("p/hello.md", #"{"title":"B"}"#, body: "one\n2"))
        ])
        #expect(r.tip == "t" && r.clashWarning == nil && r.parts.count == 1)
        #expect(r.parts[0].note.isEmpty && r.parts[0].fields == [.init(name: "title", was: "A", now: "B")])
        #expect(r.parts[0].lines == [.same("one"), .removed("two"), .added("2")])
    }

    @Test func newRenamedAndDeletedPostsSaySo() {
        let (old, new) = (entry("p/old.md", body: "x"), entry("p/new.md", body: "x\ny\n"))
        let none = entry("")
        let r = review([
            ReviewEntry(change: change("p/new.md", "added"), title: "", hasWas: false, was: none, hasNow: true, now: new),
            ReviewEntry(change: change("p/old.md", "deleted"), title: "", hasWas: true, was: old, hasNow: false, now: none),
            ReviewEntry(change: change("p/moved.md", "added"), title: "", hasWas: true, was: old, hasNow: true, now: new),
        ])
        #expect(r.parts.map(\.note) == ["New", "Deleted", "Renamed from old.md"])
        // Nothing was there before, so no empty line is removed.
        #expect(r.parts[0].lines == [.added("x"), .added("y")])
        #expect(r.parts[1].isDeleted && r.parts[1].lines.isEmpty)
    }

    @Test func filesAreListedAndSettingsShowTheirLines() {
        let r = review(files: [
            ReviewFile(change: change("img/beach.jpg", "added", size: 240_000), isText: false, was: "", now: ""),
            ReviewFile(change: change("omasiv.yml"), isText: true, was: "a: 1", now: "a: 2"),
        ])
        #expect(r.files.count == 1 && PublishReview.detail(r.files[0]).hasPrefix("Added · "))
        #expect(PublishReview.detail(change("x.jpg", "deleted")) == "Deleted")
        #expect(r.parts.map(\.title) == ["omasiv.yml"] && r.parts[0].lines == [.removed("a: 1"), .added("a: 2")])
    }

    @Test func aLongPostIsCutShort() {
        let body = (1...250).map(String.init).joined(separator: "\n")
        let r = review([
            ReviewEntry(change: change("p/a.md", "added"), title: "", hasWas: false, was: entry(""), hasNow: true, now: entry("p/a.md", body: body))
        ])
        #expect(r.parts[0].lines.count == PublishReview.lineLimit && r.parts[0].more == 50)
    }

    @Test func brokenRulesAndClashesAreNamed() {
        let issues = [ValidationIssue(field: "title", rule: "required", message: "Title is required")]
        let r = review(
            files: [ReviewFile(change: change("a/b.yml", clashes: true), isText: true, was: "", now: "")],
            rules: [RulesEntry(collection: "posts", path: "p/hello.md", title: "", issues: issues)])
        #expect(r.fixes == [.init(path: "p/hello.md", field: "title", message: "Title is required")])
        #expect(r.clashWarning?.hasPrefix("“b.yml” also changed on the site") == true)
    }

    @Test func theSheetSaysWhatPublishDoes() {
        let draft = Draft(name: "posts/hello", tip: "a", base: "", touched: [], when: "")
        func request(_ draft: Draft?, deletes: Bool = false) -> CrossPublishRequest {
            CrossPublishRequest(draft: draft, collection: "", path: "", title: "Hi", previews: [], isDeletion: deletes)
        }
        #expect(request(draft).summary == "“Hi” goes on the site when the host builds it.")
        #expect(request(draft, deletes: true).summary == "“Hi” is taken off the site when the host builds it.")
        #expect(request(nil).summary == "Posts “Hi” as it is on the site.")
        #expect(draft.at("b").tip == "b" && draft.at(nil) == draft)
    }
}
