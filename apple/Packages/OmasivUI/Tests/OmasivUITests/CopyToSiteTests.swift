import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Copying a post to another site")
struct CopyToSiteTests {
    private func plan(
        fields: [String] = [], hasText: Bool = true, pictures: Int64 = 0, files: Int64 = 0, linked: Int64 = 0, links: Int64 = 0,
        siteMarkup: Bool = false
    ) -> SiteCopyPlan {
        SiteCopyPlan(
            sourceRev: "a", sourceBase: "a", destinationRev: "b", slug: "hello", fields: fields, hasText: hasText,
            pictures: pictures, files: files, folder: "static/images", linked: linked, links: links, siteMarkup: siteMarkup,
            leftOut: [], blockers: [])
    }

    private func note(_ code: String, field: String = "body", detail: String = "") -> SiteCopyNote {
        SiteCopyNote(field: field, label: field.capitalized, code: code, detail: detail)
    }

    @Test func theReviewSaysWhatComesAlong() {
        #expect(SiteCopyText.along(plan(), other: "Notes") == ["Text"])
        let lines = SiteCopyText.along(plan(fields: ["Title"], pictures: 3, files: 1, links: 1), other: "Notes")
        #expect(lines == ["Text and Title", "3 pictures and 1 file, copied into static/images", "1 link to this site, as full web addresses"])
        let stays = SiteCopyText.along(plan(linked: 2, siteMarkup: true), other: "Notes")
        #expect(stays.count == 3 && stays[1].hasPrefix("2 pictures or files not copied, as Notes has no folder"))
    }

    @Test func aBlockerSaysWhereItIsAndWhatToDo() {
        #expect(
            SiteCopyText.blocker(note("missing", detail: "cat.png"), site: "Blog", other: "Notes")
                == "The text uses cat.png, which isn't on Blog.")
        #expect(
            SiteCopyText.blocker(note("address", field: "cover", detail: "/a.png"), site: "Blog", other: "Notes")
                .hasPrefix("Cover uses /a.png, which needs Blog's live address."))
        #expect(SiteCopyText.blocker(note("size", detail: "big.pdf"), site: "Blog", other: "Notes") == "big.pdf is over 20 MB.")
    }

    @Test func aFieldLeftOutHasItsReason() {
        #expect(SiteCopyText.leftOut(note("noField", field: "mood"), other: "Notes") == "Notes has no such field here.")
        #expect(SiteCopyText.leftOut(note("otherType", field: "mood"), other: "Notes").contains("another kind of value"))
    }

    @Test func theCollectionOfTheSameNameIsChosen() {
        #expect(SiteCopyText.collection(like: "posts", in: ["notes", "posts"]) == "posts")
        #expect(SiteCopyText.collection(like: "posts", in: ["notes", "pages"]) == "notes")
        #expect(SiteCopyText.collection(like: "posts", in: []) == "")
    }
}
