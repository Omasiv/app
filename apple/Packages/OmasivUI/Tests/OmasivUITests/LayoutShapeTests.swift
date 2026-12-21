import CoreGraphics
import Testing

@testable import OmasivUI

@Suite("Layout shape")
struct LayoutShapeTests {
    @Test func fractionIsTheShareOfTheWidth() {
        #expect(LayoutShape.split(.fraction(1.0 / 3.0)).primaryWidth(total: 900) == 300)
    }

    @Test func hingeSplitsAtTheHalf() {
        #expect(LayoutShape.split(.hinge).primaryWidth(total: 890) == 445)
        // A side rail of 90 at the trailing edge makes the screen 810 of a window of 900: the split stays on the crease.
        #expect(LayoutShape.split(.hinge).primaryWidth(total: 810, minX: 0, crease: 450) == 450)
        #expect(LayoutShape.split(.hinge).primaryWidth(total: 400, minX: 500, crease: 450) == 0)
        #expect(LayoutShape.split(.hinge).primaryWidth(total: 300, minX: 0, crease: 450) == 300)
    }

    @Test func fractionIsClamped() {
        #expect(LayoutShape.split(.fraction(1.5)).primaryWidth(total: 900) == 900)
        #expect(LayoutShape.split(.fraction(-0.2)).primaryWidth(total: 900) == 0)
    }

    @Test func zeroOrNegativeWidthGivesZero() {
        #expect(LayoutShape.split(.fraction(0.5)).primaryWidth(total: 0) == 0)
        #expect(LayoutShape.split(.fraction(0.5)).primaryWidth(total: -10) == 0)
    }

    @Test func singleAndCentredHaveNoSplitWidth() {
        #expect(LayoutShape.single.primaryWidth(total: 900) == nil)
        #expect(LayoutShape.centred(maxWidth: 440).primaryWidth(total: 900) == nil)
    }
}
