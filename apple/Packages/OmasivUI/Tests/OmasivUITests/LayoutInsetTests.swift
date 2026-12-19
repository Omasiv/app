import Testing

@testable import OmasivUI

@Suite("Layout inset")
struct LayoutInsetTests {
    @Test func aCentredColumnKeepsAMarginOnEachSide() {
        #expect(LayoutInset.horizontal(for: .centred(maxWidth: 560)) == 24)
        #expect(LayoutInset.horizontal(for: .centred(maxWidth: 640)) == 24)
    }

    @Test func aFullWidthColumnKeepsTheListsOwnInset() {
        #expect(LayoutInset.horizontal(for: .single) == 0)
    }
}
