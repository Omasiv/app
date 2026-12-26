import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("The site's changes to publish")
struct ChangesToPublishTests {
    @Test func thePillCountsTheChanges() {
        #expect(ChangesToPublishSheet.pillTitle(1) == "1 change to publish")
        #expect(ChangesToPublishSheet.pillTitle(3) == "3 changes to publish")
    }

    @Test func aDraftReadsAsItsPageOrPost() {
        #expect(ChangesToPublishSheet.title("site-files/media") == "Media settings")
        #expect(ChangesToPublishSheet.title("site-files/build-marker") == "Build marker settings")
        #expect(ChangesToPublishSheet.title("_files/data-nav") == "Data nav")
        #expect(ChangesToPublishSheet.title("posts/hello-world") == "hello-world")
        let post = Draft(name: "posts/hello", tip: "", base: "", touched: ["a.md", "b.png"], when: "")
        #expect(ChangesToPublishSheet.detail(post) == "posts · 2 files")
        let media = Draft(name: "site-files/media", tip: "", base: "", touched: ["omasiv.yml"], when: "")
        #expect(ChangesToPublishSheet.detail(media) == "omasiv.yml")
    }

    @Test func onlyTheTickedChangesArePublished() {
        let drafts = ["posts/a", "posts/b", "posts/c"].map { Draft(name: $0, tip: "", base: "", touched: [], when: "") }
        #expect(ChangesToPublishSheet.chosen(drafts, without: []).count == 3)
        #expect(ChangesToPublishSheet.chosen(drafts, without: ["posts/b"]).map(\.name) == ["posts/a", "posts/c"])
        #expect(ChangesToPublishSheet.publishTitle(3, of: 3) == "Publish All")
        #expect(ChangesToPublishSheet.publishTitle(2, of: 3) == "Publish 2")
        #expect(ChangesToPublishSheet.publishTitle(1, of: 1) == "Publish")
    }

    @Test func aBrokenFieldOpensThePostInItsFieldsAndTheTextDoesNot() {
        let id = UUID()
        func post(_ field: String) -> PostToFix {
            PostToFix(PublishReview.Fix(path: "p/a.md", field: field, message: ""), siteID: id, page: "media")
        }
        #expect(post("title") == PostToFix(siteID: id, page: "media", path: "p/a.md", inFields: true))
        #expect(!post("body").inFields)
    }

    @MainActor @Test func aRefusedBatchNamesTheChangeThatHeldItBack() {
        let error = OmasivError(code: "conflict", message: "", draft: "site-files/media")
        #expect(ChangesToPublishSheet.why(error).hasPrefix("“Media settings” changes a file"))
    }
}
