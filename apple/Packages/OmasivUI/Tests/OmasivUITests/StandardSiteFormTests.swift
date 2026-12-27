import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

struct StandardSiteFormTests {
    private func settings(_ url: String, _ cols: [StandardSiteCollection]) -> StandardSiteSettings {
        StandardSiteSettings(did: "", publication: "", url: url, key: "atproto", wellKnown: "", collections: cols)
    }

    private func status(on: Bool) -> StandardSiteStatus {
        StandardSiteStatus(
            on: on,
            settings: settings("https://mine.example", [StandardSiteCollection(name: "posts", publish: "explicit", url: "/p/{slug}/")]),
            suggestion: settings("https://suggested.example", [StandardSiteCollection(name: "posts", publish: "all", url: "/posts/{slug}/")]),
            name: on ? "Mine" : "", description: "", sameAccount: true, problem: "", metadata: "", credentials: "")
    }

    @Test func startsFromTheSettingsWhenOnElseTheSuggestion() {
        let off = StandardSiteForm(status(on: false))
        #expect(off.url == "https://suggested.example" && off.collections.first?.publish == "all" && off.name.isEmpty)
        let on = StandardSiteForm(status(on: true))
        #expect(on.url == "https://mine.example" && on.collections.first?.publish == "explicit" && on.name == "Mine")
    }

    @Test func saysWhatIsMissingAndSendsTrimmedValues() {
        var f = StandardSiteForm(status(on: false))
        #expect(f.missing == "Give the publication a name.")
        f.name = "  Site  "
        f.url = "http://x.example"
        #expect(f.missing?.contains("https://") == true)
        f.url = " https://x.example "
        f.collections[0].url = "posts/{slug}/"
        #expect(f.missing?.contains("posts") == true)
        f.collections[0].url = "/posts/{slug}/"
        #expect(f.missing == nil)
        #expect(f.input.name == "Site" && f.input.url == "https://x.example")
        #expect(f.input.collections.map(\.publish) == ["all"])
    }
}
