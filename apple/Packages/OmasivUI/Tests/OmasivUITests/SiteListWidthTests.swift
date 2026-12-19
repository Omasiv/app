import Testing

@testable import OmasivUI

@Suite("Site list width")
struct SiteListWidthTests {
    @Test func aNarrowListUsesTheCompactRows() {
        #expect(SiteListView.isCompact(width: 340))
    }

    @Test func aWideListKeepsTheTable() {
        #expect(SiteListView.isCompact(width: 900) == false)
    }

    @Test func theTableHasItsOwnThresholdNotAPhoneWidthGuess() {
        // The table needs about 440pt with the list's insets: the counts, the badge, and room for the title.
        #expect(SiteListView.compactWidth == 440)
    }
}
