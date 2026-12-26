import CoreGraphics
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
        #expect(LayoutInset.besidePanel(for: .single, isBesidePanel: true) == 16)
        #expect(LayoutInset.besidePanel(for: .single, isBesidePanel: false) == nil)
        // A centred column has its own margin.
        #expect(LayoutInset.besidePanel(for: .centred(maxWidth: 560), isBesidePanel: true) == nil)
    }

    @Test func buttonsGoOnInANewRowWhereTheyDoNotFit() {
        let sizes = [CGSize(width: 60, height: 30), CGSize(width: 60, height: 40), CGSize(width: 50, height: 30)]
        let wide = WrappingLayout.places(sizes, width: 200, spacing: 8)
        #expect(wide.points.map(\.y) == [0, 0, 0])
        #expect(wide.size == CGSize(width: 186, height: 40))
        let narrow = WrappingLayout.places(sizes, width: 130, spacing: 8)
        #expect(narrow.points == [CGPoint(x: 0, y: 0), CGPoint(x: 68, y: 0), CGPoint(x: 0, y: 48)])
        #expect(narrow.size == CGSize(width: 128, height: 78))
    }

    @Test func thePictureEditorSplitsOnlyOnTheOpenDuo() {
        let open = CGSize(width: 800, height: 560)
        #expect(PictureEditorLayouts.registry.missing().isEmpty)
        #expect(PictureEditorLayouts.shape(target: .duoBook, size: open) == .split(.hinge))
        #expect(PictureEditorLayouts.shape(target: .duoFull, size: open) == .split(.fraction(0.55)))
        #expect(PictureEditorLayouts.shape(target: .duoBook, size: CGSize(width: 560, height: 800)) == .single)
        for target in [LayoutTarget.mac, .iPad, .iPhone, .duoCover] {
            #expect(PictureEditorLayouts.shape(target: target, size: open) == .single)
        }
    }
}
