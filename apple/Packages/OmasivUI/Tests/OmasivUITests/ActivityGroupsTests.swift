import Foundation
import OmasivKit
import Testing

@testable import OmasivUI

@Suite("Activity groups")
struct ActivityGroupsTests {
    private let calendar: Calendar = {
        var c = Calendar(identifier: .gregorian)
        c.timeZone = TimeZone(identifier: "UTC")!
        return c
    }()
    private let siteA = UUID()
    private let siteB = UUID()
    /// 18 Dec 2026, 12:00 UTC.
    private let noon = Date(timeIntervalSince1970: 1_797_600_000)

    private func event(
        _ minutes: Double, site: UUID? = nil, ok: Bool = true, kind: ActivityKind = .sync,
        message: String = "Fetched", action: ActivityAction? = .fetch
    ) -> ActivityEvent {
        ActivityEvent(
            at: noon.addingTimeInterval(minutes * 60), kind: kind, siteID: site ?? siteA,
            siteName: (site ?? siteA) == siteA ? "blog" : "notes", ok: ok, message: message, action: action)
    }

    @Test func eventsAreNewestFirstAndGroupedByDay() {
        let days = ActivityGroups.make([event(0), event(10), event(-24 * 60 * 3)], calendar: calendar, now: noon)
        #expect(days.count == 2)
        #expect(days[0].title == "Today")
        // The two syncs of the same site on that day are one run; the one three days back is its own day.
        #expect(days[0].rows.count == 1)
        if case .run(_, let count, _) = days[0].rows.first { #expect(count == 2) } else { Issue.record("no run") }
    }

    @Test func aRunOfSuccessfulSyncsOfOneSiteCollapses() {
        let days = ActivityGroups.make([event(0), event(1), event(2)], calendar: calendar, now: noon)
        guard case .run(let name, let count, _) = days.first?.rows.first else {
            Issue.record("the three syncs did not collapse")
            return
        }
        #expect(name == "blog")
        #expect(count == 3)
    }

    @Test func aRunOfPostsToOneServiceCollapses() {
        func post(_ minutes: Double, _ dest: String) -> ActivityEvent {
            ActivityEvent(
                at: noon.addingTimeInterval(minutes * 60), kind: .publish, siteID: siteA, siteName: "blog", ok: true,
                message: "Hi", action: .crossPost, dest: dest, address: "https://example.com/1")
        }
        let rows = ActivityGroups.make(
            [post(0, "bluesky"), post(1, "bluesky"), post(2, "devto")], calendar: calendar, now: noon)[0].rows
        #expect(rows.map { ActivityRowText($0).title } == ["Posted “Hi” to dev.to", "Posted 2 posts to Bluesky"])
    }

    @Test func aFailureIsNeverCollapsed() {
        let days = ActivityGroups.make(
            [event(0), event(1, ok: false, message: "network down"), event(2)],
            calendar: calendar, now: noon)
        let rows = days.first?.rows ?? []
        #expect(rows.count == 3)
        #expect(rows.contains { if case .event(let e) = $0 { return !e.ok } else { return false } })
    }

    @Test func syncsOfDifferentSitesDoNotCollapseTogether() {
        let days = ActivityGroups.make([event(0), event(1, site: siteB), event(2)], calendar: calendar, now: noon)
        #expect(days.first?.rows.count == 3)
    }

    @Test func onlyTheNewestFiftyAreShown() {
        let many = (0..<120).map { event(Double($0) * 2, site: $0 % 2 == 0 ? siteA : siteB) }
        let shown = ActivityGroups.make(many, calendar: calendar, now: noon).flatMap(\.rows)
        let total = shown.reduce(0) { sum, row in
            if case .run(_, let count, _) = row { return sum + count }
            return sum + 1
        }
        #expect(total == ActivityGroups.shown)
    }

    @Test func anAddAndARemovalKeepTheirOwnRows() {
        let days = ActivityGroups.make(
            [event(0), event(1, action: .remove), event(2, action: .add), event(3)], calendar: calendar, now: noon)
        #expect(days.first?.rows.count == 4)
    }

    @Test func eventsWithNoActionDoNotMerge() {
        let days = ActivityGroups.make(
            [event(0, action: nil), event(1, action: nil)], calendar: calendar, now: noon)
        #expect(days.first?.rows.count == 2)
    }

    @Test func theFilterKeepsOneSite() {
        let all = [event(0), event(1, site: siteB), event(2)]
        #expect(ActivityGroups.events(all, for: siteB) == [all[1]])
        #expect(ActivityGroups.events(all, for: nil) == all)
    }

    @Test func aFilterOnARemovedSiteIsCleared() {
        #expect(ActivityGroups.validFilter(siteA, listed: [siteB]) == nil)
        #expect(ActivityGroups.validFilter(siteA, listed: [siteA]) == siteA)
    }

    @Test func onlyTheNewestFailedFetchOffersARetry() {
        let failed = event(0, ok: false)
        #expect(ActivityGroups.retryable([failed], listed: [siteA]) == [failed.id])
        #expect(ActivityGroups.retryable([failed, event(1)], listed: [siteA]).isEmpty)
        #expect(ActivityGroups.retryable([failed], listed: [siteB]).isEmpty)
        #expect(
            ActivityGroups.retryable([failed, event(1, site: siteB)], listed: [siteA, siteB]) == [failed.id])
    }

    @Test func retryFollowsTimeNotLogOrder() {
        let failed = event(5, ok: false)
        #expect(ActivityGroups.retryable([failed, event(1)], listed: [siteA]) == [failed.id])
        #expect(ActivityGroups.retryable([failed, event(5)], listed: [siteA]).isEmpty)
    }

    @Test func aFailedAddOffersNoRetry() {
        #expect(ActivityGroups.retryable([event(0, ok: false, action: .add)], listed: [siteA]).isEmpty)
        #expect(ActivityGroups.retryable([event(0, ok: false, action: nil)], listed: [siteA]).isEmpty)
    }
}
