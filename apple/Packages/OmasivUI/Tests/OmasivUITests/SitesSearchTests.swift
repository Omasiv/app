import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
@Suite("Search over all sites")
struct SitesSearchTests {
    private let travel = Site(name: "Travel", url: "https://github.com/me/trips.git")
    private let work = Site(name: "Work", url: "https://github.com/me/work.git")

    private func hit(_ site: Site, tags: [String] = []) -> SiteSearchHit {
        SiteSearchHit(
            siteID: site.id.uuidString, collection: "Posts",
            hit: SearchHit(
                title: "Packing", snippet: "", ref: EntryRef(collection: "posts", path: "a.md"), tags: tags, draft: false,
                score: 4))
    }

    private func page(_ hits: [SiteSearchHit] = [], gaps: [SiteSearchGap] = [], more: Bool = false) -> SitesSearchPage {
        SitesSearchPage(hits: hits, gaps: gaps, more: more)
    }

    @Test func aPostSaysWhereItIs() {
        #expect(SitesSearch.place(hit(travel, tags: ["packing"]), sites: [work, travel]) == "Travel · Posts · #packing")
        #expect(SitesSearch.place(hit(travel), sites: [work]) == "Posts")
    }

    @Test func sitesAreFoundByNameAndAddress() {
        #expect(SitesSearch.matching([travel, work], " trav ").map(\.name) == ["Travel"])
        #expect(SitesSearch.matching([travel, work], "zebra").isEmpty)
    }

    @Test func theNotesNameTheSitesLeftOut() {
        let gaps = [
            SiteSearchGap(siteID: work.id.uuidString, skipped: 3, reason: "notLocal"),
            SiteSearchGap(siteID: "gone", skipped: 0, reason: "failed"),
        ]
        #expect(
            SitesSearch.notes(page([hit(work)], gaps: gaps, more: true), sites: [travel, work], missing: [travel]) == [
                "These are the best 1. Type more to narrow them.",
                "Not on this device, so not searched: Travel.",
                "Some posts are not on this device, so there may be more in Work.",
            ])
        #expect(SitesSearch.notes(page(), sites: [travel], missing: []).isEmpty)
        // The palette does not say that there are more.
        #expect(SitesSearch.notes(page([hit(work)], more: true), sites: [work], missing: [], saysMore: false).isEmpty)
    }

    @Test func onlyTheLastWordsCount() async {
        let search = SitesSearch()
        search.words = "pack"
        #expect(search.isOn && search.isRunning)
        await search.run(pause: .zero) { _ in
            search.words = "packing"
            return page([hit(travel)])
        }
        #expect(search.page == nil && search.isRunning, "an answer for words since changed is dropped")
        await search.run(pause: .zero) { _ in page([hit(travel)]) }
        #expect(search.page?.hits.count == 1 && !search.isRunning)
        #expect(!search.isEmpty(over: [travel]))
        await search.run(pause: .zero) { _ in page() }
        #expect(search.isEmpty(over: [travel]))
        await search.run(pause: .zero) { _ in throw OmasivError(code: "invalid", message: "Too long") }
        #expect(search.problem != nil && !search.isEmpty(over: [travel]))
        search.words = ""
        await search.run(pause: .zero) { _ in page([hit(travel)]) }
        #expect(search.page == nil && search.problem == nil && !search.isOn)
    }
}
