import OmasivKit
import Testing

@testable import OmasivUI

struct SiteFilesTests {
    @Test func theFeedFollowsTheGenerator() {
        #expect(FeedKind(generator: "astro") == .written)
        #expect(FeedKind(generator: "eleventy") == .written)
        for g in ["hugo", "zola", "jekyll"] { #expect(FeedKind(generator: g) == .config) }
        #expect(FeedKind(generator: "") == .unavailable)
    }

    @Test @MainActor func setUpOffersOnlyWhatItCanWrite() {
        func status(sharing: String, writable: Bool, editable: Bool, missing: [String]) -> SEOStatus {
            SEOStatus(
                generator: "hugo",
                sharing: SEOSharing(state: sharing, file: "", writable: writable, lines: [], message: ""),
                sitemap: SEOSitemap(supported: false, on: false, message: ""),
                collections: [SEOCollection(name: "posts", missing: missing)], editable: editable)
        }
        #expect(SiteSEOSettings.canSetUp(status(sharing: "off", writable: true, editable: false, missing: [])))
        #expect(!SiteSEOSettings.canSetUp(status(sharing: "reported", writable: false, editable: false, missing: ["image"])))
        #expect(SiteSEOSettings.canSetUp(status(sharing: "on", writable: false, editable: true, missing: ["image"])))
        #expect(!SiteSEOSettings.canSetUp(status(sharing: "on", writable: true, editable: true, missing: [])))
    }
}
