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

    @Test func aFullWidthColumnBesideAPanelKeepsItsCardsOffTheLine() {
        #expect(LayoutInset.scrollContent(for: .single, isBesidePanel: true) == 16)
        #expect(LayoutInset.scrollContent(for: .single, isBesidePanel: false) == nil)
        // A centred column has its own margin.
        #expect(LayoutInset.scrollContent(for: .centred(maxWidth: 560), isBesidePanel: true) == nil)
    }
}
