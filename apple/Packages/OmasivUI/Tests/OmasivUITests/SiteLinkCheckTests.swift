import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@MainActor
@Suite("Links on a site")
struct SiteLinkCheckTests {
    private static func problem(
        _ url: String, kind: String = "external", status: String = "broken", detail: String = "404", fix: String = "",
        ignored: Bool = false, fixed: Bool = false
    ) -> LinkProblem {
        LinkProblem(
            ref: EntryRef(collection: "posts", path: "content/posts/trip.md"), title: "Trip", line: 12, bodyLine: 9,
            col: 4, text: "here", url: url, kind: kind, status: status, detail: detail, ignored: ignored, fix: fix,
            fixTitle: fix, fixed: fixed)
    }

    private nonisolated static func result(_ url: String) -> LinkResult {
        LinkResult(url: url, status: "ok", detail: "", to: "", checked: Date().ISO8601Format())
    }

    /// What the core was asked, from any thread.
    private actor Asked {
        private(set) var parts: [[String]] = []
        func add(_ part: [String]) -> Int {
            parts.append(part)
            return parts.count
        }
    }

    private static func file() -> URL {
        FileManager.default.temporaryDirectory.appendingPathComponent("links-\(UUID().uuidString).json")
    }

    private nonisolated static let addresses = (0..<40).map { "https://site\($0).example/" }

    /// Lists every address that has no result yet.
    private nonisolated static let read: SiteLinkCheck.Read = { results, _ in
        let known = Set(results.map(\.url))
        return SiteLinks(
            problems: [], toCheck: addresses.filter { !known.contains($0) }, external: Int64(addresses.count), unknown: 0)
    }

    @Test func aCheckAsksInPartsAndKeepsWhatItFound() async {
        let file = Self.file()
        defer { try? FileManager.default.removeItem(at: file) }
        let asked = Asked()
        let links = SiteLinkCheck(
            file: file, read: Self.read,
            ask: {
                _ = await asked.add($0)
                return $0.map(Self.result)
            }, isOnline: { true })
        await links.check()
        #expect(await asked.parts.isEmpty, "nothing is asked before the links are read")
        await links.load()
        #expect(await asked.parts.isEmpty, "reading the links asks no other site")
        await links.check()
        #expect(await asked.parts.map(\.count) == [16, 16, 8])
        #expect(links.progress == nil)

        let again = SiteLinkCheck(file: file, read: Self.read, ask: { _ in [] }, isOnline: { true })
        await again.load()
        #expect(again.found?.toCheck.isEmpty == true)
    }

    @Test func aStoppedCheckKeepsItsParts() async {
        let file = Self.file()
        defer { try? FileManager.default.removeItem(at: file) }
        let asked = Asked()
        let holder = Holder()
        let links = SiteLinkCheck(
            file: file, read: Self.read,
            ask: { part in
                if await asked.add(part) == 2 { await holder.links?.stop() }
                return part.map(Self.result)
            }, isOnline: { true })
        holder.links = links
        await links.load()
        await links.check()
        #expect(await asked.parts.count == 2)
        await links.load()
        #expect(links.found?.toCheck.count == 8)
    }

    @Test func checkingAgainAsksAboutEveryLink() async {
        let file = Self.file()
        defer { try? FileManager.default.removeItem(at: file) }
        let asked = Asked()
        let links = SiteLinkCheck(
            file: file, read: Self.read,
            ask: {
                _ = await asked.add($0)
                return $0.map(Self.result)
            }, isOnline: { true })
        await links.load()
        await links.check()
        await links.load()
        await links.check()
        #expect(await asked.parts.count == 3, "a check asks nothing that was answered this week")
        await links.check(again: true)
        #expect(await asked.parts.joined().count == 80)
    }

    @MainActor private final class Holder { weak var links: SiteLinkCheck? }

    @Test func withoutAConnectionNoLinkIsCalledDead() async {
        let file = Self.file()
        let asked = Asked()
        let links = SiteLinkCheck(
            file: file, read: Self.read,
            ask: {
                _ = await asked.add($0)
                return []
            }, isOnline: { false })
        await links.load()
        await links.check()
        #expect(await asked.parts.isEmpty)
        #expect(links.problem == SiteLinkCheck.offline)
        #expect(!FileManager.default.fileExists(atPath: file.path))
    }

    @Test func ignoredLinksAreKeptUntilTheSiteGoes() async {
        let file = Self.file()
        let read: SiteLinkCheck.Read = { _, ignored in
            SiteLinks(problems: [], toCheck: ignored, external: 0, unknown: 0)
        }
        let links = SiteLinkCheck(file: file, read: read, ask: { _ in [] }, isOnline: { true })
        links.setIgnored("https://a.example/", true)
        links.setIgnored("https://b.example/", true)
        links.setIgnored("https://a.example/", false)
        let again = SiteLinkCheck(file: file, read: read, ask: { _ in [] }, isOnline: { true })
        await again.load()
        #expect(again.found?.toCheck == ["https://b.example/"])
        again.forget()
        #expect(!FileManager.default.fileExists(atPath: file.path))
    }

    @Test func theReportKeepsInsideAndOutsideApart() {
        let overview = SiteOverview(
            rev: "", checkedAt: "", draftCount: 0, conflictCount: 0, conflicts: [],
            issues: ["missingImage", "brokenLink", "seo"].map {
                OverviewIssue(
                    check: $0, hasRef: true, ref: EntryRef(collection: "posts", path: "a.md"), file: "", field: "",
                    title: "A", detail: "", draft: "", size: 0)
            }, entries: 3, skipped: 0, unmeasured: 0, truncated: false)
        let links = SiteLinks(
            problems: [
                Self.problem("/a", kind: "internal", detail: "Entry not found"),
                Self.problem("/b", kind: "internal", detail: "Entry not found", fixed: true),
                Self.problem("https://gone.example/"), Self.problem("https://skip.example/", ignored: true),
            ], toCheck: [], external: 1, unknown: 0)
        let report = HealthReport(overview, links: links, labels: [:])
        #expect(report.groups.map(\.title) == ["Missing images", "Broken links", "No description"])
        #expect(report.groups.map(\.isBroken) == [true, true, false])
        #expect(report.groups[1].rows.map(\.isFixed) == [false, true])
        #expect(report.elsewhere.map(\.reason) == ["https://gone.example/: the page is gone (404)"])
        #expect(report.ignored.count == 1)
        // The fixed link and the ignored one are not to fix.
        #expect(report.summary == "4 to fix · 3 entries checked")
        let rows = report.groups.flatMap(\.rows) + report.elsewhere + report.ignored
        #expect(Set(rows.map(\.id)).count == rows.count)
        #expect(HealthReport(overview, labels: [:]).groups.map(\.title) == report.groups.map(\.title))
    }

    @Test func theChoicesFollowTheProblem() {
        let near = Self.problem("/a", kind: "internal", fix: "/b")
        #expect(LinkFix.choices(for: near) == [.suggested, .post, .address])
        #expect(LinkFix.first(for: near) == .suggested)
        #expect(LinkFix.first(for: Self.problem("/a", kind: "internal")) == .post)
        let moved = Self.problem("https://a.example/", status: "moved", fix: "https://b.example/")
        #expect(LinkFix.choices(for: moved) == [.suggested, .address])
        // The archive is offered, and never chosen for the person.
        let gone = Self.problem("https://a.example/")
        #expect(LinkFix.choices(for: gone) == [.archived, .address])
        #expect(LinkFix.first(for: gone) == .address)
    }

    @Test func anAddressMustBeNewAndWhole() {
        let link = Self.problem("/a")
        #expect(LinkFixText.canUse(" /b ", for: link))
        for bad in ["", "  ", "/a", "/b c"] { #expect(!LinkFixText.canUse(bad, for: link)) }
    }

    @Test func theFooterSaysHowFarTheCheckIs() {
        func text(_ toCheck: Int, of all: Int64, unknown: Int64 = 0) -> String {
            LinkFixText.coverage(
                SiteLinks(problems: [], toCheck: Array(repeating: "x", count: toCheck), external: all, unknown: unknown))
        }
        #expect(text(0, of: 0) == "")
        #expect(text(3, of: 3) == "3 links not checked yet. Checking asks each of those sites for its page.")
        #expect(text(1, of: 3) == "1 of 3 links to check. The others were checked in the past week.")
        #expect(text(0, of: 1, unknown: 1) == "1 link checked in the past week. 1 site wouldn't say whether its page is there.")
    }
}
