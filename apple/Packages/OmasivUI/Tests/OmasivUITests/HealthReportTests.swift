import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Health report")
struct HealthReportTests {
    private func issue(
        _ check: String, title: String = "A post", detail: String = "", collection: String = "writing",
        path: String = "src/content/writing/a.md", file: String = ""
    ) -> OverviewIssue {
        OverviewIssue(
            check: check, hasRef: !path.isEmpty, ref: EntryRef(collection: collection, path: path), file: file,
            field: "",
            title: title, detail: detail, draft: "", size: 0)
    }

    private func report(
        _ issues: [OverviewIssue], entries: Int64 = 25, skipped: Int64 = 0, unmeasured: Int64 = 0,
        truncated: Bool = false, checkedAt: String = "2026-12-19T16:17:59Z", labels: [String: String] = [:]
    ) -> HealthReport {
        HealthReport(
            SiteOverview(
                rev: "", checkedAt: checkedAt, draftCount: 0, conflictCount: 0, conflicts: [], issues: issues,
                entries: entries, skipped: skipped, unmeasured: unmeasured, truncated: truncated),
            labels: labels, timeZone: TimeZone(identifier: "UTC")!, locale: Locale(identifier: "en_GB"))
    }

    @Test func brokenThingsComeFirst() {
        let groups = report([
            issue("draft"), issue("seo", detail: "No description"), issue("validation", detail: "Draft is required"),
            issue("missingImage"), issue("largeImage"), issue("relation"), issue("brokenLink"),
        ]).groups
        #expect(
            groups.map(\.title) == [
                "Missing images", "Broken links", "Missing related posts", "Draft is required", "No description",
                "Large images", "Old drafts",
            ])
    }

    @Test func oneRuleIsOneGroup() {
        let groups = report([
            issue("validation", detail: "Draft is required"),
            issue("validation", detail: "Title is required"),
            issue("validation", detail: "Draft is required", collection: "notes", path: "src/content/notes/n.md"),
            issue("validation", detail: "Draft is required"),
        ]).groups
        #expect(groups.map(\.title) == ["Draft is required", "Title is required"])
        #expect(groups.map(\.rows.count) == [3, 1])
        #expect(groups[0].rows.map(\.place) == ["writing · a.md", "notes · n.md", "writing · a.md"])
        #expect(Set(groups.flatMap(\.rows).map(\.id)).count == 4)
    }

    @Test func aRowSaysWhereItIs() {
        let entry = report([issue("seo")], labels: ["writing": "Writing"])
        #expect(entry.groups.first?.rows.first?.place == "Writing · a.md")
        let image = report([issue("largeImage", path: "", file: "public/images/big.png")])
        #expect(image.groups.first?.rows.first?.place == "public/images/big.png")
        let draft = report([issue("draft", path: "")])
        #expect(draft.groups.first?.rows.first?.place == nil)
    }

    @Test func aRowOpensItsPost() {
        let post = "src/content/writing/a.md"
        for check in ["missingImage", "brokenLink", "relation", "validation", "seo", "draft"] {
            #expect(report([issue(check)]).groups.first?.rows.first?.post?.path == post)
        }
        // A large image, and a draft of the site's settings, are in no post.
        #expect(report([issue("largeImage", path: "", file: "a.png")]).groups.first?.rows.first?.post == nil)
        #expect(report([issue("draft", path: "")]).groups.first?.rows.first?.post == nil)
    }

    @Test func aProblemInAFieldOpensThePostsFields() {
        for check in ["validation", "seo", "relation"] {
            #expect(report([issue(check)]).groups.first?.rows.first?.post?.inFields == true)
        }
        #expect(report([issue("missingImage")]).groups.first?.rows.first?.post?.inFields == false)
    }

    @Test func aLargePictureOpensAndAnOldDraftCanBeDiscarded() {
        #expect(
            report([issue("largeImage", path: "", file: "a.png")]).groups.first?.rows.first?.action == .picture("a.png"))
        let old = OverviewIssue(
            check: "draft", hasRef: false, ref: EntryRef(collection: "", path: ""), file: "", field: "", title: "Old",
            detail: "", draft: "posts/old", size: 0)
        #expect(report([old]).groups.first?.rows.first?.action == .discard(draft: "posts/old"))
    }

    @Test(arguments: ["validation", "seo"])
    func aReasonThatIsTheTitleIsNotRepeated(check: String) {
        #expect(report([issue(check, detail: "Why")]).groups.first?.rows.first?.reason == nil)
    }

    @Test(arguments: ["missingImage", "brokenLink", "relation", "largeImage", "draft"])
    func otherRowsGiveTheirReason(check: String) {
        #expect(report([issue(check, detail: "Why")]).groups.first?.rows.first?.reason == "Why")
    }

    @Test func anUnknownCheckIsShownUnderOther() {
        let groups = report([issue("somethingNew", detail: "Why"), issue("draft")]).groups
        #expect(groups.map(\.title) == ["Old drafts", "Other"])
        #expect(groups.last?.rows.first?.reason == "Why")
    }

    @Test func anEmptyTitleFallsBackToTheFile() {
        #expect(report([issue("seo", title: "")]).groups.first?.rows.first?.title == "a.md")
        let image = report([issue("largeImage", title: "", path: "", file: "public/images/big.png")])
        #expect(image.groups.first?.rows.first?.title == "big.png")
    }

    @Test func theSummaryCountsIssuesAndEntries() {
        #expect(report([issue("seo"), issue("seo")]).summary == "2 to fix · 25 entries checked at 16:17")
        #expect(report([], entries: 1).summary == "1 entry checked at 16:17")
        #expect(report([], checkedAt: "").summary == "25 entries checked")
    }

    @Test func theNotesSayWhatWasLeftOut() {
        #expect(report([]).notes.isEmpty)
        #expect(
            report([], skipped: 2, unmeasured: 5, truncated: true).notes == [
                "2 entries could not be read.",
                "5 images are not on this device, so their size was not checked.",
                "This site is too large to check in full, so there may be more to fix.",
            ])
        #expect(
            report([], skipped: 1, unmeasured: 1).notes == [
                "1 entry could not be read.", "1 image is not on this device, so its size was not checked.",
            ])
    }
}
