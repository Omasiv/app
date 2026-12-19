import Testing

@testable import OmasivKit

@Suite("Site status")
struct SiteHealthTests {
    @Test func aConflictIsRedEvenWithIssues() {
        #expect(SiteStatus(drafts: 0, conflicts: 1, issues: 3).attention == .red)
    }

    @Test func issuesWithoutConflictsAreAmber() {
        #expect(SiteStatus(drafts: 2, conflicts: 0, issues: 1).attention == .amber)
    }

    @Test func draftsAloneNeedNoAttention() {
        #expect(SiteStatus(drafts: 9, conflicts: 0, issues: 0).attention == .none)
    }
}
