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
        #expect(ChangesToPublishSheet.title("posts/hello-world") == "hello-world")
        let post = Draft(name: "posts/hello", tip: "", base: "", touched: ["a.md", "b.png"], when: "")
        #expect(ChangesToPublishSheet.detail(post) == "posts · 2 files")
        let media = Draft(name: "site-files/media", tip: "", base: "", touched: ["omasiv.yml"], when: "")
        #expect(ChangesToPublishSheet.detail(media) == "omasiv.yml")
    }

    @MainActor @Test func aRefusedBatchNamesTheChangeThatHeldItBack() {
        let error = OmasivError(code: "conflict", message: "", draft: "site-files/media")
        #expect(ChangesToPublishSheet.why(error).hasPrefix("“Media settings” changes a file"))
    }
}
